// Package publicid generates and validates URL-safe alphanumeric public identifiers.
package publicid

import (
	"crypto/rand"
	"fmt"
)

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	idLength = 16
	minValid = 8
	maxValid = 32
	// maxUnbiasedByte is the largest multiple of len(alphabet) (62) <= 256 (4 * 62 = 248).
	// Rejecting bytes >= maxUnbiasedByte eliminates modulo bias.
	maxUnbiasedByte = 256 - (256 % len(alphabet))
)

// New generates an unprefixed 16-character alphanumeric NanoID ([0-9A-Za-z])
// using crypto/rand and rejection sampling.
func New() (string, error) {
	var out [idLength]byte
	var buf [32]byte
	filled := 0

	for filled < idLength {
		if _, err := rand.Read(buf[:]); err != nil {
			return "", fmt.Errorf("publicid: read random bytes: %w", err)
		}
		for _, b := range buf {
			if int(b) >= maxUnbiasedByte {
				continue
			}
			out[filled] = alphabet[int(b)%len(alphabet)]
			filled++
			if filled == idLength {
				break
			}
		}
	}

	return string(out[:]), nil
}

// IsValid reports whether s is 8..32 ASCII characters within [0-9A-Za-z_-].
func IsValid(s string) bool {
	if len(s) < minValid || len(s) > maxValid {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if !isAllowedChar(c) {
			return false
		}
	}
	return true
}

func isAllowedChar(c byte) bool {
	return (c >= '0' && c <= '9') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= 'a' && c <= 'z') ||
		c == '_' ||
		c == '-'
}
