// Command momiji runs the Momiji HTTP application server and CLI subcommands.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/auth"
	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/buildinfo"
	"github.com/vulpeculaconst/momiji/internal/collections"
	"github.com/vulpeculaconst/momiji/internal/config"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/jobs"
	"github.com/vulpeculaconst/momiji/internal/kanji"
	"github.com/vulpeculaconst/momiji/internal/lexicon"
	"github.com/vulpeculaconst/momiji/internal/lexiconsync"
	"github.com/vulpeculaconst/momiji/internal/overlays"
	"github.com/vulpeculaconst/momiji/internal/radicals"
	"github.com/vulpeculaconst/momiji/internal/search"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/srs"
	"github.com/vulpeculaconst/momiji/internal/study"
	"github.com/vulpeculaconst/momiji/internal/users"
	"github.com/vulpeculaconst/momiji/internal/vocab"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

var _ server.HealthChecker = (*db.DB)(nil)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "momiji: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "sync":
			return runSync(ctx, args[1:])
		case "user":
			return runUserCLI(ctx, args[1:])
		}
	}

	cfg, err := config.Load(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if cfg.ShowVersion {
		fmt.Println(buildinfo.Current().String())
		return nil
	}

	return runServer(ctx, cfg)
}

func runSync(ctx context.Context, args []string) error {
	syncCfg, err := config.LoadSync(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := newLogger(syncCfg.LogLevel, syncCfg.LogFormat)
	slog.SetDefault(logger)

	database, err := openAndMigrateDB(ctx, syncCfg.DBPath, logger)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown after ctx is cancelled.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	jobRunner := pkgjobs.NewRunner(jobs.NewSQLiteStore(database), publicid.New, logger)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if shutErr := jobRunner.Shutdown(shutdownCtx); shutErr != nil {
			logger.ErrorContext(shutdownCtx, "shutdown job runner", slog.Any("error", shutErr))
		}
	}()

	// Do not call jobRunner.RecoverStale from CLI sync so live server jobs are untouched.

	sourceCfg := lexiconsync.SourceConfig{
		SourceDir:              syncCfg.SourceDir,
		KanjidicURL:            syncCfg.KanjidicURL,
		KradfileURL:            syncCfg.KradfileURL,
		JMdictURL:              syncCfg.JMdictURL,
		JMdictFuriganaURL:      syncCfg.JMdictFuriganaURL,
		KanjiDEURL:             syncCfg.KanjiDEURL,
		KanjiVGURL:             syncCfg.KanjiVGURL,
		WaDokuURL:              syncCfg.WaDokuURL,
		AllowUnverifiedGlosses: syncCfg.AllowUnverifiedGlosses,
		UserAgent:              "Momiji/" + buildinfo.Current().Version,
	}
	syncService := lexiconsync.NewService(database, jobRunner, sourceCfg, &lexiconsync.HTTPSourceLoader{}, logger)

	opts := lexiconsync.SyncOptions{
		Scope:      lexiconsync.Scope(syncCfg.Scope),
		VocabScope: lexiconsync.VocabScope(syncCfg.VocabScope),
		MergeMode:  lexiconsync.MergeMode(syncCfg.Mode),
		Force:      syncCfg.Force,
	}
	if _, runErr := syncService.RunSync(ctx, authz.System("cli-sync"), pkgjobs.TriggerCLI, opts); runErr != nil {
		return runErr
	}
	return nil
}

func runServer(ctx context.Context, cfg config.Config) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := newLogger(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(logger)

	if cfg.Auth.AllowInsecureCookies {
		logger.WarnContext(ctx, "insecure session cookies enabled (MOMIJI_ALLOW_INSECURE_COOKIES=true); use only behind local plain HTTP")
	}

	database, err := openAndMigrateDB(ctx, cfg.DBPath, logger)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown after ctx is cancelled.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	jobRunner := pkgjobs.NewRunner(jobs.NewSQLiteStore(database), publicid.New, logger)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if shutErr := jobRunner.Shutdown(shutdownCtx); shutErr != nil {
			logger.ErrorContext(shutdownCtx, "shutdown job runner", slog.Any("error", shutErr))
		}
	}()

	// Do not call jobRunner.RecoverStale from CLI sync so live server jobs are untouched.

	hasher, err := auth.NewHasher(cfg.Auth.Argon2MaxConcurrent)
	if err != nil {
		return err
	}
	setupMgr, err := auth.NewSetupTokenManager(ctx, database, cfg.Auth.AllowInitialSetup, cfg.Auth.SetupToken, logger)
	if err != nil {
		return err
	}
	limiter, err := auth.NewRateLimiter(cfg.Auth.TrustedProxies)
	if err != nil {
		return err
	}

	authSvc := auth.NewService(database, hasher, setupMgr, limiter, cfg.Auth, cfg.Sync.EnableJobsAPI, logger)
	waitAuthCleanup := authSvc.StartCleanupLoop(ctx)
	defer waitAuthCleanup()

	usersSvc := users.NewService(database, hasher, authSvc, limiter, cfg.Auth, cfg.Sync.EnableJobsAPI, logger)
	overlaySvc := overlays.NewService(database, logger)
	collectionSvc := collections.NewService(database, logger)
	studySvc := study.NewService(database, logger)
	studyCleanupCtx, cancelStudyCleanup := context.WithCancel(ctx)
	waitStudyCleanup := studySvc.StartCleanupLoop(studyCleanupCtx)
	defer func() {
		cancelStudyCleanup()
		waitStudyCleanup()
	}()
	srsSvc := srs.NewService(database, logger)
	srsCleanupCtx, cancelSRSCleanup := context.WithCancel(ctx)
	waitSRSCleanup := srsSvc.StartCleanupLoop(srsCleanupCtx)
	defer func() {
		cancelSRSCleanup()
		waitSRSCleanup()
	}()

	sourceCfg := lexiconsync.SourceConfig{
		SourceDir:              cfg.Sync.SourceDir,
		KanjidicURL:            cfg.Sync.KanjidicURL,
		KradfileURL:            cfg.Sync.KradfileURL,
		JMdictURL:              cfg.Sync.JMdictURL,
		JMdictFuriganaURL:      cfg.Sync.JMdictFuriganaURL,
		KanjiDEURL:             cfg.Sync.KanjiDEURL,
		KanjiVGURL:             cfg.Sync.KanjiVGURL,
		WaDokuURL:              cfg.Sync.WaDokuURL,
		AllowUnverifiedGlosses: cfg.Sync.AllowUnverifiedGlosses,
		UserAgent:              "Momiji/" + buildinfo.Current().Version,
	}
	syncService := lexiconsync.NewService(database, jobRunner, sourceCfg, &lexiconsync.HTTPSourceLoader{}, logger)

	var spaHandler http.Handler
	if cfg.StaticDir != "" {
		spaHandler = server.NewSPAHandler(os.DirFS(cfg.StaticDir), server.SPAOptions{DisableCache: true})
	} else {
		spaHandler, err = server.NewEmbeddedSPAHandler()
		if err != nil {
			return err
		}
	}

	authHandler := auth.NewHandler(authSvc, cfg.Auth.AllowInsecureCookies, cfg.Auth.SessionTTL, logger)
	usersHandler := users.NewHandler(usersSvc, cfg.Auth.AllowInsecureCookies, cfg.Auth.SessionTTL, logger)
	radicalsHandler := radicals.NewHandler(radicals.NewService(database, cfg.Auth.PublicLexiconRead), logger)
	kanjiHandler := kanji.NewHandler(kanji.NewService(database, cfg.Auth.PublicLexiconRead), logger)
	vocabHandler := vocab.NewHandler(vocab.NewService(database, cfg.Auth.PublicLexiconRead), logger)
	lexiconHandler := lexicon.NewHandler(lexicon.NewService(database, cfg.Auth.PublicLexiconRead), logger)
	overlaysHandler := overlays.NewHandler(overlaySvc, limiter, logger)
	collectionsHandler := collections.NewHandler(collectionSvc, limiter, logger)
	studyHandler := study.NewHandler(studySvc, limiter, logger)
	srsHandler := srs.NewHandler(srsSvc, limiter, logger)
	jobsHandler := jobs.NewHandler(jobRunner, logger, cfg.Sync.EnableJobsAPI)
	syncHandler := lexiconsync.NewHandler(syncService, logger, cfg.Sync.EnableJobsAPI)

	//nolint:contextcheck // NewServer wires request-time HTTP handlers rather than executing with startup ctx.
	handler, err := server.NewServer(server.Options{
		TrustedOrigins:       cfg.TrustedOrigins,
		Health:               database,
		SPA:                  spaHandler,
		ExposeOpenAPI:        cfg.ExposeOpenAPI,
		AllowInsecureCookies: cfg.Auth.AllowInsecureCookies,
		Authenticator:        auth.NewAuthenticatorAdapter(authSvc),
		Logger:               logger,
		RouteMaxBodyBytes:    collections.ImportRouteMaxBodyBytes(),
		RegisterAPI: func(api huma.API) {
			authHandler.Register(api)
			usersHandler.Register(api)
			radicalsHandler.Register(api)
			kanjiHandler.Register(api)
			vocabHandler.Register(api)
			lexiconHandler.Register(api)
			overlaysHandler.Register(api)
			collectionsHandler.Register(api)
			studyHandler.Register(api)
			srsHandler.Register(api)
			jobsHandler.Register(api)
			syncHandler.Register(api)
		},
	})
	if err != nil {
		return err
	}

	if cfg.Sync.SyncOnStartup {
		if _, startErr := syncService.StartAsync(ctx, authz.System("startup-sync"), pkgjobs.TriggerStartup, lexiconsync.SyncOptions{
			Scope:      lexiconsync.Scope(cfg.Sync.Scope),
			VocabScope: lexiconsync.VocabScope(cfg.Sync.VocabScope),
			MergeMode:  lexiconsync.MergeMode(cfg.Sync.Mode),
		}); startErr != nil {
			if errors.Is(startErr, lexiconsync.ErrAlreadyRunning) || errors.Is(startErr, pkgjobs.ErrAlreadyRunning) {
				logger.WarnContext(ctx, "startup lexicon sync skipped: already running")
			} else {
				return fmt.Errorf("start startup lexicon sync: %w", startErr)
			}
		}
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	errCh := make(chan error, 1)
	go func() {
		bi := buildinfo.Current()
		logger.Info("starting http server",
			slog.String("addr", cfg.Addr),
			slog.String("log_format", cfg.LogFormat),
			slog.String("version", bi.Version),
			slog.String("commit", bi.ShortCommit()),
			slog.String("build_date", bi.BuildDate),
			slog.Bool("dirty", bi.Dirty),
			slog.String("go_version", bi.GoVersion),
		)
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case serveErr, ok := <-errCh:
		if ok && serveErr != nil {
			return fmt.Errorf("http server: %w", serveErr)
		}
		return nil
	case <-ctx.Done():
		stop()
		logger.Info("shutting down http server")
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
			_ = srv.Close()
			return fmt.Errorf("shutdown http server: %w", shutdownErr)
		}
		if err := jobRunner.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown job runner: %w", err)
		}
		if serveErr, ok := <-errCh; ok && serveErr != nil {
			return fmt.Errorf("http server: %w", serveErr)
		}
		return nil
	}
}

func openAndMigrateDB(ctx context.Context, dbPath string, logger *slog.Logger) (*db.DB, error) {
	database, err := db.Open(ctx, dbPath)
	if err != nil {
		return nil, err
	}

	applied, err := database.MigrateApplied(ctx)
	if err != nil {
		//nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on open/migrate failure cleanup.
		_ = database.Close()
		return nil, err
	}

	kanjiSynced, radicalsSynced, err := search.EnsureLexiconFTSPopulated(ctx, database)
	if err != nil {
		//nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on open/migrate failure cleanup.
		_ = database.Close()
		return nil, err
	}
	vocabSynced, err := search.EnsureVocabFTSPopulated(ctx, database)
	if err != nil {
		//nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on open/migrate failure cleanup.
		_ = database.Close()
		return nil, err
	}
	if kanjiSynced > 0 || radicalsSynced > 0 || vocabSynced > 0 {
		logger.InfoContext(ctx, "populated lexicon FTS index",
			slog.Int("kanji_indexed", kanjiSynced),
			slog.Int("radicals_indexed", radicalsSynced),
			slog.Int("vocab_indexed", vocabSynced),
		)
	}

	dbAttrs := []slog.Attr{
		slog.Int("migrations_applied", len(applied)),
		slog.Bool("in_memory", dbPath == ":memory:"),
		slog.String("db_path", dbPath),
	}
	if len(applied) > 0 {
		dbAttrs = append(dbAttrs, slog.Any("applied_migrations", applied))
	}
	logger.LogAttrs(ctx, slog.LevelInfo, "database ready", dbAttrs...)
	return database, nil
}

func newLogger(logLevel, logFormat string) *slog.Logger {
	var level slog.Level
	switch logLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if logFormat == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.New(server.NewContextLogHandler(handler))
}
