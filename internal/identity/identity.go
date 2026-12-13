// Package identity provides shared pure-Go user identity normalization, validation,
// and cryptographic token generation/hashing helpers across auth and users slices.
package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	MaxUsernameRunes    = 64
	MaxEmailBytes       = 254
	MaxDisplayNameRunes = 120
	MinPasswordRunes    = 12
	MaxPasswordRunes    = 128
	MaxPasswordBytes    = 512
	MaxSessionLabelLen  = 200
	BearerTokenPrefix   = "momiji_tok_"
)

// ErrPasswordHasherBusy indicates the Argon2id concurrency limiter timed out under load.
var ErrPasswordHasherBusy = errors.New("identity: password hasher busy")

// ValidationIssue describes a single domain field validation error.
type ValidationIssue struct {
	Field  string
	Code   string
	Params map[string]any
}

// ValidationError collects one or more domain validation issues.
type ValidationError struct {
	Issues []ValidationIssue
}

func (e *ValidationError) Error() string {
	if len(e.Issues) == 0 {
		return "identity: validation failed"
	}
	return fmt.Sprintf("identity: validation failed on %s (%s)", e.Issues[0].Field, e.Issues[0].Code)
}

// NormalizeUsername trims, applies Unicode NFC, and returns (display, normalized) forms.
func NormalizeUsername(raw string) (display, normalized string) {
	display = norm.NFC.String(strings.TrimSpace(raw))
	normalized = strings.ToLower(display)
	return display, normalized
}

// NormalizeEmail trims, applies Unicode NFC, and returns (display, normalized) forms.
func NormalizeEmail(raw string) (display, normalized string) {
	display = norm.NFC.String(strings.TrimSpace(raw))
	normalized = strings.ToLower(display)
	return display, normalized
}

// NormalizeDisplayName trims, applies Unicode NFC, and cleans display name text.
func NormalizeDisplayName(raw string) string {
	return norm.NFC.String(strings.TrimSpace(raw))
}

// ValidateUsername checks username length, whitespace, control/bidi characters, and absence of '@'.
func ValidateUsername(raw string) (display, normalized string, issue *ValidationIssue) {
	display, normalized = NormalizeUsername(raw)
	if display == "" {
		return "", "", &ValidationIssue{Field: "username", Code: "auth.username.required"}
	}
	if utf8.RuneCountInString(display) > MaxUsernameRunes {
		return "", "", &ValidationIssue{
			Field:  "username",
			Code:   "auth.username.too_long",
			Params: map[string]any{"max": MaxUsernameRunes},
		}
	}
	if strings.ContainsRune(display, '@') || hasUnsafeTextRunes(display, true) {
		return "", "", &ValidationIssue{Field: "username", Code: "auth.username.invalid"}
	}
	return display, normalized, nil
}

// ValidateOptionalEmail checks an optional email address (empty returns empty strings and nil issue).
func ValidateOptionalEmail(raw string) (display, normalized string, issue *ValidationIssue) {
	display, normalized = NormalizeEmail(raw)
	if display == "" {
		return "", "", nil
	}
	if len(display) < 3 || len(display) > MaxEmailBytes {
		return "", "", &ValidationIssue{
			Field:  "email",
			Code:   "auth.email.invalid",
			Params: map[string]any{"max": MaxEmailBytes},
		}
	}
	at := strings.IndexByte(display, '@')
	if at <= 0 || at == len(display)-1 || strings.LastIndexByte(display, '@') != at || hasUnsafeTextRunes(display, true) {
		return "", "", &ValidationIssue{Field: "email", Code: "auth.email.invalid"}
	}
	domain := display[at+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", "", &ValidationIssue{Field: "email", Code: "auth.email.invalid"}
	}
	return display, normalized, nil
}

// ValidateDisplayName validates optional display name length and control/bidi safety.
func ValidateDisplayName(raw string) (string, *ValidationIssue) {
	clean := NormalizeDisplayName(raw)
	if utf8.RuneCountInString(clean) > MaxDisplayNameRunes {
		return "", &ValidationIssue{
			Field:  "displayName",
			Code:   "auth.display_name.too_long",
			Params: map[string]any{"max": MaxDisplayNameRunes},
		}
	}
	if hasUnsafeTextRunes(clean, false) {
		return "", &ValidationIssue{Field: "displayName", Code: "auth.display_name.invalid"}
	}
	return clean, nil
}

// ValidatePasswordForCreate enforces minimum/maximum runes and byte length on new passwords.
func ValidatePasswordForCreate(field, password string) *ValidationIssue {
	if len(password) == 0 {
		return &ValidationIssue{Field: field, Code: "auth.password.required"}
	}
	if len(password) > MaxPasswordBytes {
		return &ValidationIssue{
			Field:  field,
			Code:   "auth.password.too_long",
			Params: map[string]any{"max": MaxPasswordRunes},
		}
	}
	runes := utf8.RuneCountInString(password)
	if runes < MinPasswordRunes {
		return &ValidationIssue{
			Field:  field,
			Code:   "auth.password.too_short",
			Params: map[string]any{"min": MinPasswordRunes},
		}
	}
	if runes > MaxPasswordRunes {
		return &ValidationIssue{
			Field:  field,
			Code:   "auth.password.too_long",
			Params: map[string]any{"max": MaxPasswordRunes},
		}
	}
	return nil
}

// ValidatePasswordForLogin checks non-empty and byte upper bound without enforcing MinPasswordRunes.
func ValidatePasswordForLogin(field, password string) *ValidationIssue {
	if len(password) == 0 {
		return &ValidationIssue{Field: field, Code: "auth.password.required"}
	}
	if len(password) > MaxPasswordBytes {
		return &ValidationIssue{
			Field:  field,
			Code:   "auth.password.too_long",
			Params: map[string]any{"max": MaxPasswordRunes},
		}
	}
	return nil
}

// CleanSessionLabel trims and truncates optional client session labels safely.
func CleanSessionLabel(raw string) string {
	clean := norm.NFC.String(strings.TrimSpace(raw))
	if utf8.RuneCountInString(clean) <= MaxSessionLabelLen {
		return clean
	}
	runes := []rune(clean)
	return string(runes[:MaxSessionLabelLen])
}

// GenerateOpaqueToken generates a 256-bit CSPRNG base64url token without padding.
func GenerateOpaqueToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}

// GenerateBearerToken generates a prefixed 256-bit opaque bearer token ("momiji_tok_...").
func GenerateBearerToken() (string, error) {
	raw, err := GenerateOpaqueToken()
	if err != nil {
		return "", err
	}
	return BearerTokenPrefix + raw, nil
}

// HashToken returns the SHA-256 digest bytes of a plaintext token.
func HashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func hasUnsafeTextRunes(s string, disallowSpace bool) bool {
	for _, r := range s {
		if unicode.IsControl(r) || isBidiFormatRune(r) {
			return true
		}
		if disallowSpace && unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

func isBidiFormatRune(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) ||
		(r >= 0x2066 && r <= 0x2069) ||
		r == 0x200E || r == 0x200F || r == 0x061C
}
