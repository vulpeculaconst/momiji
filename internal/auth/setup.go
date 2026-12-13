package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/identity"
)

const maxSetupTokenFailures = 5

// SetupTokenManager holds the SHA-256 digest of a one-time first-run admin bootstrap token.
type SetupTokenManager struct {
	mu       sync.Mutex
	active   bool
	digest   [32]byte
	failures int
}

// NewSetupTokenManager initializes first-run bootstrap state from database user count and config.
// When envSetupToken is supplied, its value is never logged; when generated, the raw token is
// printed once to logger (and stderr if needed) so the operator can claim the initial admin.
func NewSetupTokenManager(
	ctx context.Context,
	database *db.DB,
	allowInitialSetup bool,
	envSetupToken string,
	logger *slog.Logger,
) (*SetupTokenManager, error) {
	mgr := &SetupTokenManager{}
	if !allowInitialSetup || database == nil {
		return mgr, nil
	}

	count, err := database.ReadQueries().CountUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth: check initial user count: %w", err)
	}
	if count > 0 {
		return mgr, nil
	}

	if envSetupToken != "" {
		mgr.digest = sha256.Sum256([]byte(envSetupToken))
		mgr.active = true
		if logger != nil {
			logger.InfoContext(ctx, "first-run admin setup enabled",
				slog.String("setup_token_source", "env"),
			)
		}
		return mgr, nil
	}

	raw, err := identity.GenerateOpaqueToken()
	if err != nil {
		return nil, fmt.Errorf("auth: generate setup token: %w", err)
	}
	mgr.digest = sha256.Sum256([]byte(raw))
	mgr.active = true

	if logger != nil {
		logger.InfoContext(ctx, "first-run admin setup enabled — use this one-time token to create the initial admin account",
			slog.String("setup_token_source", "generated"),
			slog.String("setup_token", raw),
		)
	} else {
		_, _ = fmt.Fprintf(os.Stderr, "Momiji first-run setup token: %s\n", raw)
	}
	return mgr, nil
}

// Active reports whether an unburned setup token is currently available in memory.
func (m *SetupTokenManager) Active() bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	active := m.active
	m.mu.Unlock()
	return active
}

// Verify checks token against the stored SHA-256 digest in constant time.
// After maxSetupTokenFailures failed attempts, the token is permanently burned until restart.
func (m *SetupTokenManager) Verify(token string) error {
	if m == nil {
		return ErrSetupUnavailable
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.active {
		return ErrInvalidSetupToken
	}

	cand := sha256.Sum256([]byte(token))
	if subtle.ConstantTimeCompare(cand[:], m.digest[:]) == 1 {
		return nil
	}

	m.failures++
	if m.failures >= maxSetupTokenFailures {
		m.burnLocked()
	}
	return ErrInvalidSetupToken
}

// Complete zeroes and disables the setup token after the initial admin has been created.
func (m *SetupTokenManager) Complete() {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.burnLocked()
	m.mu.Unlock()
}

func (m *SetupTokenManager) burnLocked() {
	m.active = false
	for i := range m.digest {
		m.digest[i] = 0
	}
}
