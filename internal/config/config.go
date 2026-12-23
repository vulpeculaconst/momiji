// Package config loads runtime configuration from environment variables and CLI flags.
package config

import (
	"errors"
	"flag"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/pkg/duration"
)

const (
	defaultDBPath            = "./data/momiji.db"
	defaultLogLevel          = "info"
	defaultLogFormat         = "json"
	defaultSyncScope         = "standard"
	defaultVocabScope        = "common"
	defaultSyncMode          = "merge"
	defaultKanjidicURL       = "https://www.edrdg.org/kanjidic/kanjidic2.xml.gz"
	defaultKradfileURL       = "https://www.edrdg.org/pub/Nihongo/kradfile.gz"
	defaultJMdictURL         = "https://www.edrdg.org/pub/Nihongo/JMdict.gz"
	defaultJMdictFuriganaURL = "https://github.com/Doublevil/JmdictFurigana/releases/latest/download/JmdictFurigana.json.tar.gz"
	defaultKanjiDEURL        = ""
	defaultKanjiVGURL        = "https://github.com/KanjiVG/kanjivg/releases/download/r20220427/kanjivg-20220427-main.zip"
	defaultWaDokuURL         = "https://www.wadoku.de/downloads/xml-export/wadoku-xml-latest.tar.xz"
	defaultRegistrationMode  = "invite"
	defaultSessionTTL        = 30 * 24 * time.Hour
	defaultSessionIdleTTL    = 14 * 24 * time.Hour
	defaultResetTokenTTL     = 30 * time.Minute
	defaultResetTokenMaxTTL  = 24 * time.Hour
	defaultInviteTTL         = 7 * 24 * time.Hour
	minSessionTTL            = time.Hour
	maxSessionTTL            = 365 * 24 * time.Hour
	minSessionIdleTTL        = 15 * time.Minute
	minResetTokenTTL         = time.Minute
	maxResetTokenTTL         = 7 * 24 * time.Hour
	minInviteTTL             = time.Minute
	maxInviteTTL             = 365 * 24 * time.Hour
	minSetupTokenLength      = 32
	maxArgon2Concurrent      = 32
)

// SyncConfig holds lexicon synchronization settings for the server runtime.
type SyncConfig struct {
	EnableJobsAPI          bool
	SyncOnStartup          bool
	Scope                  string
	VocabScope             string
	Mode                   string
	SourceDir              string
	KanjidicURL            string
	KradfileURL            string
	JMdictURL              string
	JMdictFuriganaURL      string
	KanjiDEURL             string
	KanjiVGURL             string
	WaDokuURL              string
	AllowUnverifiedGlosses bool
}

// AuthConfig holds authentication, session, bootstrap, and rate-limiting settings.
type AuthConfig struct {
	RegistrationMode     string
	AllowInitialSetup    bool
	SetupToken           string
	PublicLexiconRead    bool
	AllowInsecureCookies bool
	SessionTTL           time.Duration
	SessionIdleTTL       time.Duration
	ResetTokenTTL        time.Duration
	ResetTokenMaxTTL     time.Duration
	InviteTTL            time.Duration
	TrustedProxies       []netip.Prefix
	Argon2MaxConcurrent  int
	PublicBaseURL        string
}

// Config holds the server runtime configuration with secure-by-default values.
type Config struct {
	Addr           string
	DBPath         string
	LogLevel       string
	LogFormat      string
	StaticDir      string
	ExposeOpenAPI  bool
	TrustedOrigins []string
	ShowVersion    bool
	Sync           SyncConfig
	Auth           AuthConfig
}

// SyncCLIConfig holds configuration for the standalone `momiji sync` CLI subcommand.
type SyncCLIConfig struct {
	DBPath                 string
	LogLevel               string
	LogFormat              string
	Scope                  string
	VocabScope             string
	Mode                   string
	SourceDir              string
	KanjidicURL            string
	KradfileURL            string
	JMdictURL              string
	JMdictFuriganaURL      string
	KanjiDEURL             string
	KanjiVGURL             string
	WaDokuURL              string
	AllowUnverifiedGlosses bool
	Force                  bool
}

type syncSourceOptions struct {
	Scope                  string
	VocabScope             string
	Mode                   string
	SourceDir              string
	KanjidicURL            string
	KradfileURL            string
	JMdictURL              string
	JMdictFuriganaURL      string
	KanjiDEURL             string
	KanjiVGURL             string
	WaDokuURL              string
	AllowUnverifiedGlosses bool

	allowUnverifiedGlossesErr error
}

type authOptions struct {
	RegistrationMode     string
	AllowInitialSetup    bool
	SetupToken           string
	PublicLexiconRead    bool
	AllowInsecureCookies bool
	SessionTTL           time.Duration
	SessionIdleTTL       time.Duration
	ResetTokenTTL        time.Duration
	ResetTokenMaxTTL     time.Duration
	InviteTTL            time.Duration
	TrustedProxiesRaw    string
	Argon2MaxConcurrent  int
	PublicBaseURL        string

	allowInitialSetupErr    error
	publicLexiconReadErr    error
	allowInsecureCookiesErr error
	sessionTTLErr           error
	sessionIdleTTLErr       error
	resetTokenTTLErr        error
	resetTokenMaxTTLErr     error
	inviteTTLErr            error
	argon2ConcurrentErr     error
}

func defaultArgon2MaxConcurrent() int {
	return max(2, min(runtime.NumCPU(), 4))
}

func loadAuthDefaults() authOptions {
	allowInitialSetup, allowInitialSetupErr := envBoolOrDefault("MOMIJI_ALLOW_INITIAL_SETUP", true)
	publicLexiconRead, publicLexiconReadErr := envBoolOrDefault("MOMIJI_PUBLIC_LEXICON_READ", false)
	allowInsecureCookies, allowInsecureCookiesErr := envBoolOrDefault("MOMIJI_ALLOW_INSECURE_COOKIES", false)
	sessionTTL, sessionTTLErr := envDurationOrDefault("MOMIJI_SESSION_TTL", defaultSessionTTL)
	sessionIdleTTL, sessionIdleTTLErr := envDurationOrDefault("MOMIJI_SESSION_IDLE_TTL", defaultSessionIdleTTL)
	resetTokenTTL, resetTokenTTLErr := envDurationOrDefault("MOMIJI_RESET_TOKEN_TTL", defaultResetTokenTTL)
	resetTokenMaxTTL, resetTokenMaxTTLErr := envDurationOrDefault("MOMIJI_RESET_TOKEN_MAX_TTL", defaultResetTokenMaxTTL)
	inviteTTL, inviteTTLErr := envDurationOrDefault("MOMIJI_INVITE_TTL", defaultInviteTTL)
	argon2Concurrent, argon2ConcurrentErr := envIntOrDefault("MOMIJI_ARGON2_MAX_CONCURRENT", defaultArgon2MaxConcurrent())

	return authOptions{
		RegistrationMode:        envOrDefault("MOMIJI_REGISTRATION_MODE", defaultRegistrationMode),
		AllowInitialSetup:       allowInitialSetup,
		SetupToken:              os.Getenv("MOMIJI_SETUP_TOKEN"),
		PublicLexiconRead:       publicLexiconRead,
		AllowInsecureCookies:    allowInsecureCookies,
		SessionTTL:              sessionTTL,
		SessionIdleTTL:          sessionIdleTTL,
		ResetTokenTTL:           resetTokenTTL,
		ResetTokenMaxTTL:        resetTokenMaxTTL,
		InviteTTL:               inviteTTL,
		TrustedProxiesRaw:       os.Getenv("MOMIJI_TRUSTED_PROXIES"),
		Argon2MaxConcurrent:     argon2Concurrent,
		PublicBaseURL:           strings.TrimSpace(os.Getenv("MOMIJI_PUBLIC_BASE_URL")),
		allowInitialSetupErr:    allowInitialSetupErr,
		publicLexiconReadErr:    publicLexiconReadErr,
		allowInsecureCookiesErr: allowInsecureCookiesErr,
		sessionTTLErr:           sessionTTLErr,
		sessionIdleTTLErr:       sessionIdleTTLErr,
		resetTokenTTLErr:        resetTokenTTLErr,
		resetTokenMaxTTLErr:     resetTokenMaxTTLErr,
		inviteTTLErr:            inviteTTLErr,
		argon2ConcurrentErr:     argon2ConcurrentErr,
	}
}

func (o *authOptions) registerFlags(fs *flag.FlagSet) {
	fs.StringVar(&o.RegistrationMode, "registration-mode", o.RegistrationMode, "account registration mode (closed, invite, open)")
	fs.BoolVar(&o.AllowInitialSetup, "allow-initial-setup", o.AllowInitialSetup, "allow first-run admin setup when no users exist")
	fs.BoolVar(&o.PublicLexiconRead, "public-lexicon-read", o.PublicLexiconRead, "allow unauthenticated reads of canonical kanji and radicals")
	fs.BoolVar(&o.AllowInsecureCookies, "allow-insecure-cookies", o.AllowInsecureCookies, "allow non-Secure session cookies for plain HTTP local development")
	fs.Var(duration.Flag(&o.SessionTTL), "session-ttl", "absolute session lifetime")
	fs.Var(duration.Flag(&o.SessionIdleTTL), "session-idle-ttl", "sliding idle session lifetime")
	fs.Var(duration.Flag(&o.ResetTokenTTL), "reset-token-ttl", "default password reset link TTL")
	fs.Var(duration.Flag(&o.ResetTokenMaxTTL), "reset-token-max-ttl", "maximum allowed password reset link TTL")
	fs.Var(duration.Flag(&o.InviteTTL), "invite-ttl", "default registration invite TTL")
	fs.StringVar(&o.TrustedProxiesRaw, "trusted-proxies", o.TrustedProxiesRaw, "comma-separated trusted reverse-proxy IPs or CIDRs for X-Forwarded-For")
	fs.IntVar(&o.Argon2MaxConcurrent, "argon2-max-concurrent", o.Argon2MaxConcurrent, "maximum concurrent Argon2id password hashes/verifications")
	fs.StringVar(&o.PublicBaseURL, "public-base-url", o.PublicBaseURL, "optional canonical public base URL for formatting reset and invite links")
}

func (o *authOptions) validate(setFlags map[string]bool) (AuthConfig, error) {
	if !setFlags["allow-initial-setup"] && o.allowInitialSetupErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_ALLOW_INITIAL_SETUP: %w", o.allowInitialSetupErr)
	}
	if !setFlags["public-lexicon-read"] && o.publicLexiconReadErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_PUBLIC_LEXICON_READ: %w", o.publicLexiconReadErr)
	}
	if !setFlags["allow-insecure-cookies"] && o.allowInsecureCookiesErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_ALLOW_INSECURE_COOKIES: %w", o.allowInsecureCookiesErr)
	}
	if !setFlags["session-ttl"] && o.sessionTTLErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_SESSION_TTL: %w", o.sessionTTLErr)
	}
	if !setFlags["session-idle-ttl"] && o.sessionIdleTTLErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_SESSION_IDLE_TTL: %w", o.sessionIdleTTLErr)
	}
	if !setFlags["reset-token-ttl"] && o.resetTokenTTLErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_RESET_TOKEN_TTL: %w", o.resetTokenTTLErr)
	}
	if !setFlags["reset-token-max-ttl"] && o.resetTokenMaxTTLErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_RESET_TOKEN_MAX_TTL: %w", o.resetTokenMaxTTLErr)
	}
	if !setFlags["invite-ttl"] && o.inviteTTLErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_INVITE_TTL: %w", o.inviteTTLErr)
	}
	if !setFlags["argon2-max-concurrent"] && o.argon2ConcurrentErr != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_ARGON2_MAX_CONCURRENT: %w", o.argon2ConcurrentErr)
	}

	mode := strings.ToLower(strings.TrimSpace(o.RegistrationMode))
	switch mode {
	case "closed", "invite", "open":
	default:
		return AuthConfig{}, fmt.Errorf("config: invalid registration mode %q (must be closed, invite, or open)", mode)
	}

	if o.AllowInitialSetup && o.SetupToken != "" {
		if strings.TrimSpace(o.SetupToken) != o.SetupToken || len(o.SetupToken) < minSetupTokenLength {
			return AuthConfig{}, fmt.Errorf("config: MOMIJI_SETUP_TOKEN must have no leading/trailing whitespace and be at least %d characters", minSetupTokenLength)
		}
	}

	if o.SessionTTL < minSessionTTL || o.SessionTTL > maxSessionTTL {
		return AuthConfig{}, fmt.Errorf("config: session-ttl %s out of range [%s, %s]", duration.Format(o.SessionTTL), duration.Format(minSessionTTL), duration.Format(maxSessionTTL))
	}
	if o.SessionIdleTTL < minSessionIdleTTL || o.SessionIdleTTL > o.SessionTTL {
		return AuthConfig{}, fmt.Errorf("config: session-idle-ttl %s out of range [%s, %s]", duration.Format(o.SessionIdleTTL), duration.Format(minSessionIdleTTL), duration.Format(o.SessionTTL))
	}

	if o.ResetTokenMaxTTL < minResetTokenTTL || o.ResetTokenMaxTTL > maxResetTokenTTL {
		return AuthConfig{}, fmt.Errorf("config: reset-token-max-ttl %s out of range [%s, %s]", duration.Format(o.ResetTokenMaxTTL), duration.Format(minResetTokenTTL), duration.Format(maxResetTokenTTL))
	}
	if o.ResetTokenTTL < minResetTokenTTL || o.ResetTokenTTL > o.ResetTokenMaxTTL {
		return AuthConfig{}, fmt.Errorf("config: reset-token-ttl %s out of range [%s, %s]", duration.Format(o.ResetTokenTTL), duration.Format(minResetTokenTTL), duration.Format(o.ResetTokenMaxTTL))
	}
	if o.InviteTTL < minInviteTTL || o.InviteTTL > maxInviteTTL {
		return AuthConfig{}, fmt.Errorf("config: invite-ttl %s out of range [%s, %s]", duration.Format(o.InviteTTL), duration.Format(minInviteTTL), duration.Format(maxInviteTTL))
	}

	if o.Argon2MaxConcurrent < 1 || o.Argon2MaxConcurrent > maxArgon2Concurrent {
		return AuthConfig{}, fmt.Errorf("config: argon2-max-concurrent %d out of range [1, %d]", o.Argon2MaxConcurrent, maxArgon2Concurrent)
	}

	trustedProxies, err := parseTrustedProxies(o.TrustedProxiesRaw)
	if err != nil {
		return AuthConfig{}, err
	}

	publicBaseURL, err := validatePublicBaseURL(o.PublicBaseURL)
	if err != nil {
		return AuthConfig{}, err
	}
	if o.AllowInsecureCookies && strings.HasPrefix(strings.ToLower(publicBaseURL), "https://") {
		return AuthConfig{}, errors.New("config: allow-insecure-cookies cannot be true when public-base-url uses https")
	}

	return AuthConfig{
		RegistrationMode:     mode,
		AllowInitialSetup:    o.AllowInitialSetup,
		SetupToken:           o.SetupToken,
		PublicLexiconRead:    o.PublicLexiconRead,
		AllowInsecureCookies: o.AllowInsecureCookies,
		SessionTTL:           o.SessionTTL,
		SessionIdleTTL:       o.SessionIdleTTL,
		ResetTokenTTL:        o.ResetTokenTTL,
		ResetTokenMaxTTL:     o.ResetTokenMaxTTL,
		InviteTTL:            o.InviteTTL,
		TrustedProxies:       trustedProxies,
		Argon2MaxConcurrent:  o.Argon2MaxConcurrent,
		PublicBaseURL:        publicBaseURL,
	}, nil
}

// LoadUserCLIAuthConfigFromEnv loads only the user-management CLI relevant auth settings
// (reset token TTL bounds, Argon2 concurrency, and public base URL), ignoring unrelated server settings.
func LoadUserCLIAuthConfigFromEnv() (AuthConfig, error) {
	resetTTL, err := envDurationOrDefault("MOMIJI_RESET_TOKEN_TTL", defaultResetTokenTTL)
	if err != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_RESET_TOKEN_TTL: %w", err)
	}
	resetMaxTTL, err := envDurationOrDefault("MOMIJI_RESET_TOKEN_MAX_TTL", defaultResetTokenMaxTTL)
	if err != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_RESET_TOKEN_MAX_TTL: %w", err)
	}
	if resetMaxTTL < minResetTokenTTL || resetMaxTTL > maxResetTokenTTL {
		return AuthConfig{}, fmt.Errorf("config: reset-token-max-ttl %s out of range [%s, %s]", duration.Format(resetMaxTTL), duration.Format(minResetTokenTTL), duration.Format(maxResetTokenTTL))
	}
	if resetTTL < minResetTokenTTL || resetTTL > resetMaxTTL {
		return AuthConfig{}, fmt.Errorf("config: reset-token-ttl %s must be in [%s, reset-token-max-ttl (%s)]", duration.Format(resetTTL), duration.Format(minResetTokenTTL), duration.Format(resetMaxTTL))
	}
	inviteTTL, err := envDurationOrDefault("MOMIJI_INVITE_TTL", defaultInviteTTL)
	if err != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_INVITE_TTL: %w", err)
	}
	if inviteTTL < minInviteTTL || inviteTTL > maxInviteTTL {
		return AuthConfig{}, fmt.Errorf("config: invite-ttl %s out of range [%s, %s]", duration.Format(inviteTTL), duration.Format(minInviteTTL), duration.Format(maxInviteTTL))
	}
	argon2Max, err := envIntOrDefault("MOMIJI_ARGON2_MAX_CONCURRENT", defaultArgon2MaxConcurrent())
	if err != nil {
		return AuthConfig{}, fmt.Errorf("config: invalid MOMIJI_ARGON2_MAX_CONCURRENT: %w", err)
	}
	if argon2Max < 1 || argon2Max > maxArgon2Concurrent {
		return AuthConfig{}, fmt.Errorf("config: argon2-max-concurrent %d out of range [1, %d]", argon2Max, maxArgon2Concurrent)
	}
	publicBaseURL, err := validatePublicBaseURL(os.Getenv("MOMIJI_PUBLIC_BASE_URL"))
	if err != nil {
		return AuthConfig{}, err
	}
	return AuthConfig{
		ResetTokenTTL:       resetTTL,
		ResetTokenMaxTTL:    resetMaxTTL,
		InviteTTL:           inviteTTL,
		Argon2MaxConcurrent: argon2Max,
		PublicBaseURL:       publicBaseURL,
	}, nil
}

// DefaultCommonCLIFlags returns environment defaults for db path, log level, and log format.
func DefaultCommonCLIFlags() (dbPath, logLevel, logFormat string) {
	return envOrDefault("MOMIJI_DB_PATH", defaultDBPath),
		envOrDefault("MOMIJI_LOG_LEVEL", defaultLogLevel),
		envOrDefault("MOMIJI_LOG_FORMAT", defaultLogFormat)
}

// ValidateCommonDBAndLog validates and normalizes shared CLI database path and logging flags.
func ValidateCommonDBAndLog(dbPath, logLevel, logFormat *string) error {
	return validateCommonDBAndLog(dbPath, logLevel, logFormat)
}

func loadSyncSourceDefaults() syncSourceOptions {
	allowUnverified, allowUnverifiedErr := envBoolOrDefault("MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES", false)
	jmdictURL := defaultJMdictURL
	if raw, ok := os.LookupEnv("MOMIJI_SYNC_JMDICT_URL"); ok {
		jmdictURL = strings.TrimSpace(raw)
	}
	jmdictFuriganaURL := defaultJMdictFuriganaURL
	if raw, ok := os.LookupEnv("MOMIJI_SYNC_JMDICT_FURIGANA_URL"); ok {
		jmdictFuriganaURL = strings.TrimSpace(raw)
	}
	kanjivgURL := defaultKanjiVGURL
	if raw, ok := os.LookupEnv("MOMIJI_SYNC_KANJIVG_URL"); ok {
		kanjivgURL = strings.TrimSpace(raw)
	}
	wadokuURL := defaultWaDokuURL
	if raw, ok := os.LookupEnv("MOMIJI_SYNC_WADOKU_URL"); ok {
		wadokuURL = strings.TrimSpace(raw)
	}
	return syncSourceOptions{
		Scope:                     envOrDefault("MOMIJI_SYNC_SCOPE", defaultSyncScope),
		VocabScope:                envOrDefault("MOMIJI_SYNC_VOCAB_SCOPE", defaultVocabScope),
		Mode:                      envOrDefault("MOMIJI_SYNC_MODE", defaultSyncMode),
		SourceDir:                 strings.TrimSpace(os.Getenv("MOMIJI_SYNC_SOURCE_DIR")),
		KanjidicURL:               envOrDefault("MOMIJI_SYNC_KANJIDIC_URL", defaultKanjidicURL),
		KradfileURL:               envOrDefault("MOMIJI_SYNC_KRADFILE_URL", defaultKradfileURL),
		JMdictURL:                 jmdictURL,
		JMdictFuriganaURL:         jmdictFuriganaURL,
		KanjiDEURL:                envOrDefault("MOMIJI_SYNC_KANJI_DE_URL", defaultKanjiDEURL),
		KanjiVGURL:                kanjivgURL,
		WaDokuURL:                 wadokuURL,
		AllowUnverifiedGlosses:    allowUnverified,
		allowUnverifiedGlossesErr: allowUnverifiedErr,
	}
}

func (o *syncSourceOptions) registerFlags(fs *flag.FlagSet, prefix string) {
	fs.StringVar(&o.Scope, prefix+"scope", o.Scope, "lexicon sync scope (joyo, standard, all)")
	fs.StringVar(&o.VocabScope, prefix+"vocab-scope", o.VocabScope, "JMdict vocabulary sync scope (none, common, all)")
	fs.StringVar(&o.Mode, prefix+"mode", o.Mode, "lexicon sync mode (merge, overwrite)")
	fs.StringVar(&o.SourceDir, prefix+"source-dir", o.SourceDir, "optional local directory containing lexicon archives and overlays")
	fs.StringVar(&o.KanjidicURL, prefix+"kanjidic-url", o.KanjidicURL, "HTTPS URL for kanjidic2.xml.gz")
	fs.StringVar(&o.KradfileURL, prefix+"kradfile-url", o.KradfileURL, "HTTPS URL for kradfile.gz")
	fs.StringVar(&o.JMdictURL, prefix+"jmdict-url", o.JMdictURL, "optional HTTPS URL for JMdict.gz (vocabulary & German gloss extraction)")
	fs.StringVar(&o.JMdictFuriganaURL, prefix+"jmdict-furigana-url", o.JMdictFuriganaURL, "optional HTTPS URL for JmdictFurigana archive (.json.tar.gz, .json.gz, .json.zip, or .json)")
	fs.StringVar(&o.KanjiDEURL, prefix+"kanji-de-url", o.KanjiDEURL, "optional HTTPS URL for kanji_glosses_de.json(.gz) overlay")
	fs.StringVar(&o.KanjiVGURL, prefix+"kanjivg-url", o.KanjiVGURL, "optional HTTPS URL for KanjiVG stroke order archive (.zip or .xml.gz)")
	fs.StringVar(&o.WaDokuURL, prefix+"wadoku-url", o.WaDokuURL, "optional HTTPS URL for WaDoku Japanese-German XML archive (.tar.xz, .xml.gz, or .xml)")
	fs.BoolVar(&o.AllowUnverifiedGlosses, prefix+"allow-unverified-glosses", o.AllowUnverifiedGlosses, "allow unverified German overlay entries during lexicon sync")
}

func (o *syncSourceOptions) validate(setFlags map[string]bool, prefix string) error {
	if !setFlags[prefix+"allow-unverified-glosses"] && o.allowUnverifiedGlossesErr != nil {
		return fmt.Errorf("config: invalid MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES: %w", o.allowUnverifiedGlossesErr)
	}

	o.Scope = strings.ToLower(strings.TrimSpace(o.Scope))
	switch o.Scope {
	case "joyo", "standard", "all":
	default:
		return fmt.Errorf("config: invalid sync scope %q (must be joyo, standard, or all)", o.Scope)
	}

	o.VocabScope = strings.ToLower(strings.TrimSpace(o.VocabScope))
	switch o.VocabScope {
	case "none", "common", "all":
	default:
		return fmt.Errorf("config: invalid sync vocab scope %q (must be none, common, or all)", o.VocabScope)
	}

	o.Mode = strings.ToLower(strings.TrimSpace(o.Mode))
	switch o.Mode {
	case "merge", "overwrite":
	default:
		return fmt.Errorf("config: invalid sync mode %q (must be merge or overwrite)", o.Mode)
	}

	o.SourceDir = strings.TrimSpace(o.SourceDir)
	o.KanjidicURL = strings.TrimSpace(o.KanjidicURL)
	o.KradfileURL = strings.TrimSpace(o.KradfileURL)
	o.JMdictURL = strings.TrimSpace(o.JMdictURL)
	o.JMdictFuriganaURL = strings.TrimSpace(o.JMdictFuriganaURL)
	o.KanjiDEURL = strings.TrimSpace(o.KanjiDEURL)
	o.KanjiVGURL = strings.TrimSpace(o.KanjiVGURL)
	o.WaDokuURL = strings.TrimSpace(o.WaDokuURL)

	if o.SourceDir == "" {
		if err := validateHTTPSURL(o.KanjidicURL, "sync kanjidic url"); err != nil {
			return err
		}
		if err := validateHTTPSURL(o.KradfileURL, "sync kradfile url"); err != nil {
			return err
		}
		if o.JMdictURL != "" {
			if err := validateHTTPSURL(o.JMdictURL, "sync jmdict url"); err != nil {
				return err
			}
		}
		if o.JMdictFuriganaURL != "" {
			if err := validateHTTPSURL(o.JMdictFuriganaURL, "sync jmdict furigana url"); err != nil {
				return err
			}
		}
		if o.KanjiDEURL != "" {
			if err := validateHTTPSURL(o.KanjiDEURL, "sync kanji de url"); err != nil {
				return err
			}
		}
		if o.KanjiVGURL != "" {
			if err := validateHTTPSURL(o.KanjiVGURL, "sync kanjivg url"); err != nil {
				return err
			}
		}
		if o.WaDokuURL != "" {
			if err := validateHTTPSURL(o.WaDokuURL, "sync wadoku url"); err != nil {
				return err
			}
		}
	}

	return nil
}

func (o syncSourceOptions) applyToSyncConfig(dst *SyncConfig) {
	dst.Scope = o.Scope
	dst.VocabScope = o.VocabScope
	dst.Mode = o.Mode
	dst.SourceDir = o.SourceDir
	dst.KanjidicURL = o.KanjidicURL
	dst.KradfileURL = o.KradfileURL
	dst.JMdictURL = o.JMdictURL
	dst.JMdictFuriganaURL = o.JMdictFuriganaURL
	dst.KanjiDEURL = o.KanjiDEURL
	dst.KanjiVGURL = o.KanjiVGURL
	dst.WaDokuURL = o.WaDokuURL
	dst.AllowUnverifiedGlosses = o.AllowUnverifiedGlosses
}

func redactURLForError(u *url.URL) string {
	if u == nil {
		return ""
	}
	clean := *u
	clean.User = nil
	clean.RawQuery = ""
	clean.Fragment = ""
	return clean.Redacted()
}

func validateHTTPSURL(raw, fieldName string) error {
	u, err := url.Parse(raw)
	if err != nil {
		if urlErr, ok := errors.AsType[*url.Error](err); ok && urlErr.Err != nil {
			return fmt.Errorf("config: invalid %s: %w", fieldName, urlErr.Err)
		}
		return fmt.Errorf("config: invalid %s", fieldName)
	}
	if u.User != nil {
		return fmt.Errorf("config: invalid %s %q (userinfo is not permitted)", fieldName, redactURLForError(u))
	}
	if u.Scheme != "https" || u.Host == "" || u.Hostname() == "" {
		return fmt.Errorf("config: invalid %s %q (must use https scheme with non-empty host)", fieldName, redactURLForError(u))
	}
	return nil
}

func validatePublicBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("config: invalid public-base-url %q: %w", raw, err)
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Host == "" || u.Hostname() == "" {
		return "", fmt.Errorf("config: invalid public-base-url %q (must use http or https with non-empty host)", raw)
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("config: invalid public-base-url %q (must not contain userinfo, query, or fragment)", raw)
	}
	u.Scheme = scheme
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

func parseTrustedProxies(raw string) ([]netip.Prefix, error) {
	parts := parseCommaList(raw)
	out := make([]netip.Prefix, 0, len(parts))
	for _, part := range parts {
		if strings.Contains(part, "/") {
			pfx, err := netip.ParsePrefix(part)
			if err != nil {
				return nil, fmt.Errorf("config: invalid trusted proxy CIDR %q: %w", part, err)
			}
			out = append(out, pfx.Masked())
			continue
		}
		addr, err := netip.ParseAddr(part)
		if err != nil {
			return nil, fmt.Errorf("config: invalid trusted proxy IP %q: %w", part, err)
		}
		out = append(out, netip.PrefixFrom(addr, addr.BitLen()))
	}
	return out, nil
}

func validateCommonDBAndLog(dbPath, logLevel, logFormat *string) error {
	*dbPath = strings.TrimSpace(*dbPath)
	if *dbPath == "" {
		return errors.New("config: db path must not be empty")
	}

	*logLevel = strings.ToLower(strings.TrimSpace(*logLevel))
	switch *logLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: invalid log level %q (must be debug, info, warn, or error)", *logLevel)
	}

	*logFormat = strings.ToLower(strings.TrimSpace(*logFormat))
	switch *logFormat {
	case "json", "text":
	default:
		return fmt.Errorf("config: invalid log format %q (must be json or text)", *logFormat)
	}

	return nil
}

// Load reads defaults from environment variables and applies flag overrides from args.
func Load(args []string) (Config, error) {
	exposeOpenAPI, exposeOpenAPIErr := envBoolOrDefault("MOMIJI_EXPOSE_OPENAPI", false)
	enableJobsAPI, enableJobsAPIErr := envBoolOrDefault("MOMIJI_ENABLE_JOBS_API", false)
	syncOnStartup, syncOnStartupErr := envBoolOrDefault("MOMIJI_SYNC_ON_STARTUP", false)

	cfg := Config{
		Addr:          envOrDefault("MOMIJI_ADDR", "127.0.0.1:8080"),
		DBPath:        envOrDefault("MOMIJI_DB_PATH", defaultDBPath),
		LogLevel:      envOrDefault("MOMIJI_LOG_LEVEL", defaultLogLevel),
		LogFormat:     envOrDefault("MOMIJI_LOG_FORMAT", defaultLogFormat),
		StaticDir:     strings.TrimSpace(os.Getenv("MOMIJI_STATIC_DIR")),
		ExposeOpenAPI: exposeOpenAPI,
		Sync: SyncConfig{
			EnableJobsAPI: enableJobsAPI,
			SyncOnStartup: syncOnStartup,
		},
	}
	syncOpts := loadSyncSourceDefaults()
	authOpts := loadAuthDefaults()
	trustedOriginsRaw := os.Getenv("MOMIJI_TRUSTED_ORIGINS")

	fs := flag.NewFlagSet("momiji", flag.ContinueOnError)
	fs.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP listen address")
	fs.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite database path")
	fs.StringVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "log level (debug, info, warn, error)")
	fs.StringVar(&cfg.LogFormat, "log-format", cfg.LogFormat, "log format (json or text)")
	fs.StringVar(&cfg.StaticDir, "static-dir", cfg.StaticDir, "optional directory to serve static SPA assets from instead of embedded dist")
	fs.BoolVar(&cfg.ExposeOpenAPI, "expose-openapi", cfg.ExposeOpenAPI, "expose /api/openapi and /api/schemas endpoints")
	fs.StringVar(&trustedOriginsRaw, "trusted-origins", trustedOriginsRaw, "comma-separated list of additional trusted CSRF origins")
	fs.BoolVar(&cfg.ShowVersion, "version", false, "print build version information and exit")
	fs.BoolVar(&cfg.Sync.EnableJobsAPI, "enable-jobs-api", cfg.Sync.EnableJobsAPI, "enable background jobs HTTP API")
	fs.BoolVar(&cfg.Sync.SyncOnStartup, "sync-on-startup", cfg.Sync.SyncOnStartup, "run lexicon sync automatically on server startup")
	syncOpts.registerFlags(fs, "sync-")
	authOpts.registerFlags(fs)

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if cfg.ShowVersion {
		return Config{ShowVersion: true}, nil
	}

	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})
	if !setFlags["expose-openapi"] && exposeOpenAPIErr != nil {
		return Config{}, fmt.Errorf("config: invalid MOMIJI_EXPOSE_OPENAPI: %w", exposeOpenAPIErr)
	}
	if !setFlags["enable-jobs-api"] && enableJobsAPIErr != nil {
		return Config{}, fmt.Errorf("config: invalid MOMIJI_ENABLE_JOBS_API: %w", enableJobsAPIErr)
	}
	if !setFlags["sync-on-startup"] && syncOnStartupErr != nil {
		return Config{}, fmt.Errorf("config: invalid MOMIJI_SYNC_ON_STARTUP: %w", syncOnStartupErr)
	}

	cfg.Addr = strings.TrimSpace(cfg.Addr)
	if cfg.Addr == "" {
		return Config{}, errors.New("config: addr must not be empty")
	}

	if err := validateCommonDBAndLog(&cfg.DBPath, &cfg.LogLevel, &cfg.LogFormat); err != nil {
		return Config{}, err
	}

	if err := syncOpts.validate(setFlags, "sync-"); err != nil {
		return Config{}, err
	}
	syncOpts.applyToSyncConfig(&cfg.Sync)

	authCfg, err := authOpts.validate(setFlags)
	if err != nil {
		return Config{}, err
	}
	cfg.Auth = authCfg

	cfg.StaticDir = strings.TrimSpace(cfg.StaticDir)
	cfg.TrustedOrigins = parseCommaList(trustedOriginsRaw)

	return cfg, nil
}

// LoadSync reads environment defaults and applies flag overrides for `momiji sync [flags]`.
func LoadSync(args []string) (SyncCLIConfig, error) {
	cfg := SyncCLIConfig{
		DBPath:    envOrDefault("MOMIJI_DB_PATH", defaultDBPath),
		LogLevel:  envOrDefault("MOMIJI_LOG_LEVEL", defaultLogLevel),
		LogFormat: envOrDefault("MOMIJI_LOG_FORMAT", defaultLogFormat),
	}
	syncOpts := loadSyncSourceDefaults()

	fs := flag.NewFlagSet("momiji sync", flag.ContinueOnError)
	fs.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite database path")
	fs.StringVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "log level (debug, info, warn, error)")
	fs.StringVar(&cfg.LogFormat, "log-format", cfg.LogFormat, "log format (json or text)")
	syncOpts.registerFlags(fs, "")
	fs.BoolVar(&cfg.Force, "force", false, "force lexicon sync even if sources are unchanged")

	if err := fs.Parse(args); err != nil {
		return SyncCLIConfig{}, err
	}

	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	if err := validateCommonDBAndLog(&cfg.DBPath, &cfg.LogLevel, &cfg.LogFormat); err != nil {
		return SyncCLIConfig{}, err
	}

	if err := syncOpts.validate(setFlags, ""); err != nil {
		return SyncCLIConfig{}, err
	}

	cfg.Scope = syncOpts.Scope
	cfg.VocabScope = syncOpts.VocabScope
	cfg.Mode = syncOpts.Mode
	cfg.SourceDir = syncOpts.SourceDir
	cfg.KanjidicURL = syncOpts.KanjidicURL
	cfg.KradfileURL = syncOpts.KradfileURL
	cfg.JMdictURL = syncOpts.JMdictURL
	cfg.JMdictFuriganaURL = syncOpts.JMdictFuriganaURL
	cfg.KanjiDEURL = syncOpts.KanjiDEURL
	cfg.KanjiVGURL = syncOpts.KanjiVGURL
	cfg.WaDokuURL = syncOpts.WaDokuURL
	cfg.AllowUnverifiedGlosses = syncOpts.AllowUnverifiedGlosses

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBoolOrDefault(key string, fallback bool) (bool, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	return strconv.ParseBool(v)
}

func envDurationOrDefault(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	return duration.Parse(v)
}

func envIntOrDefault(key string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}

func parseCommaList(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
