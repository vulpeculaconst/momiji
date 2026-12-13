// Package config loads runtime configuration from environment variables and CLI flags.
package config

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const (
	defaultDBPath      = "./data/momiji.db"
	defaultLogLevel    = "info"
	defaultLogFormat   = "json"
	defaultSyncScope   = "standard"
	defaultSyncMode    = "merge"
	defaultKanjidicURL = "https://www.edrdg.org/kanjidic/kanjidic2.xml.gz"
	defaultKradfileURL = "https://www.edrdg.org/pub/Nihongo/kradfile.gz"
)

// SyncConfig holds lexicon synchronization settings for the server runtime.
type SyncConfig struct {
	EnableJobsAPI bool
	SyncOnStartup bool
	Scope         string
	Mode          string
	SourceDir     string
	KanjidicURL   string
	KradfileURL   string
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
}

// SyncCLIConfig holds configuration for the standalone `momiji sync` CLI subcommand.
type SyncCLIConfig struct {
	DBPath      string
	LogLevel    string
	LogFormat   string
	Scope       string
	Mode        string
	SourceDir   string
	KanjidicURL string
	KradfileURL string
	Force       bool
}

type syncSourceOptions struct {
	Scope       string
	Mode        string
	SourceDir   string
	KanjidicURL string
	KradfileURL string
}

func loadSyncSourceDefaults() syncSourceOptions {
	return syncSourceOptions{
		Scope:       envOrDefault("MOMIJI_SYNC_SCOPE", defaultSyncScope),
		Mode:        envOrDefault("MOMIJI_SYNC_MODE", defaultSyncMode),
		SourceDir:   strings.TrimSpace(os.Getenv("MOMIJI_SYNC_SOURCE_DIR")),
		KanjidicURL: envOrDefault("MOMIJI_SYNC_KANJIDIC_URL", defaultKanjidicURL),
		KradfileURL: envOrDefault("MOMIJI_SYNC_KRADFILE_URL", defaultKradfileURL),
	}
}

func (o *syncSourceOptions) registerFlags(fs *flag.FlagSet, prefix string) {
	fs.StringVar(&o.Scope, prefix+"scope", o.Scope, "lexicon sync scope (joyo, standard, all)")
	fs.StringVar(&o.Mode, prefix+"mode", o.Mode, "lexicon sync mode (merge, overwrite)")
	fs.StringVar(&o.SourceDir, prefix+"source-dir", o.SourceDir, "optional local directory containing kanjidic2 and kradfile archives")
	fs.StringVar(&o.KanjidicURL, prefix+"kanjidic-url", o.KanjidicURL, "HTTPS URL for kanjidic2.xml.gz")
	fs.StringVar(&o.KradfileURL, prefix+"kradfile-url", o.KradfileURL, "HTTPS URL for kradfile.gz")
}

func (o *syncSourceOptions) validate() error {
	o.Scope = strings.ToLower(strings.TrimSpace(o.Scope))
	switch o.Scope {
	case "joyo", "standard", "all":
	default:
		return fmt.Errorf("config: invalid sync scope %q (must be joyo, standard, or all)", o.Scope)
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

	if o.SourceDir == "" {
		if err := validateHTTPSURL(o.KanjidicURL, "sync kanjidic url"); err != nil {
			return err
		}
		if err := validateHTTPSURL(o.KradfileURL, "sync kradfile url"); err != nil {
			return err
		}
	}

	return nil
}

func (o syncSourceOptions) applyToSyncConfig(dst *SyncConfig) {
	dst.Scope = o.Scope
	dst.Mode = o.Mode
	dst.SourceDir = o.SourceDir
	dst.KanjidicURL = o.KanjidicURL
	dst.KradfileURL = o.KradfileURL
}

func validateHTTPSURL(raw, fieldName string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("config: invalid %s %q: %w", fieldName, raw, err)
	}
	if u.Scheme != "https" || u.Host == "" || u.Hostname() == "" {
		return fmt.Errorf("config: invalid %s %q (must use https scheme with non-empty host)", fieldName, raw)
	}
	return nil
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

	if err := syncOpts.validate(); err != nil {
		return Config{}, err
	}
	syncOpts.applyToSyncConfig(&cfg.Sync)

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

	if err := validateCommonDBAndLog(&cfg.DBPath, &cfg.LogLevel, &cfg.LogFormat); err != nil {
		return SyncCLIConfig{}, err
	}

	if err := syncOpts.validate(); err != nil {
		return SyncCLIConfig{}, err
	}

	cfg.Scope = syncOpts.Scope
	cfg.Mode = syncOpts.Mode
	cfg.SourceDir = syncOpts.SourceDir
	cfg.KanjidicURL = syncOpts.KanjidicURL
	cfg.KradfileURL = syncOpts.KradfileURL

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
