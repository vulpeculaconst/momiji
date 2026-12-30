package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestHasherHashAndVerify(t *testing.T) {
	t.Parallel()
	h, err := NewHasher(2)
	if err != nil {
		t.Fatalf("NewHasher: %v", err)
	}

	ctx := t.Context()
	pw := "correct horse battery staple"
	encoded, err := h.Hash(ctx, pw)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=65536,t=3,p=1$") {
		t.Fatalf("unexpected PHC format: %q", encoded)
	}

	ok, err := h.Verify(ctx, encoded, pw)
	if err != nil || !ok {
		t.Fatalf("Verify(correct) = (%v, %v), want (true, nil)", ok, err)
	}

	ok, err = h.Verify(ctx, encoded, "wrong password")
	if err != nil || ok {
		t.Fatalf("Verify(wrong) = (%v, %v), want (false, nil)", ok, err)
	}

	if err := h.VerifyDummy(ctx, "anything"); err != nil {
		t.Fatalf("VerifyDummy: %v", err)
	}

	if _, err := h.Hash(ctx, strings.Repeat("x", MaxPasswordBytes+1)); err == nil {
		t.Fatal("expected error for password exceeding MaxPasswordBytes")
	}
}

func TestHasherSemaphoreTimeout(t *testing.T) {
	t.Parallel()
	h, err := NewHasher(1)
	if err != nil {
		t.Fatalf("NewHasher: %v", err)
	}

	// Occupy the single semaphore slot directly to test timeout without flaky timing.
	h.sem <- struct{}{}
	defer func() { <-h.sem }()

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := h.Hash(ctx, "valid password 123"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Hash with saturated semaphore and short ctx = %v, want DeadlineExceeded", err)
	}
}

func TestNewHasherWithParamsValidationAndRoundTrip(t *testing.T) {
	t.Parallel()
	for _, invalid := range []Argon2Params{
		{MemoryKiB: 0, Time: 1, Threads: 1},
		{MemoryKiB: 1024, Time: 0, Threads: 1},
		{MemoryKiB: 1024, Time: 1, Threads: 0},
	} {
		if _, err := NewHasherWithParams(1, invalid); err == nil {
			t.Fatalf("NewHasherWithParams(%+v) succeeded, want error", invalid)
		}
	}

	h, err := NewHasherWithParams(2, Argon2Params{MemoryKiB: 1024, Time: 1, Threads: 1})
	if err != nil {
		t.Fatalf("NewHasherWithParams: %v", err)
	}
	ctx := t.Context()
	encoded, err := h.Hash(ctx, "fast test password")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=1024,t=1,p=1$") {
		t.Fatalf("unexpected PHC format: %q", encoded)
	}
	if ok, err := h.Verify(ctx, encoded, "fast test password"); err != nil || !ok {
		t.Fatalf("Verify(correct) = (%v, %v), want (true, nil)", ok, err)
	}
	if ok, err := h.Verify(ctx, encoded, "wrong"); err != nil || ok {
		t.Fatalf("Verify(wrong) = (%v, %v), want (false, nil)", ok, err)
	}
	if err := h.VerifyDummy(ctx, "anything"); err != nil {
		t.Fatalf("VerifyDummy: %v", err)
	}
}
