package auth

import (
	"net/netip"
	"testing"
	"time"
)

func TestRateLimiterClientIPAndIPv6Normalization(t *testing.T) {
	t.Parallel()
	rl, err := NewRateLimiter([]netip.Prefix{
		netip.MustParsePrefix("127.0.0.1/32"),
		netip.MustParsePrefix("10.0.0.0/8"),
	})
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}

	// Untrusted peer cannot spoof XFF.
	if got := rl.ClientIP("203.0.113.5:1234", "198.51.100.1"); got != "203.0.113.5" {
		t.Errorf("untrusted XFF got %q, want 203.0.113.5", got)
	}

	// Trusted proxy walks right-to-left skipping trusted proxies.
	if got := rl.ClientIP("127.0.0.1:8080", "1.2.3.4, 198.51.100.9, 10.1.2.3"); got != "198.51.100.9" {
		t.Errorf("trusted XFF right-to-left got %q, want 198.51.100.9", got)
	}

	// Malformed rightmost/proxy XFF entry fails closed to RemoteAddr, while client-prepended garbage
	// before a trusted proxy's appended IP still safely resolves the real client IP.
	if got := rl.ClientIP("127.0.0.1:8080", "198.51.100.9, not-an-ip"); got != "127.0.0.1" {
		t.Errorf("malformed proxy XFF got %q, want 127.0.0.1", got)
	}
	if got := rl.ClientIP("127.0.0.1:8080", "not-an-ip, 198.51.100.9, 10.1.2.3"); got != "198.51.100.9" {
		t.Errorf("client-prepended XFF got %q, want 198.51.100.9", got)
	}

	// IPv6 normalized to /64.
	if got := rl.ClientIP("127.0.0.1:8080", "2001:db8:abcd:0012::99"); got != "2001:db8:abcd:12::/64" {
		t.Errorf("IPv6 normalized got %q, want 2001:db8:abcd:12::/64", got)
	}
}

func TestLRULimiterCapAndLimit(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0)
	rl, err := NewRateLimiter(nil)
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}
	rl.nowFn = func() time.Time { return now }
	rl.setupIP = newLRULimiter(1, 2, rl.nowFn)

	if err := rl.AllowSetup("192.0.2.1"); err != nil {
		t.Fatalf("1st setup allow: %v", err)
	}
	if err := rl.AllowSetup("192.0.2.1"); err != nil {
		t.Fatalf("2nd setup allow: %v", err)
	}
	if err := rl.AllowSetup("192.0.2.1"); err == nil {
		t.Fatal("3rd setup allow unexpectedly succeeded")
	}
}

func TestAllowUserWriteAndCollectionShare(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0)
	rl, err := NewRateLimiter(nil)
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}
	rl.nowFn = func() time.Time { return now }
	rl.userWrite.nowFn = rl.nowFn
	rl.collectionShareIP.nowFn = rl.nowFn
	rl.collectionShareUser.nowFn = rl.nowFn

	// AllowUserWrite: burst 10, 1/2s refill.
	for i := range writeRateLimiterBurst {
		if err := rl.AllowUserWrite("usrA"); err != nil {
			t.Fatalf("AllowUserWrite %d failed: %v", i+1, err)
		}
	}
	if err := rl.AllowUserWrite("usrA"); err == nil {
		t.Fatal("AllowUserWrite 11th unexpectedly succeeded")
	}
	now = now.Add(2 * time.Second)
	if err := rl.AllowUserWrite("usrA"); err != nil {
		t.Fatalf("AllowUserWrite after 2s refill failed: %v", err)
	}

	// AllowCollectionShare: dual per-IP and per-user buckets (burst 10, 1/20s refill).
	for i := range collectionShareRateLimiterBurst {
		if err := rl.AllowCollectionShare("198.51.100.10", "usrShare1"); err != nil {
			t.Fatalf("AllowCollectionShare %d failed: %v", i+1, err)
		}
	}
	// Same IP, different user is blocked by the IP bucket.
	if err := rl.AllowCollectionShare("198.51.100.10", "usrShare2"); err == nil {
		t.Fatal("AllowCollectionShare same IP different user unexpectedly succeeded")
	}
	// Different IP, same user is blocked by the user bucket.
	if err := rl.AllowCollectionShare("198.51.100.11", "usrShare1"); err == nil {
		t.Fatal("AllowCollectionShare different IP same user unexpectedly succeeded")
	}
	// Advancing 10s is still below 20s refill; advancing 20s refills both buckets.
	now = now.Add(10 * time.Second)
	if err := rl.AllowCollectionShare("198.51.100.10", "usrShare1"); err == nil {
		t.Fatal("AllowCollectionShare after 10s unexpectedly succeeded")
	}
	now = now.Add(10 * time.Second)
	if err := rl.AllowCollectionShare("198.51.100.10", "usrShare1"); err != nil {
		t.Fatalf("AllowCollectionShare after 20s refill failed: %v", err)
	}
}

func TestCheckUserSRSGrade(t *testing.T) {
	t.Parallel()
	var nilRL *RateLimiter
	if retryAfter, ok := nilRL.CheckUserSRSGrade("usrA"); !ok || retryAfter != 0 {
		t.Fatalf("nil CheckUserSRSGrade = (%v, %v), want (0, true)", retryAfter, ok)
	}

	now := time.Unix(1_700_000_000, 0)
	rl, err := NewRateLimiter(nil)
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}
	rl.nowFn = func() time.Time { return now }
	rl.userSRSGrade.nowFn = rl.nowFn

	if retryAfter, ok := rl.CheckUserSRSGrade(""); !ok || retryAfter != 0 {
		t.Fatalf("empty userID CheckUserSRSGrade = (%v, %v), want (0, true)", retryAfter, ok)
	}

	for i := range srsGradeRateLimiterBurst {
		if retryAfter, ok := rl.CheckUserSRSGrade("usrSRS"); !ok || retryAfter != 0 {
			t.Fatalf("CheckUserSRSGrade %d = (%v, %v), want (0, true)", i+1, retryAfter, ok)
		}
	}
	if retryAfter, ok := rl.CheckUserSRSGrade("usrSRS"); ok || retryAfter <= 0 {
		t.Fatalf("CheckUserSRSGrade 31st = (%v, %v), want (>0, false)", retryAfter, ok)
	}
	// Separate user maintains an independent bucket.
	if retryAfter, ok := rl.CheckUserSRSGrade("usrOther"); !ok || retryAfter != 0 {
		t.Fatalf("other user CheckUserSRSGrade = (%v, %v), want (0, true)", retryAfter, ok)
	}
	// Advancing by 500ms refills 1 token.
	now = now.Add(srsGradeRateLimiterInterval)
	if retryAfter, ok := rl.CheckUserSRSGrade("usrSRS"); !ok || retryAfter != 0 {
		t.Fatalf("CheckUserSRSGrade after 500ms refill = (%v, %v), want (0, true)", retryAfter, ok)
	}
}
