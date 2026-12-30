package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/vulpeculaconst/momiji/internal/identity"
)

const (
	argon2MemoryKiB     uint32 = 64 * 1024
	argon2Time          uint32 = 3
	argon2Threads       uint8  = 1
	argon2SaltLen              = 16
	argon2KeyLen        uint32 = 32
	semaphoreTimeout           = 2 * time.Second
	dummyPasswordSecret        = "momiji-dummy-password-for-constant-time-login" //nolint:gosec // G101: inert dummy input for constant-time Argon2id verification on unknown accounts.
)

// Argon2Params configures Argon2id work factors.
type Argon2Params struct {
	MemoryKiB uint32
	Time      uint32
	Threads   uint8
}

// DefaultArgon2Params returns the production OWASP Argon2id work factors.
func DefaultArgon2Params() Argon2Params {
	return Argon2Params{
		MemoryKiB: argon2MemoryKiB,
		Time:      argon2Time,
		Threads:   argon2Threads,
	}
}

// Hasher hashes and verifies passwords with Argon2id under a bounded concurrency semaphore.
type Hasher struct {
	sem       chan struct{}
	dummyHash string
	params    Argon2Params
}

// NewHasher creates a Hasher using DefaultArgon2Params and permitting at most
// maxConcurrent Argon2id operations simultaneously.
func NewHasher(maxConcurrent int) (*Hasher, error) {
	return NewHasherWithParams(maxConcurrent, DefaultArgon2Params())
}

// NewHasherWithParams creates a Hasher using explicit Argon2id work factors and
// permitting at most maxConcurrent Argon2id operations simultaneously.
func NewHasherWithParams(maxConcurrent int, params Argon2Params) (*Hasher, error) {
	if params.MemoryKiB == 0 || params.Time == 0 || params.Threads == 0 {
		return nil, errors.New("auth: argon2 params must all be > 0")
	}
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	h := &Hasher{
		sem:    make(chan struct{}, maxConcurrent),
		params: params,
	}
	dummy, err := h.hashRaw(dummyPasswordSecret)
	if err != nil {
		return nil, fmt.Errorf("auth: compute dummy hash: %w", err)
	}
	h.dummyHash = dummy
	return h, nil
}

// Hash derives an encoded PHC Argon2id hash for password outside database transactions.
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	if len(password) > identity.MaxPasswordBytes {
		return "", errors.New("auth: password exceeds max byte length")
	}
	release, err := h.acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()

	return h.hashRaw(password)
}

// Verify checks password against encodedHash in constant time.
func (h *Hasher) Verify(ctx context.Context, encodedHash, password string) (bool, error) {
	if len(password) > identity.MaxPasswordBytes {
		return false, nil
	}
	release, err := h.acquire(ctx)
	if err != nil {
		return false, err
	}
	defer release()

	if encodedHash == "" {
		_, _ = verifyPHC(h.dummyHash, password)
		return false, nil
	}
	return verifyPHC(encodedHash, password)
}

// VerifyDummy executes a dummy Argon2id check so missing accounts match real-account latency.
func (h *Hasher) VerifyDummy(ctx context.Context, password string) error {
	release, err := h.acquire(ctx)
	if err != nil {
		return err
	}
	defer release()

	if len(password) > identity.MaxPasswordBytes {
		password = password[:identity.MaxPasswordBytes]
	}
	_, _ = verifyPHC(h.dummyHash, password)
	return nil
}

func (h *Hasher) acquire(ctx context.Context) (func(), error) {
	timer := time.NewTimer(semaphoreTimeout)
	defer timer.Stop()

	select {
	case h.sem <- struct{}{}:
		return func() { <-h.sem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, identity.ErrPasswordHasherBusy
	}
}

func (h *Hasher) hashRaw(password string) (string, error) {
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: generate salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, h.params.Time, h.params.MemoryKiB, h.params.Threads, argon2KeyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Key := base64.RawStdEncoding.EncodeToString(key)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		h.params.MemoryKiB,
		h.params.Time,
		h.params.Threads,
		b64Salt,
		b64Key,
	), nil
}

func verifyPHC(encodedHash, password string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errors.New("auth: unsupported password hash format")
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errors.New("auth: unsupported argon2 version")
	}

	var memory, timeCost uint32
	var threads uint8
	for kv := range strings.SplitSeq(parts[3], ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return false, errors.New("auth: invalid argon2 params")
		}
		parsed, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return false, errors.New("auth: invalid argon2 param value")
		}
		switch k {
		case "m":
			memory = uint32(parsed)
		case "t":
			timeCost = uint32(parsed)
		case "p":
			if parsed == 0 || parsed > 255 {
				return false, errors.New("auth: invalid argon2 threads")
			}
			threads = uint8(parsed)
		default:
			return false, errors.New("auth: unknown argon2 param")
		}
	}
	if memory == 0 || timeCost == 0 || threads == 0 {
		return false, errors.New("auth: incomplete argon2 params")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false, errors.New("auth: invalid argon2 salt")
	}
	expectedKey, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expectedKey) == 0 || len(expectedKey) > 128 {
		return false, errors.New("auth: invalid argon2 key")
	}

	// #nosec G115 -- len(expectedKey) is bounded to [1, 128] above.
	derived := argon2.IDKey([]byte(password), salt, timeCost, memory, threads, uint32(len(expectedKey)))
	return subtle.ConstantTimeCompare(derived, expectedKey) == 1, nil
}
