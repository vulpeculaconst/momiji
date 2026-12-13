package config_test

import (
	"testing"

	"github.com/vulpeculaconst/momiji/internal/config"
)

func TestConfigLoadDefaultsAndValidation(t *testing.T) {
	t.Setenv("MOMIJI_ADDR", "")
	t.Setenv("MOMIJI_DB_PATH", "")
	t.Setenv("MOMIJI_LOG_LEVEL", "")
	t.Setenv("MOMIJI_LOG_FORMAT", "")
	t.Setenv("MOMIJI_STATIC_DIR", "")
	t.Setenv("MOMIJI_EXPOSE_OPENAPI", "")
	t.Setenv("MOMIJI_TRUSTED_ORIGINS", " https://a.example , https://b.example ")

	cfg, err := config.Load(nil)
	if err != nil {
		t.Fatalf("config.Load(defaults): %v", err)
	}
	if cfg.Addr != "127.0.0.1:8080" {
		t.Errorf("default Addr = %q, want 127.0.0.1:8080", cfg.Addr)
	}
	if cfg.LogFormat != "json" {
		t.Errorf("default LogFormat = %q, want json", cfg.LogFormat)
	}
	if cfg.StaticDir != "" {
		t.Errorf("default StaticDir = %q, want empty", cfg.StaticDir)
	}
	if cfg.ExposeOpenAPI {
		t.Errorf("default ExposeOpenAPI = true, want false")
	}
	if len(cfg.TrustedOrigins) != 2 || cfg.TrustedOrigins[0] != "https://a.example" || cfg.TrustedOrigins[1] != "https://b.example" {
		t.Errorf("TrustedOrigins = %v, want [https://a.example https://b.example]", cfg.TrustedOrigins)
	}

	custom, err := config.Load([]string{"-log-format", "text", "-static-dir", "/tmp/dist", "-expose-openapi"})
	if err != nil {
		t.Fatalf("config.Load(overrides): %v", err)
	}
	if custom.LogFormat != "text" || custom.StaticDir != "/tmp/dist" || !custom.ExposeOpenAPI {
		t.Errorf("unexpected override config: %+v", custom)
	}

	if _, err := config.Load([]string{"-log-format", "xml"}); err == nil {
		t.Fatal("expected error for invalid log-format")
	}
	if _, err := config.Load([]string{"-log-level", "verbose"}); err == nil {
		t.Fatal("expected error for invalid log-level")
	}
	if _, err := config.Load([]string{"-addr", " "}); err == nil {
		t.Fatal("expected error for empty addr")
	}

	t.Setenv("MOMIJI_EXPOSE_OPENAPI", "notabool")
	if _, err := config.Load(nil); err == nil {
		t.Fatal("expected error for invalid MOMIJI_EXPOSE_OPENAPI")
	}
}
