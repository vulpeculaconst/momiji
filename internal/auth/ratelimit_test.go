package auth

import (
	"net/netip"
	"testing"
	"time"
)

func TestRateLimiterClientIPAndIPv6Normalization(t *testing.T) {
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
