package richtext

import (
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// ValidateURL checks and NFC-normalizes a RichDoc link href against the closed
// URL allowlist. Allowed forms are http:// and https:// (non-empty host, no
// embedded credentials), mailto: (non-empty target), and single-slash relative
// paths (/...). Protocol-relative URLs (//...), backslashes, whitespace,
// control/bidi characters, and lengths exceeding MaxURLLen runes are rejected.
func ValidateURL(href string) (string, *Issue) {
	return validateURLWithMaxLen(href, MaxURLLen)
}

func validateURLWithMaxLen(href string, maxLen int) (string, *Issue) {
	if maxLen <= 0 {
		maxLen = MaxURLLen
	}
	if !utf8.ValidString(href) {
		return "", &Issue{Code: CodeInvalidURL}
	}
	normalized := norm.NFC.String(href)
	if normalized == "" {
		return "", &Issue{Code: CodeInvalidURL}
	}
	if utf8.RuneCountInString(normalized) > maxLen {
		return "", &Issue{Code: CodeInvalidURL}
	}
	for _, r := range normalized {
		if unicode.IsSpace(r) || r == '\\' || r == '\uFEFF' || isDisallowedControlOrBidi(r, false) {
			return "", &Issue{Code: CodeInvalidURL}
		}
	}

	// Single-slash relative paths are allowed; protocol-relative // is rejected.
	if strings.HasPrefix(normalized, "/") {
		if len(normalized) > 1 && normalized[1] == '/' {
			return "", &Issue{Code: CodeInvalidURL}
		}
		if _, err := url.Parse(normalized); err != nil {
			return "", &Issue{Code: CodeInvalidURL}
		}
		return normalized, nil
	}

	u, err := url.Parse(normalized)
	if err != nil {
		return "", &Issue{Code: CodeInvalidURL}
	}

	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		if u.Host == "" || u.Hostname() == "" || u.User != nil {
			return "", &Issue{Code: CodeInvalidURL}
		}
		if port := u.Port(); port != "" {
			portNum, err := strconv.Atoi(port)
			if err != nil || portNum < 1 || portNum > 65535 {
				return "", &Issue{Code: CodeInvalidURL}
			}
		}
		return normalized, nil
	case "mailto":
		if strings.TrimSpace(u.Opaque) == "" {
			return "", &Issue{Code: CodeInvalidURL}
		}
		return normalized, nil
	default:
		return "", &Issue{Code: CodeInvalidURL}
	}
}
