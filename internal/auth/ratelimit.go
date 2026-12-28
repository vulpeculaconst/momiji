package auth

import (
	"container/list"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	rateLimiterMaxEntries = 10_000
	rateLimiterEntryTTL   = 30 * time.Minute

	writeRateLimiterInterval           = 2 * time.Second // 30 req/min sustained
	writeRateLimiterBurst              = 10
	srsGradeRateLimiterInterval        = 500 * time.Millisecond // 120 req/min sustained
	srsGradeRateLimiterBurst           = 30
	collectionShareRateLimiterInterval = 20 * time.Second // 3 req/min sustained per bucket
	collectionShareRateLimiterBurst    = 10
)

// RateLimiter enforces per-IP, per-account, and per-user token buckets with bounded memory.
type RateLimiter struct {
	trustedProxies []netip.Prefix
	hmacKey        [32]byte
	nowFn          func() time.Time

	loginIP             *lruLimiter
	loginAcct           *lruLimiter
	registerIP          *lruLimiter
	resetIP             *lruLimiter
	setupIP             *lruLimiter
	pwChange            *lruLimiter
	userWrite           *lruLimiter
	userSRSGrade        *lruLimiter
	collectionShareIP   *lruLimiter
	collectionShareUser *lruLimiter
}

// NewRateLimiter constructs a RateLimiter with an ephemeral boot HMAC key for account keys.
func NewRateLimiter(trustedProxies []netip.Prefix) (*RateLimiter, error) {
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return nil, err
	}
	nowFn := time.Now
	return &RateLimiter{
		trustedProxies:      trustedProxies,
		hmacKey:             key,
		nowFn:               nowFn,
		loginIP:             newLRULimiter(rate.Every(6*time.Second), 10, nowFn),
		loginAcct:           newLRULimiter(rate.Every(12*time.Second), 5, nowFn),
		registerIP:          newLRULimiter(rate.Every(60*time.Second), 5, nowFn),
		resetIP:             newLRULimiter(rate.Every(30*time.Second), 5, nowFn),
		setupIP:             newLRULimiter(rate.Every(60*time.Second), 5, nowFn),
		pwChange:            newLRULimiter(rate.Every(30*time.Second), 5, nowFn),
		userWrite:           newLRULimiter(rate.Every(writeRateLimiterInterval), writeRateLimiterBurst, nowFn),
		userSRSGrade:        newLRULimiter(rate.Every(srsGradeRateLimiterInterval), srsGradeRateLimiterBurst, nowFn),
		collectionShareIP:   newLRULimiter(rate.Every(collectionShareRateLimiterInterval), collectionShareRateLimiterBurst, nowFn),
		collectionShareUser: newLRULimiter(rate.Every(collectionShareRateLimiterInterval), collectionShareRateLimiterBurst, nowFn),
	}, nil
}

// ClientIP extracts the client IP for rate limiting, walking X-Forwarded-For right-to-left
// only when remoteAddr belongs to trustedProxies, and normalizing IPv6 addresses to /64.
func (rl *RateLimiter) ClientIP(remoteAddr, xForwardedFor string) string {
	remoteIP, ok := parseAddrOrAddrPort(remoteAddr)
	if !ok {
		return "unknown"
	}
	clientIP := remoteIP
	if rl != nil && len(rl.trustedProxies) > 0 && isTrustedIP(remoteIP, rl.trustedProxies) && strings.TrimSpace(xForwardedFor) != "" {
		if extracted, valid := extractUntrustedRightToLeft(xForwardedFor, rl.trustedProxies); valid {
			clientIP = extracted
		}
	}
	return normalizeRateLimitIP(clientIP)
}

func hmacKeyedDigest(key [32]byte, value string) string {
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

func (rl *RateLimiter) accountKey(normIdentifier string) string {
	return hmacKeyedDigest(rl.hmacKey, normIdentifier)
}

// AllowLogin checks both per-IP and per-account login rate limits.
func (rl *RateLimiter) AllowLogin(clientIP, normIdentifier string) error {
	if rl == nil {
		return nil
	}
	if ok, retry := rl.loginIP.allow(clientIP); !ok {
		return &RateLimitError{RetryAfterSeconds: retry}
	}
	if normIdentifier != "" {
		if ok, retry := rl.loginAcct.allow(rl.accountKey(normIdentifier)); !ok {
			return &RateLimitError{RetryAfterSeconds: retry}
		}
	}
	return nil
}

// AllowSetup checks the strict first-run setup rate limit.
func (rl *RateLimiter) AllowSetup(clientIP string) error {
	if rl == nil {
		return nil
	}
	if ok, retry := rl.setupIP.allow(clientIP); !ok {
		return &RateLimitError{RetryAfterSeconds: retry}
	}
	return nil
}

// AllowRegister checks the per-IP registration rate limit.
func (rl *RateLimiter) AllowRegister(clientIP string) error {
	if rl == nil {
		return nil
	}
	if ok, retry := rl.registerIP.allow(clientIP); !ok {
		return &RateLimitError{RetryAfterSeconds: retry}
	}
	return nil
}

// AllowResetConfirm checks the per-IP password reset confirm rate limit.
func (rl *RateLimiter) AllowResetConfirm(clientIP string) error {
	if rl == nil {
		return nil
	}
	if ok, retry := rl.resetIP.allow(clientIP); !ok {
		return &RateLimitError{RetryAfterSeconds: retry}
	}
	return nil
}

// AllowPasswordChange checks the per-user password-change rate limit.
func (rl *RateLimiter) AllowPasswordChange(userPublicID string) error {
	if rl == nil {
		return nil
	}
	if ok, retry := rl.pwChange.allow(rl.accountKey(userPublicID)); !ok {
		return &RateLimitError{RetryAfterSeconds: retry}
	}
	return nil
}

// CheckUserWrite checks the per-user mutation rate limit (30 req/min sustained, burst 10),
// returning (0, true) when allowed or (retryAfter, false) when throttled.
func (rl *RateLimiter) CheckUserWrite(userPublicID string) (time.Duration, bool) {
	if rl == nil || userPublicID == "" {
		return 0, true
	}
	if ok, retry := rl.userWrite.allow(rl.accountKey(userPublicID)); !ok {
		return time.Duration(retry) * time.Second, false
	}
	return 0, true
}

// CheckUserSRSGrade checks the per-user SRS grading rate limit (120 req/min sustained, burst 30),
// returning (0, true) when allowed or (retryAfter, false) when throttled.
func (rl *RateLimiter) CheckUserSRSGrade(userPublicID string) (time.Duration, bool) {
	if rl == nil || userPublicID == "" {
		return 0, true
	}
	if ok, retry := rl.userSRSGrade.allow(rl.accountKey(userPublicID)); !ok {
		return time.Duration(retry) * time.Second, false
	}
	return 0, true
}

// AllowUserWrite checks the per-user mutation rate limit (30 req/min sustained, burst 10).
func (rl *RateLimiter) AllowUserWrite(userPublicID string) error {
	if retryAfter, ok := rl.CheckUserWrite(userPublicID); !ok {
		return &RateLimitError{RetryAfterSeconds: max(1, int(retryAfter/time.Second))}
	}
	return nil
}

// CheckCollectionShare enforces dual per-IP and per-user rate limits on collection member sharing
// (burst 10, 1 token per 20s per bucket) to prevent username enumeration,
// returning (0, true) when allowed or (retryAfter, false) when throttled.
func (rl *RateLimiter) CheckCollectionShare(clientIP, userPublicID string) (time.Duration, bool) {
	if rl == nil {
		return 0, true
	}
	if clientIP != "" {
		if ok, retry := rl.collectionShareIP.allow(clientIP); !ok {
			return time.Duration(retry) * time.Second, false
		}
	}
	if userPublicID != "" {
		if ok, retry := rl.collectionShareUser.allow(rl.accountKey(userPublicID)); !ok {
			return time.Duration(retry) * time.Second, false
		}
	}
	return 0, true
}

// AllowCollectionShare enforces dual per-IP and per-user rate limits on collection member sharing
// (burst 10, 1 token per 20s per bucket) to prevent username enumeration.
func (rl *RateLimiter) AllowCollectionShare(clientIP, userPublicID string) error {
	if retryAfter, ok := rl.CheckCollectionShare(clientIP, userPublicID); !ok {
		return &RateLimitError{RetryAfterSeconds: max(1, int(retryAfter/time.Second))}
	}
	return nil
}

func parseAddrOrAddrPort(raw string) (netip.Addr, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return netip.Addr{}, false
	}
	if ap, err := netip.ParseAddrPort(trimmed); err == nil {
		return ap.Addr().Unmap(), true
	}
	if addr, err := netip.ParseAddr(trimmed); err == nil {
		return addr.Unmap(), true
	}
	return netip.Addr{}, false
}

func isTrustedIP(addr netip.Addr, prefixes []netip.Prefix) bool {
	for _, pfx := range prefixes {
		if pfx.Contains(addr) {
			return true
		}
	}
	return false
}

func extractUntrustedRightToLeft(xff string, trusted []netip.Prefix) (netip.Addr, bool) {
	parts := strings.Split(xff, ",")
	for _, raw := range slices.Backward(parts) {
		addr, ok := parseAddrOrAddrPort(raw)
		if !ok {
			// Fail closed on malformed XFF entry.
			return netip.Addr{}, false
		}
		if isTrustedIP(addr, trusted) {
			continue
		}
		return addr, true
	}
	return netip.Addr{}, false
}

func normalizeRateLimitIP(addr netip.Addr) string {
	addr = addr.Unmap()
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String()
	}
	return addr.String()
}

type lruLimiter struct {
	mu      sync.Mutex
	limit   rate.Limit
	burst   int
	nowFn   func() time.Time
	items   map[string]*list.Element
	order   *list.List
	maxSize int
	ttl     time.Duration
}

type limiterEntry struct {
	key      string
	limiter  *rate.Limiter
	lastSeen time.Time
}

func newLRULimiter(limit rate.Limit, burst int, nowFn func() time.Time) *lruLimiter {
	return &lruLimiter{
		limit:   limit,
		burst:   burst,
		nowFn:   nowFn,
		items:   make(map[string]*list.Element),
		order:   list.New(),
		maxSize: rateLimiterMaxEntries,
		ttl:     rateLimiterEntryTTL,
	}
}

func (l *lruLimiter) allow(key string) (bool, int) {
	now := l.nowFn()
	l.mu.Lock()
	defer l.mu.Unlock()

	if elem, ok := l.items[key]; ok {
		entry := elem.Value.(*limiterEntry)
		if now.Sub(entry.lastSeen) > l.ttl {
			entry.limiter = rate.NewLimiter(l.limit, l.burst)
		}
		entry.lastSeen = now
		l.order.MoveToFront(elem)
		return checkReservation(entry.limiter, now)
	}

	l.evictExpiredLocked(now)
	for l.order.Len() >= l.maxSize {
		oldest := l.order.Back()
		if oldest == nil {
			break
		}
		l.order.Remove(oldest)
		delete(l.items, oldest.Value.(*limiterEntry).key)
	}

	entry := &limiterEntry{
		key:      key,
		limiter:  rate.NewLimiter(l.limit, l.burst),
		lastSeen: now,
	}
	elem := l.order.PushFront(entry)
	l.items[key] = elem
	return checkReservation(entry.limiter, now)
}

func (l *lruLimiter) evictExpiredLocked(now time.Time) {
	for elem := l.order.Back(); elem != nil; {
		prev := elem.Prev()
		entry := elem.Value.(*limiterEntry)
		if now.Sub(entry.lastSeen) <= l.ttl {
			break
		}
		l.order.Remove(elem)
		delete(l.items, entry.key)
		elem = prev
	}
}

func checkReservation(lim *rate.Limiter, now time.Time) (bool, int) {
	res := lim.ReserveN(now, 1)
	if !res.OK() {
		return false, 60
	}
	delay := res.DelayFrom(now)
	if delay > 0 {
		res.CancelAt(now)
		secs := max(1, int(math.Ceil(delay.Seconds())))
		return false, secs
	}
	return true, 0
}
