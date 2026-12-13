// Package config loads runtime configuration from environment variables and CLI flags.
package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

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
}

// Load reads defaults from environment variables and applies flag overrides from args.
func Load(args []string) (Config, error) {
	exposeOpenAPI, exposeOpenAPIErr := envBoolOrDefault("MOMIJI_EXPOSE_OPENAPI", false)

	cfg := Config{
		Addr:          envOrDefault("MOMIJI_ADDR", "127.0.0.1:8080"),
		DBPath:        envOrDefault("MOMIJI_DB_PATH", "./data/momiji.db"),
		LogLevel:      envOrDefault("MOMIJI_LOG_LEVEL", "info"),
		LogFormat:     envOrDefault("MOMIJI_LOG_FORMAT", "json"),
		StaticDir:     strings.TrimSpace(os.Getenv("MOMIJI_STATIC_DIR")),
		ExposeOpenAPI: exposeOpenAPI,
	}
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

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if cfg.ShowVersion {
		return Config{ShowVersion: true}, nil
	}

	exposeOpenAPISet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "expose-openapi" {
			exposeOpenAPISet = true
		}
	})
	if !exposeOpenAPISet && exposeOpenAPIErr != nil {
		return Config{}, fmt.Errorf("config: invalid MOMIJI_EXPOSE_OPENAPI: %w", exposeOpenAPIErr)
	}

	cfg.Addr = strings.TrimSpace(cfg.Addr)
	if cfg.Addr == "" {
		return Config{}, errors.New("config: addr must not be empty")
	}

	cfg.DBPath = strings.TrimSpace(cfg.DBPath)
	if cfg.DBPath == "" {
		return Config{}, errors.New("config: db path must not be empty")
	}

	cfg.LogLevel = strings.ToLower(strings.TrimSpace(cfg.LogLevel))
	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, fmt.Errorf("config: invalid log level %q (must be debug, info, warn, or error)", cfg.LogLevel)
	}

	cfg.LogFormat = strings.ToLower(strings.TrimSpace(cfg.LogFormat))
	switch cfg.LogFormat {
	case "json", "text":
	default:
		return Config{}, fmt.Errorf("config: invalid log format %q (must be json or text)", cfg.LogFormat)
	}

	cfg.StaticDir = strings.TrimSpace(cfg.StaticDir)
	cfg.TrustedOrigins = parseCommaList(trustedOriginsRaw)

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
