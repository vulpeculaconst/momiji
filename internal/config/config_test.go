package config_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/config"
)

func clearSyncEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"MOMIJI_ENABLE_JOBS_API",
		"MOMIJI_SYNC_ON_STARTUP",
		"MOMIJI_SYNC_SCOPE",
		"MOMIJI_SYNC_VOCAB_SCOPE",
		"MOMIJI_SYNC_MODE",
		"MOMIJI_SYNC_SOURCE_DIR",
		"MOMIJI_SYNC_KANJIDIC_URL",
		"MOMIJI_SYNC_KRADFILE_URL",
		"MOMIJI_SYNC_JMDICT_URL",
		"MOMIJI_SYNC_JMDICT_FURIGANA_URL",
		"MOMIJI_SYNC_KANJI_DE_URL",
		"MOMIJI_SYNC_KANJIVG_URL",
		"MOMIJI_SYNC_WADOKU_URL",
		"MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES",
	} {
		t.Setenv(key, "")
		_ = os.Unsetenv(key)
	}
}

func clearBaseEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"MOMIJI_ADDR",
		"MOMIJI_DB_PATH",
		"MOMIJI_LOG_LEVEL",
		"MOMIJI_LOG_FORMAT",
		"MOMIJI_STATIC_DIR",
		"MOMIJI_EXPOSE_OPENAPI",
		"MOMIJI_TRUSTED_ORIGINS",
		"MOMIJI_REGISTRATION_MODE",
		"MOMIJI_ALLOW_INITIAL_SETUP",
		"MOMIJI_SETUP_TOKEN",
		"MOMIJI_PUBLIC_LEXICON_READ",
		"MOMIJI_ALLOW_INSECURE_COOKIES",
		"MOMIJI_SESSION_TTL",
		"MOMIJI_SESSION_IDLE_TTL",
		"MOMIJI_RESET_TOKEN_TTL",
		"MOMIJI_RESET_TOKEN_MAX_TTL",
		"MOMIJI_INVITE_TTL",
		"MOMIJI_TRUSTED_PROXIES",
		"MOMIJI_ARGON2_MAX_CONCURRENT",
		"MOMIJI_PUBLIC_BASE_URL",
	} {
		t.Setenv(key, "")
	}
}

func TestConfigLoadDefaultsAndValidation(t *testing.T) {
	clearBaseEnv(t)
	clearSyncEnv(t)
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
	if cfg.Sync.EnableJobsAPI {
		t.Error("default Sync.EnableJobsAPI = true, want false")
	}
	if cfg.Sync.SyncOnStartup {
		t.Error("default Sync.SyncOnStartup = true, want false")
	}
	if cfg.Sync.Scope != "standard" {
		t.Errorf("default Sync.Scope = %q, want standard", cfg.Sync.Scope)
	}
	if cfg.Sync.Mode != "merge" {
		t.Errorf("default Sync.Mode = %q, want merge", cfg.Sync.Mode)
	}
	if cfg.Sync.SourceDir != "" {
		t.Errorf("default Sync.SourceDir = %q, want empty", cfg.Sync.SourceDir)
	}
	if cfg.Sync.KanjidicURL != "https://www.edrdg.org/kanjidic/kanjidic2.xml.gz" {
		t.Errorf("default Sync.KanjidicURL = %q", cfg.Sync.KanjidicURL)
	}
	if cfg.Sync.KradfileURL != "https://www.edrdg.org/pub/Nihongo/kradfile.gz" {
		t.Errorf("default Sync.KradfileURL = %q", cfg.Sync.KradfileURL)
	}
	if cfg.Sync.KanjiVGURL != "https://github.com/KanjiVG/kanjivg/releases/download/r20220427/kanjivg-20220427-main.zip" {
		t.Errorf("default Sync.KanjiVGURL = %q", cfg.Sync.KanjiVGURL)
	}
	if cfg.Sync.WaDokuURL != "https://www.wadoku.de/downloads/xml-export/wadoku-xml-latest.tar.xz" {
		t.Errorf("default Sync.WaDokuURL = %q", cfg.Sync.WaDokuURL)
	}
	if cfg.Sync.VocabScope != "common" {
		t.Errorf("default Sync.VocabScope = %q, want common", cfg.Sync.VocabScope)
	}
	if cfg.Sync.JMdictURL != "https://www.edrdg.org/pub/Nihongo/JMdict.gz" {
		t.Errorf("default Sync.JMdictURL = %q", cfg.Sync.JMdictURL)
	}
	if cfg.Sync.JMdictFuriganaURL != "https://github.com/Doublevil/JmdictFurigana/releases/latest/download/JmdictFurigana.json.tar.gz" {
		t.Errorf("default Sync.JMdictFuriganaURL = %q", cfg.Sync.JMdictFuriganaURL)
	}
	if cfg.Sync.KanjiDEURL != "" || cfg.Sync.AllowUnverifiedGlosses {
		t.Errorf("expected opt-in German overlay defaults empty/false, got %+v", cfg.Sync)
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

	overrideExpose, err := config.Load([]string{"-expose-openapi"})
	if err != nil {
		t.Fatalf("config.Load(-expose-openapi with invalid env): %v", err)
	}
	if !overrideExpose.ExposeOpenAPI {
		t.Error("expected ExposeOpenAPI=true when flag overrides invalid env")
	}
}

func TestConfigLoadSyncEnvAndFlagOverrides(t *testing.T) {
	clearBaseEnv(t)
	clearSyncEnv(t)

	t.Setenv("MOMIJI_ENABLE_JOBS_API", "true")
	t.Setenv("MOMIJI_SYNC_ON_STARTUP", "true")
	t.Setenv("MOMIJI_SYNC_SCOPE", " JOYO ")
	t.Setenv("MOMIJI_SYNC_VOCAB_SCOPE", " ALL ")
	t.Setenv("MOMIJI_SYNC_MODE", " Overwrite ")
	t.Setenv("MOMIJI_SYNC_SOURCE_DIR", " /var/lib/momiji/lexicon ")
	t.Setenv("MOMIJI_SYNC_KANJIDIC_URL", " https://mirror.example/kanjidic2.xml.gz ")
	t.Setenv("MOMIJI_SYNC_KRADFILE_URL", " https://mirror.example/kradfile.gz ")
	t.Setenv("MOMIJI_SYNC_JMDICT_URL", " https://mirror.example/JMdict.gz ")
	t.Setenv("MOMIJI_SYNC_KANJI_DE_URL", " https://mirror.example/kanji_glosses_de.json ")
	t.Setenv("MOMIJI_SYNC_WADOKU_URL", " https://mirror.example/wadoku.tar.xz ")
	t.Setenv("MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES", "true")

	cfg, err := config.Load(nil)
	if err != nil {
		t.Fatalf("config.Load(sync env): %v", err)
	}
	if !cfg.Sync.EnableJobsAPI || !cfg.Sync.SyncOnStartup || !cfg.Sync.AllowUnverifiedGlosses {
		t.Errorf("expected EnableJobsAPI, SyncOnStartup, AllowUnverifiedGlosses true, got %+v", cfg.Sync)
	}
	if cfg.Sync.Scope != "joyo" || cfg.Sync.VocabScope != "all" || cfg.Sync.Mode != "overwrite" {
		t.Errorf("unexpected Scope/VocabScope/Mode: %+v", cfg.Sync)
	}
	if cfg.Sync.SourceDir != "/var/lib/momiji/lexicon" {
		t.Errorf("SourceDir = %q, want /var/lib/momiji/lexicon", cfg.Sync.SourceDir)
	}
	if cfg.Sync.KanjidicURL != "https://mirror.example/kanjidic2.xml.gz" {
		t.Errorf("KanjidicURL = %q", cfg.Sync.KanjidicURL)
	}
	if cfg.Sync.KradfileURL != "https://mirror.example/kradfile.gz" {
		t.Errorf("KradfileURL = %q", cfg.Sync.KradfileURL)
	}
	if cfg.Sync.JMdictURL != "https://mirror.example/JMdict.gz" || cfg.Sync.KanjiDEURL != "https://mirror.example/kanji_glosses_de.json" ||
		cfg.Sync.WaDokuURL != "https://mirror.example/wadoku.tar.xz" {
		t.Errorf("unexpected German sync URLs: %+v", cfg.Sync)
	}

	flagCfg, err := config.Load([]string{
		"--enable-jobs-api=false",
		"--sync-on-startup=false",
		"--sync-scope", "all",
		"--sync-vocab-scope", "none",
		"--sync-mode", "merge",
		"--sync-source-dir", "",
		"--sync-kanjidic-url", " https://cdn.example/k.xml.gz ",
		"--sync-kradfile-url", " https://cdn.example/krad.gz ",
		"--sync-jmdict-url", " https://cdn.example/JMdict.gz ",
		"--sync-kanji-de-url", " https://cdn.example/de.json.gz ",
		"--sync-wadoku-url", " https://cdn.example/wadoku.tar.xz ",
		"--sync-allow-unverified-glosses=false",
	})
	if err != nil {
		t.Fatalf("config.Load(sync flags): %v", err)
	}
	if flagCfg.Sync.EnableJobsAPI || flagCfg.Sync.SyncOnStartup || flagCfg.Sync.AllowUnverifiedGlosses {
		t.Errorf("expected EnableJobsAPI, SyncOnStartup, AllowUnverifiedGlosses false, got %+v", flagCfg.Sync)
	}
	if flagCfg.Sync.Scope != "all" || flagCfg.Sync.VocabScope != "none" || flagCfg.Sync.Mode != "merge" || flagCfg.Sync.SourceDir != "" {
		t.Errorf("unexpected sync flag overrides: %+v", flagCfg.Sync)
	}
	if flagCfg.Sync.KanjidicURL != "https://cdn.example/k.xml.gz" || flagCfg.Sync.KradfileURL != "https://cdn.example/krad.gz" ||
		flagCfg.Sync.JMdictURL != "https://cdn.example/JMdict.gz" || flagCfg.Sync.KanjiDEURL != "https://cdn.example/de.json.gz" ||
		flagCfg.Sync.WaDokuURL != "https://cdn.example/wadoku.tar.xz" {
		t.Errorf("unexpected sync URL overrides: %+v", flagCfg.Sync)
	}
}

func TestConfigLoadSyncValidation(t *testing.T) {
	t.Run("invalid bool env and CLI override", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		t.Setenv("MOMIJI_ENABLE_JOBS_API", "notabool")
		if _, err := config.Load(nil); err == nil {
			t.Fatal("expected error for invalid MOMIJI_ENABLE_JOBS_API")
		}
		cfg, err := config.Load([]string{"--enable-jobs-api"})
		if err != nil {
			t.Fatalf("config.Load(--enable-jobs-api override): %v", err)
		}
		if !cfg.Sync.EnableJobsAPI {
			t.Error("expected EnableJobsAPI=true when flag overrides invalid env")
		}

		clearSyncEnv(t)
		t.Setenv("MOMIJI_SYNC_ON_STARTUP", "notabool")
		if _, err := config.Load(nil); err == nil {
			t.Fatal("expected error for invalid MOMIJI_SYNC_ON_STARTUP")
		}
		cfg, err = config.Load([]string{"--sync-on-startup=false"})
		if err != nil {
			t.Fatalf("config.Load(--sync-on-startup=false override): %v", err)
		}
		if cfg.Sync.SyncOnStartup {
			t.Error("expected SyncOnStartup=false when flag overrides invalid env")
		}

		clearSyncEnv(t)
		t.Setenv("MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES", "notabool")
		if _, err := config.Load(nil); err == nil {
			t.Fatal("expected error for invalid MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES")
		}
		cfg, err = config.Load([]string{"--sync-allow-unverified-glosses"})
		if err != nil {
			t.Fatalf("config.Load(--sync-allow-unverified-glosses override): %v", err)
		}
		if !cfg.Sync.AllowUnverifiedGlosses {
			t.Error("expected AllowUnverifiedGlosses=true when flag overrides invalid env")
		}
	})

	t.Run("invalid scope and mode", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		for _, scope := range []string{"n5", "invalid", "jinmeiyo"} {
			if _, err := config.Load([]string{"--sync-scope", scope}); err == nil {
				t.Errorf("expected error for invalid sync-scope %q", scope)
			}
		}
		for _, mode := range []string{"replace", "upsert", "invalid"} {
			if _, err := config.Load([]string{"--sync-mode", mode}); err == nil {
				t.Errorf("expected error for invalid sync-mode %q", mode)
			}
		}
		for _, scope := range []string{"joyo", "standard", "all"} {
			cfg, err := config.Load([]string{"--sync-scope", scope})
			if err != nil {
				t.Fatalf("expected valid scope %q, got error: %v", scope, err)
			}
			if cfg.Sync.Scope != scope {
				t.Errorf("Scope = %q, want %q", cfg.Sync.Scope, scope)
			}
		}
		for _, mode := range []string{"merge", "overwrite"} {
			cfg, err := config.Load([]string{"--sync-mode", mode})
			if err != nil {
				t.Fatalf("expected valid mode %q, got error: %v", mode, err)
			}
			if cfg.Sync.Mode != mode {
				t.Errorf("Mode = %q, want %q", cfg.Sync.Mode, mode)
			}
		}
	})

	t.Run("URL SSRF validation and local SourceDir bypass", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		badURLs := []string{
			"http://www.edrdg.org/kanjidic/kanjidic2.xml.gz",
			"file:///etc/passwd",
			"ftp://ftp.edrdg.org/pub/Nihongo/kradfile.gz",
			"https:///kanjidic2.xml.gz",
			"https://:8443/kanjidic2.xml.gz",
			"",
			"://malformed",
		}
		for _, u := range badURLs {
			if _, err := config.Load([]string{"--sync-kanjidic-url", u}); err == nil {
				t.Errorf("expected error for kanjidic URL %q when SourceDir is empty", u)
			}
			if _, err := config.Load([]string{"--sync-kradfile-url", u}); err == nil {
				t.Errorf("expected error for kradfile URL %q when SourceDir is empty", u)
			}
			if u != "" {
				if _, err := config.Load([]string{"--sync-jmdict-url", u}); err == nil {
					t.Errorf("expected error for jmdict URL %q when SourceDir is empty", u)
				}
				if _, err := config.Load([]string{"--sync-kanji-de-url", u}); err == nil {
					t.Errorf("expected error for kanji-de URL %q when SourceDir is empty", u)
				}
				if _, err := config.Load([]string{"--sync-kanjivg-url", u}); err == nil {
					t.Errorf("expected error for kanjivg URL %q when SourceDir is empty", u)
				}
				if _, err := config.Load([]string{"--sync-wadoku-url", u}); err == nil {
					t.Errorf("expected error for wadoku URL %q when SourceDir is empty", u)
				}
			}
		}

		// Userinfo in HTTPS URL is rejected and redacted in error message.
		_, userinfoErr := config.Load([]string{"--sync-kanjivg-url", "https://user:secret@example.com/kvg.zip"})
		if userinfoErr == nil || strings.Contains(userinfoErr.Error(), "secret") {
			t.Errorf("expected userinfo rejection without leaking secret, got %v", userinfoErr)
		}

		// Explicit empty MOMIJI_SYNC_KANJIVG_URL="" disables KanjiVG remote sync.
		t.Setenv("MOMIJI_SYNC_JMDICT_FURIGANA_URL", "")
		optOutFurigana, err := config.Load(nil)
		if err != nil || optOutFurigana.Sync.JMdictFuriganaURL != "" {
			t.Errorf("Load with MOMIJI_SYNC_JMDICT_FURIGANA_URL=\"\" got (%q, %v), want empty opt-out", optOutFurigana.Sync.JMdictFuriganaURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_JMDICT_FURIGANA_URL")

		t.Setenv("MOMIJI_SYNC_JMDICT_FURIGANA_URL", "https://mirror.example/JmdictFurigana.json.tar.gz")
		envFurigana, err := config.LoadSync([]string{"--jmdict-furigana-url", "https://flag.example/JmdictFurigana.json.gz"})
		if err != nil || envFurigana.JMdictFuriganaURL != "https://flag.example/JmdictFurigana.json.gz" {
			t.Errorf("LoadSync --jmdict-furigana-url got (%q, %v)", envFurigana.JMdictFuriganaURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_JMDICT_FURIGANA_URL")

		t.Setenv("MOMIJI_SYNC_JMDICT_URL", "")
		optOutJMdict, err := config.LoadSync(nil)
		if err != nil || optOutJMdict.JMdictURL != "" {
			t.Errorf("LoadSync with MOMIJI_SYNC_JMDICT_URL=\"\" got (%q, %v), want empty opt-out", optOutJMdict.JMdictURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_JMDICT_URL")

		t.Setenv("MOMIJI_SYNC_KANJIVG_URL", "")
		optOutCfg, err := config.Load(nil)
		if err != nil || optOutCfg.Sync.KanjiVGURL != "" {
			t.Errorf("MOMIJI_SYNC_KANJIVG_URL=\"\" got (%q, %v), want empty opt-out", optOutCfg.Sync.KanjiVGURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_KANJIVG_URL")

		t.Setenv("MOMIJI_SYNC_WADOKU_URL", "")
		optOutWaDoku, err := config.Load(nil)
		if err != nil || optOutWaDoku.Sync.WaDokuURL != "" {
			t.Errorf("MOMIJI_SYNC_WADOKU_URL=\"\" got (%q, %v), want empty opt-out", optOutWaDoku.Sync.WaDokuURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_WADOKU_URL")

		// Local SourceDir bypasses HTTPS URL requirement.
		cfg, err := config.Load([]string{
			"--sync-source-dir", " ./testdata/lexicon ",
			"--sync-kanjidic-url", "http://insecure.local/kanjidic2.xml.gz",
			"--sync-kradfile-url", "file:///tmp/kradfile.gz",
		})
		if err != nil {
			t.Fatalf("expected local SourceDir bypass to succeed, got: %v", err)
		}
		if cfg.Sync.SourceDir != "./testdata/lexicon" {
			t.Errorf("SourceDir = %q, want ./testdata/lexicon", cfg.Sync.SourceDir)
		}
		if cfg.Sync.KanjidicURL != "http://insecure.local/kanjidic2.xml.gz" {
			t.Errorf("KanjidicURL = %q", cfg.Sync.KanjidicURL)
		}
		if cfg.Sync.KradfileURL != "file:///tmp/kradfile.gz" {
			t.Errorf("KradfileURL = %q", cfg.Sync.KradfileURL)
		}
	})
}

func TestConfigLoadShowVersionSkipsValidation(t *testing.T) {
	t.Setenv("MOMIJI_EXPOSE_OPENAPI", "invalid")
	t.Setenv("MOMIJI_ENABLE_JOBS_API", "invalid")
	t.Setenv("MOMIJI_SYNC_ON_STARTUP", "invalid")
	t.Setenv("MOMIJI_LOG_FORMAT", "invalid")
	t.Setenv("MOMIJI_LOG_LEVEL", "invalid")

	for _, args := range [][]string{{"-version"}, {"--version"}, {"-addr", " ", "-version"}} {
		cfg, err := config.Load(args)
		if err != nil {
			t.Fatalf("config.Load(%v): %v", args, err)
		}
		if !cfg.ShowVersion {
			t.Errorf("config.Load(%v).ShowVersion = false, want true", args)
		}
	}
}

func TestLoadSyncDefaultsOverridesAndValidation(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		cfg, err := config.LoadSync(nil)
		if err != nil {
			t.Fatalf("config.LoadSync(defaults): %v", err)
		}
		if cfg.DBPath != "./data/momiji.db" {
			t.Errorf("DBPath = %q, want ./data/momiji.db", cfg.DBPath)
		}
		if cfg.LogLevel != "info" || cfg.LogFormat != "json" {
			t.Errorf("LogLevel/Format = %q/%q, want info/json", cfg.LogLevel, cfg.LogFormat)
		}
		if cfg.Scope != "standard" || cfg.Mode != "merge" || cfg.SourceDir != "" {
			t.Errorf("unexpected sync defaults: %+v", cfg)
		}
		if cfg.KanjidicURL != "https://www.edrdg.org/kanjidic/kanjidic2.xml.gz" {
			t.Errorf("KanjidicURL = %q", cfg.KanjidicURL)
		}
		if cfg.KradfileURL != "https://www.edrdg.org/pub/Nihongo/kradfile.gz" {
			t.Errorf("KradfileURL = %q", cfg.KradfileURL)
		}
		if cfg.KanjiVGURL != "https://github.com/KanjiVG/kanjivg/releases/download/r20220427/kanjivg-20220427-main.zip" {
			t.Errorf("KanjiVGURL = %q", cfg.KanjiVGURL)
		}
		if cfg.WaDokuURL != "https://www.wadoku.de/downloads/xml-export/wadoku-xml-latest.tar.xz" {
			t.Errorf("WaDokuURL = %q", cfg.WaDokuURL)
		}
		if cfg.VocabScope != "common" {
			t.Errorf("default VocabScope = %q, want common", cfg.VocabScope)
		}
		if cfg.JMdictURL != "https://www.edrdg.org/pub/Nihongo/JMdict.gz" {
			t.Errorf("default JMdictURL = %q", cfg.JMdictURL)
		}
		if cfg.KanjiDEURL != "" || cfg.AllowUnverifiedGlosses {
			t.Errorf("expected opt-in German overlay defaults empty/false, got %+v", cfg)
		}
		if cfg.Force {
			t.Error("default Force = true, want false")
		}
	})

	t.Run("env and flag overrides", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		t.Setenv("MOMIJI_DB_PATH", "/tmp/env.db")
		t.Setenv("MOMIJI_LOG_LEVEL", "debug")
		t.Setenv("MOMIJI_LOG_FORMAT", "text")
		t.Setenv("MOMIJI_SYNC_SCOPE", "joyo")
		t.Setenv("MOMIJI_SYNC_MODE", "overwrite")
		t.Setenv("MOMIJI_SYNC_SOURCE_DIR", "/tmp/src")
		t.Setenv("MOMIJI_SYNC_KANJIDIC_URL", "https://env.example/k.xml.gz")
		t.Setenv("MOMIJI_SYNC_KRADFILE_URL", "https://env.example/krad.gz")
		t.Setenv("MOMIJI_SYNC_JMDICT_URL", "https://env.example/JMdict.gz")
		t.Setenv("MOMIJI_SYNC_KANJI_DE_URL", "https://env.example/de.json")
		t.Setenv("MOMIJI_SYNC_KANJIVG_URL", "https://env.example/kanjivg.zip")
		t.Setenv("MOMIJI_SYNC_WADOKU_URL", "https://env.example/wadoku.tar.xz")
		t.Setenv("MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES", "true")

		envCfg, err := config.LoadSync(nil)
		if err != nil {
			t.Fatalf("config.LoadSync(env): %v", err)
		}
		if envCfg.DBPath != "/tmp/env.db" || envCfg.LogLevel != "debug" || envCfg.LogFormat != "text" {
			t.Errorf("unexpected env DB/Log config: %+v", envCfg)
		}
		if envCfg.Scope != "joyo" || envCfg.Mode != "overwrite" || envCfg.SourceDir != "/tmp/src" {
			t.Errorf("unexpected env sync config: %+v", envCfg)
		}
		if envCfg.JMdictURL != "https://env.example/JMdict.gz" || envCfg.KanjiDEURL != "https://env.example/de.json" ||
			envCfg.KanjiVGURL != "https://env.example/kanjivg.zip" || envCfg.WaDokuURL != "https://env.example/wadoku.tar.xz" || !envCfg.AllowUnverifiedGlosses {
			t.Errorf("unexpected env German/KanjiVG sync config: %+v", envCfg)
		}

		flagCfg, err := config.LoadSync([]string{
			"--db", "/tmp/flag.db",
			"--log-level", "warn",
			"--log-format", "json",
			"--scope", "all",
			"--mode", "merge",
			"--source-dir", "",
			"--kanjidic-url", "https://flag.example/k.xml.gz",
			"--kradfile-url", "https://flag.example/krad.gz",
			"--jmdict-url", "https://flag.example/JMdict.gz",
			"--kanji-de-url", "https://flag.example/de.json.gz",
			"--kanjivg-url", "https://flag.example/kanjivg-main.zip",
			"--wadoku-url", "https://flag.example/wadoku.tar.xz",
			"--allow-unverified-glosses=false",
			"--force",
		})
		if err != nil {
			t.Fatalf("config.LoadSync(flags): %v", err)
		}
		if flagCfg.DBPath != "/tmp/flag.db" || flagCfg.LogLevel != "warn" || flagCfg.LogFormat != "json" {
			t.Errorf("unexpected flag DB/Log config: %+v", flagCfg)
		}
		if flagCfg.Scope != "all" || flagCfg.Mode != "merge" || flagCfg.SourceDir != "" || !flagCfg.Force {
			t.Errorf("unexpected flag sync config: %+v", flagCfg)
		}
		if flagCfg.KanjidicURL != "https://flag.example/k.xml.gz" || flagCfg.KradfileURL != "https://flag.example/krad.gz" ||
			flagCfg.JMdictURL != "https://flag.example/JMdict.gz" || flagCfg.KanjiDEURL != "https://flag.example/de.json.gz" ||
			flagCfg.KanjiVGURL != "https://flag.example/kanjivg-main.zip" || flagCfg.WaDokuURL != "https://flag.example/wadoku.tar.xz" || flagCfg.AllowUnverifiedGlosses {
			t.Errorf("unexpected flag URLs/flags: %+v", flagCfg)
		}
	})

	t.Run("validation and SourceDir bypass", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		invalidArgs := [][]string{
			{"--db", " "},
			{"--log-level", "trace"},
			{"--log-format", "yaml"},
			{"--scope", "invalid"},
			{"--vocab-scope", "invalid"},
			{"--mode", "invalid"},
			{"--kanjidic-url", "http://example.com/k.xml.gz"},
			{"--kanjidic-url", "file:///etc/passwd"},
			{"--kradfile-url", "http://example.com/krad.gz"},
			{"--kradfile-url", "file:///etc/passwd"},
			{"--jmdict-url", "http://example.com/JMdict.gz"},
			{"--kanji-de-url", "http://example.com/de.json"},
			{"--kanjivg-url", "http://example.com/kanjivg.zip"},
			{"--kanjivg-url", "file:///etc/passwd"},
			{"--kanjivg-url", "https://user:secret@example.com/kanjivg.zip"},
			{"--wadoku-url", "http://example.com/wadoku.tar.xz"},
			{"--wadoku-url", "file:///etc/passwd"},
			{"--wadoku-url", "https://user:secret@example.com/wadoku.tar.xz"},
		}
		for _, args := range invalidArgs {
			if _, err := config.LoadSync(args); err == nil {
				t.Errorf("config.LoadSync(%v) succeeded, want error", args)
			}
		}

		t.Setenv("MOMIJI_SYNC_JMDICT_FURIGANA_URL", "")
		optOutFurigana, err := config.Load(nil)
		if err != nil || optOutFurigana.Sync.JMdictFuriganaURL != "" {
			t.Errorf("Load with MOMIJI_SYNC_JMDICT_FURIGANA_URL=\"\" got (%q, %v), want empty opt-out", optOutFurigana.Sync.JMdictFuriganaURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_JMDICT_FURIGANA_URL")

		t.Setenv("MOMIJI_SYNC_JMDICT_FURIGANA_URL", "https://mirror.example/JmdictFurigana.json.tar.gz")
		envFurigana, err := config.LoadSync([]string{"--jmdict-furigana-url", "https://flag.example/JmdictFurigana.json.gz"})
		if err != nil || envFurigana.JMdictFuriganaURL != "https://flag.example/JmdictFurigana.json.gz" {
			t.Errorf("LoadSync --jmdict-furigana-url got (%q, %v)", envFurigana.JMdictFuriganaURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_JMDICT_FURIGANA_URL")

		t.Setenv("MOMIJI_SYNC_JMDICT_URL", "")
		optOutJMdict, err := config.LoadSync(nil)
		if err != nil || optOutJMdict.JMdictURL != "" {
			t.Errorf("LoadSync with MOMIJI_SYNC_JMDICT_URL=\"\" got (%q, %v), want empty opt-out", optOutJMdict.JMdictURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_JMDICT_URL")

		t.Setenv("MOMIJI_SYNC_KANJIVG_URL", "")
		optOutSync, err := config.LoadSync(nil)
		if err != nil || optOutSync.KanjiVGURL != "" {
			t.Errorf("LoadSync with MOMIJI_SYNC_KANJIVG_URL=\"\" got (%q, %v), want empty opt-out", optOutSync.KanjiVGURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_KANJIVG_URL")

		t.Setenv("MOMIJI_SYNC_WADOKU_URL", "")
		optOutWaDokuSync, err := config.LoadSync(nil)
		if err != nil || optOutWaDokuSync.WaDokuURL != "" {
			t.Errorf("LoadSync with MOMIJI_SYNC_WADOKU_URL=\"\" got (%q, %v), want empty opt-out", optOutWaDokuSync.WaDokuURL, err)
		}
		_ = os.Unsetenv("MOMIJI_SYNC_WADOKU_URL")

		localCfg, err := config.LoadSync([]string{
			"--source-dir", " /opt/lexicon ",
			"--kanjidic-url", "file:///ignored/when/local",
			"--kradfile-url", "http://ignored.local/krad",
		})
		if err != nil {
			t.Fatalf("config.LoadSync(local SourceDir): %v", err)
		}
		if localCfg.SourceDir != "/opt/lexicon" {
			t.Errorf("SourceDir = %q, want /opt/lexicon", localCfg.SourceDir)
		}
	})
}

func TestConfigLoadAuthDefaultsAndValidation(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		cfg, err := config.Load(nil)
		if err != nil {
			t.Fatalf("config.Load(defaults): %v", err)
		}
		if cfg.Auth.RegistrationMode != "invite" {
			t.Errorf("RegistrationMode = %q, want invite", cfg.Auth.RegistrationMode)
		}
		if !cfg.Auth.AllowInitialSetup {
			t.Error("AllowInitialSetup = false, want true")
		}
		if cfg.Auth.PublicLexiconRead {
			t.Error("PublicLexiconRead = true, want false")
		}
		if cfg.Auth.AllowInsecureCookies {
			t.Error("AllowInsecureCookies = true, want false")
		}
		if cfg.Auth.SessionTTL.Hours() != 720 || cfg.Auth.SessionIdleTTL.Hours() != 336 {
			t.Errorf("SessionTTL/Idle = %s/%s, want 720h/336h", cfg.Auth.SessionTTL, cfg.Auth.SessionIdleTTL)
		}
		if cfg.Auth.ResetTokenTTL.Minutes() != 30 || cfg.Auth.ResetTokenMaxTTL.Hours() != 24 {
			t.Errorf("ResetTokenTTL/Max = %s/%s, want 30m/24h", cfg.Auth.ResetTokenTTL, cfg.Auth.ResetTokenMaxTTL)
		}
		if cfg.Auth.InviteTTL != 7*24*time.Hour {
			t.Errorf("InviteTTL = %s, want 7d", cfg.Auth.InviteTTL)
		}
		if cfg.Auth.Argon2MaxConcurrent < 1 {
			t.Errorf("Argon2MaxConcurrent = %d, want >= 1", cfg.Auth.Argon2MaxConcurrent)
		}
		if cfg.Auth.PublicBaseURL != "" || len(cfg.Auth.TrustedProxies) != 0 {
			t.Errorf("unexpected PublicBaseURL/TrustedProxies: %+v", cfg.Auth)
		}
	})

	t.Run("env and flags", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		t.Setenv("MOMIJI_REGISTRATION_MODE", "OPEN")
		t.Setenv("MOMIJI_ALLOW_INITIAL_SETUP", "false")
		t.Setenv("MOMIJI_PUBLIC_LEXICON_READ", "true")
		t.Setenv("MOMIJI_SESSION_TTL", "30d")
		t.Setenv("MOMIJI_SESSION_IDLE_TTL", "1w")
		t.Setenv("MOMIJI_RESET_TOKEN_TTL", "15m")
		t.Setenv("MOMIJI_RESET_TOKEN_MAX_TTL", "2d12h")
		t.Setenv("MOMIJI_INVITE_TTL", "2w")
		t.Setenv("MOMIJI_TRUSTED_PROXIES", "127.0.0.1, 10.0.0.0/8")
		t.Setenv("MOMIJI_ARGON2_MAX_CONCURRENT", "3")
		t.Setenv("MOMIJI_PUBLIC_BASE_URL", "https://momiji.example.org/")

		cfg, err := config.Load(nil)
		if err != nil {
			t.Fatalf("config.Load(auth env): %v", err)
		}
		if cfg.Auth.RegistrationMode != "open" || cfg.Auth.AllowInitialSetup || !cfg.Auth.PublicLexiconRead {
			t.Errorf("unexpected auth flags: %+v", cfg.Auth)
		}
		if cfg.Auth.SessionTTL != 30*24*time.Hour || cfg.Auth.SessionIdleTTL != 7*24*time.Hour {
			t.Errorf("SessionTTL/Idle = %s/%s, want 30d/7d", cfg.Auth.SessionTTL, cfg.Auth.SessionIdleTTL)
		}
		if cfg.Auth.ResetTokenTTL != 15*time.Minute || cfg.Auth.ResetTokenMaxTTL != 60*time.Hour {
			t.Errorf("ResetTokenTTL/Max = %s/%s, want 15m/2d12h", cfg.Auth.ResetTokenTTL, cfg.Auth.ResetTokenMaxTTL)
		}
		if cfg.Auth.InviteTTL != 14*24*time.Hour {
			t.Errorf("InviteTTL = %s, want 14d", cfg.Auth.InviteTTL)
		}
		if len(cfg.Auth.TrustedProxies) != 2 {
			t.Errorf("TrustedProxies = %v, want 2 prefixes", cfg.Auth.TrustedProxies)
		}
		if cfg.Auth.PublicBaseURL != "https://momiji.example.org" {
			t.Errorf("PublicBaseURL = %q, want trimmed URL", cfg.Auth.PublicBaseURL)
		}
		if cfg.Auth.Argon2MaxConcurrent != 3 {
			t.Errorf("Argon2MaxConcurrent = %d, want 3", cfg.Auth.Argon2MaxConcurrent)
		}

		flagCfg, err := config.Load([]string{"--invite-ttl", "5d", "--reset-token-max-ttl", "3d"})
		if err != nil {
			t.Fatalf("config.Load(duration flags): %v", err)
		}
		if flagCfg.Auth.InviteTTL != 5*24*time.Hour || flagCfg.Auth.ResetTokenMaxTTL != 3*24*time.Hour {
			t.Errorf("InviteTTL/ResetTokenMaxTTL = %s/%s, want 5d/3d", flagCfg.Auth.InviteTTL, flagCfg.Auth.ResetTokenMaxTTL)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		badCases := [][]string{
			{"--registration-mode", "invalid"},
			{"--session-ttl", "30m"},
			{"--session-idle-ttl", "5m"},
			{"--session-ttl", "2h", "--session-idle-ttl", "3h"},
			{"--reset-token-ttl", "10s"},
			{"--reset-token-max-ttl", "200h"},
			{"--reset-token-ttl", "2h", "--reset-token-max-ttl", "1h"},
			{"--invite-ttl", "30s"},
			{"--invite-ttl", "366d"},
			{"--invite-ttl", "1mo"},
			{"--session-ttl", "1y"},
			{"--trusted-proxies", "not-an-ip"},
			{"--argon2-max-concurrent", "0"},
			{"--public-base-url", "ftp://example.com"},
			{"--public-base-url", "https://user:pass@example.com"},
			{"--public-base-url", "https://example.com/?a=1"},
			{"--public-base-url", "https://example.com", "--allow-insecure-cookies"},
		}
		for _, args := range badCases {
			if _, err := config.Load(args); err == nil {
				t.Errorf("config.Load(%v) succeeded, want error", args)
			}
		}

		t.Setenv("MOMIJI_SETUP_TOKEN", "too-short")
		if _, err := config.Load(nil); err == nil {
			t.Error("expected error for short MOMIJI_SETUP_TOKEN")
		}
		t.Setenv("MOMIJI_SETUP_TOKEN", "  0123456789abcdef0123456789abcdef  ")
		if _, err := config.Load(nil); err == nil {
			t.Error("expected error for setup token with whitespace")
		}
		t.Setenv("MOMIJI_SETUP_TOKEN", "0123456789abcdef0123456789abcdef")
		if _, err := config.Load(nil); err != nil {
			t.Errorf("valid 32-char setup token failed: %v", err)
		}

		// Range validation messages use clean duration formatting (e.g. 365d, 7d) rather than 8760h0m0s.
		if _, err := config.Load([]string{"--invite-ttl", "400d"}); err == nil || !strings.Contains(err.Error(), "365d") {
			t.Errorf("invite-ttl range error = %v, want formatted 365d bound", err)
		}
		if _, err := config.Load([]string{"--reset-token-max-ttl", "8d"}); err == nil || !strings.Contains(err.Error(), "7d") {
			t.Errorf("reset-token-max-ttl range error = %v, want formatted 7d bound", err)
		}
	})

	t.Run("user CLI env config", func(t *testing.T) {
		clearBaseEnv(t)
		clearSyncEnv(t)

		t.Setenv("MOMIJI_RESET_TOKEN_TTL", "45m")
		t.Setenv("MOMIJI_RESET_TOKEN_MAX_TTL", "3d")
		t.Setenv("MOMIJI_INVITE_TTL", "14d")

		cliCfg, err := config.LoadUserCLIAuthConfigFromEnv()
		if err != nil {
			t.Fatalf("LoadUserCLIAuthConfigFromEnv: %v", err)
		}
		if cliCfg.ResetTokenTTL != 45*time.Minute || cliCfg.ResetTokenMaxTTL != 3*24*time.Hour || cliCfg.InviteTTL != 14*24*time.Hour {
			t.Errorf("unexpected CLI auth config: %+v", cliCfg)
		}

		t.Setenv("MOMIJI_INVITE_TTL", "1mo")
		if _, err := config.LoadUserCLIAuthConfigFromEnv(); err == nil {
			t.Fatal("expected error for invalid MOMIJI_INVITE_TTL=1mo")
		}
		t.Setenv("MOMIJI_INVITE_TTL", "400d")
		if _, err := config.LoadUserCLIAuthConfigFromEnv(); err == nil || !strings.Contains(err.Error(), "365d") {
			t.Errorf("expected formatted 365d range error, got %v", err)
		}
	})

	t.Run("sync URL validation redacts query secrets and malformed raw URLs", func(t *testing.T) {
		const secret = "supersecretquerytoken"
		for _, bad := range []string{
			"http://example.com/wadoku.tar.xz?token=" + secret,
			"https://user:" + secret + "@example.com/wadoku.tar.xz?token=" + secret,
			"https://example.com/bad\x7furl?token=" + secret,
		} {
			clearBaseEnv(t)
			clearSyncEnv(t)
			t.Setenv("MOMIJI_SYNC_WADOKU_URL", bad)
			if _, err := config.Load(nil); err == nil || strings.Contains(err.Error(), secret) {
				t.Errorf("config.Load(MOMIJI_SYNC_WADOKU_URL=%q) = %v, want error without secret", bad, err)
			}
		}
	})
}
