package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"github.com/vulpeculaconst/momiji/internal/auth"
	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/config"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/users"
	"github.com/vulpeculaconst/momiji/pkg/duration"
)

type cliCommonFlags struct {
	dbPath    string
	logLevel  string
	logFormat string
}

func registerCommonCLIFlags(fs *flag.FlagSet, c *cliCommonFlags) {
	c.dbPath, c.logLevel, c.logFormat = config.DefaultCommonCLIFlags()
	fs.StringVar(&c.dbPath, "db", c.dbPath, "SQLite database path")
	fs.StringVar(&c.logLevel, "log-level", c.logLevel, "log level (debug, info, warn, error)")
	fs.StringVar(&c.logFormat, "log-format", c.logFormat, "log format (json or text)")
}

func runUserCLI(ctx context.Context, args []string) error {
	return runUserCLIWithIO(ctx, args, os.Stdin, os.Stdout, os.Stderr)
}

func runUserCLIWithIO(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printUserCLIUsage(stdout)
		return nil
	}

	sub := args[0]
	rest := args[1:]

	switch sub {
	case "create":
		return runUserCreateCLI(ctx, rest, stdin, stdout, stderr)
	case "list":
		return runUserListCLI(ctx, rest, stdout, stderr)
	case "set-password":
		return runUserSetPasswordCLI(ctx, rest, stdin, stdout, stderr)
	case "set-role":
		return runUserSetRoleCLI(ctx, rest, stdout, stderr)
	case "disable":
		return runUserToggleDisabledCLI(ctx, rest, true, stdout, stderr)
	case "enable":
		return runUserToggleDisabledCLI(ctx, rest, false, stdout, stderr)
	case "reset-link":
		return runUserResetLinkCLI(ctx, rest, stdout, stderr)
	case "force-password-change":
		return runUserForcePasswordChangeCLI(ctx, rest, stdout, stderr)
	case "revoke-sessions":
		return runUserRevokeSessionsCLI(ctx, rest, stdout, stderr)
	case "invite":
		if len(rest) == 0 || rest[0] != "create" {
			return errors.New("usage: momiji user invite create [flags]")
		}
		return runUserInviteCreateCLI(ctx, rest[1:], stdout, stderr)
	default:
		printUserCLIUsage(stderr)
		return fmt.Errorf("unknown user subcommand %q", sub)
	}
}

func printUserCLIUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "Usage: momiji user <subcommand> [flags]")
	_, _ = fmt.Fprintln(w, "Subcommands:")
	_, _ = fmt.Fprintln(w, "  create                Create a user account")
	_, _ = fmt.Fprintln(w, "  list                  List user accounts")
	_, _ = fmt.Fprintln(w, "  set-password          Set a user password and revoke active sessions")
	_, _ = fmt.Fprintln(w, "  set-role              Change a user's global role")
	_, _ = fmt.Fprintln(w, "  disable               Disable a user account and revoke sessions")
	_, _ = fmt.Fprintln(w, "  enable                Re-enable a disabled user account")
	_, _ = fmt.Fprintln(w, "  reset-link            Generate a one-time password reset link")
	_, _ = fmt.Fprintln(w, "  force-password-change Require password change on next login")
	_, _ = fmt.Fprintln(w, "  revoke-sessions       Revoke all active sessions for a user")
	_, _ = fmt.Fprintln(w, "  invite create         Create a registration invite link")
}

func openUserCLIService(
	ctx context.Context,
	common cliCommonFlags,
	needsAuthCfg bool,
	needsHasher bool,
) (*db.DB, *users.Service, *slog.Logger, error) {
	if err := config.ValidateCommonDBAndLog(&common.dbPath, &common.logLevel, &common.logFormat); err != nil {
		return nil, nil, nil, err
	}

	var authCfg config.AuthConfig
	if needsAuthCfg || needsHasher {
		loaded, err := config.LoadUserCLIAuthConfigFromEnv()
		if err != nil {
			return nil, nil, nil, err
		}
		authCfg = loaded
	}

	logger := newLogger(common.logLevel, common.logFormat)
	database, err := openAndMigrateDB(ctx, common.dbPath, logger)
	if err != nil {
		return nil, nil, nil, err
	}

	var hasher users.PasswordHasher
	if needsHasher {
		h, err := auth.NewHasher(authCfg.Argon2MaxConcurrent)
		if err != nil {
			//nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on failure cleanup.
			_ = database.Close()
			return nil, nil, nil, err
		}
		hasher = h
	}

	// Never call jobRunner.RecoverStale from CLI user commands (would fail jobs running on live server).
	svc := users.NewService(database, hasher, nil, nil, authCfg, false, logger)
	return database, svc, logger, nil
}

func runUserCreateCLI(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	var (
		username           string
		email              string
		displayName        string
		roleStr            = "user"
		mustChangePassword bool
		passwordStdin      bool
		generateResetLink  bool
		ttlFlag            time.Duration
		publicBaseURL      string
	)

	fs := flag.NewFlagSet("momiji user create", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)
	fs.StringVar(&username, "username", "", "unique username")
	fs.StringVar(&email, "email", "", "optional email address")
	fs.StringVar(&displayName, "display-name", "", "optional display name")
	fs.StringVar(&roleStr, "role", roleStr, "global role (user, curator, admin)")
	fs.BoolVar(&mustChangePassword, "must-change-password", false, "require password change on next login")
	fs.BoolVar(&passwordStdin, "password-stdin", false, "read password from stdin (strips a single trailing newline)")
	fs.BoolVar(&generateResetLink, "generate-reset-link", false, "generate a one-time reset link instead of setting a password")
	fs.Var(duration.Flag(&ttlFlag), "ttl", "optional reset link lifetime (e.g. 30m, 24h, 5d)")
	fs.StringVar(&publicBaseURL, "public-base-url", "", "optional public base URL for formatting reset link")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	ttlSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "ttl" {
			ttlSet = true
		}
	})

	role, err := authz.ParseGlobalRole(strings.TrimSpace(roleStr))
	if err != nil {
		return err
	}

	var password string
	if !generateResetLink {
		password, err = readCLIPassword(stdin, stderr, passwordStdin)
		if err != nil {
			return err
		}
	} else if passwordStdin {
		return errors.New("cannot combine --password-stdin and --generate-reset-link")
	}

	database, svc, logger, err := openUserCLIService(ctx, common, generateResetLink, !generateResetLink)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	var ttlPtr *time.Duration
	if ttlSet {
		ttlPtr = &ttlFlag
	}

	res, err := svc.AdminCreateUser(ctx, authz.System("cli"), users.AdminCreateUserInput{
		Username:              username,
		Email:                 email,
		DisplayName:           displayName,
		GlobalRole:            role,
		Password:              password,
		MustChangePassword:    mustChangePassword,
		GenerateResetLink:     generateResetLink,
		ResetLinkTTL:          ttlPtr,
		ResetSource:           "cli",
		PublicBaseURLOverride: publicBaseURL,
	})
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(stdout, "Created user %s (id=%s, role=%s)\n", res.User.Username, res.User.ID, res.User.GlobalRole)
	if res.ResetLink != nil {
		printTokenLink(stdout, "Reset", *res.ResetLink)
	}
	return nil
}

func runUserListCLI(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	var role, status string
	format := "table"

	fs := flag.NewFlagSet("momiji user list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)
	fs.StringVar(&role, "role", "", "filter by global role")
	fs.StringVar(&status, "status", "", "filter by status (active, disabled)")
	fs.StringVar(&format, "format", format, "output format (table, json)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if format != "table" && format != "json" {
		return fmt.Errorf("invalid format %q (must be table or json)", format)
	}

	database, svc, logger, err := openUserCLIService(ctx, common, false, false)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	res, err := svc.ListUsers(ctx, authz.System("cli"), users.ListUsersFilter{
		Role:   role,
		Status: status,
		Limit:  100,
	})
	if err != nil {
		return err
	}

	if res.Total > len(res.Items) {
		_, _ = fmt.Fprintf(stderr, "Warning: showing %d of %d matching users.\n", len(res.Items), res.Total)
	}

	if format == "json" {
		dtos := make([]users.AdminUserDTO, 0, len(res.Items))
		for _, u := range res.Items {
			dtos = append(dtos, users.ToAdminUserDTO(u))
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(struct {
			Items []users.AdminUserDTO `json:"items"`
			Total int                  `json:"total"`
		}{
			Items: dtos,
			Total: res.Total,
		})
	}

	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "ID\tUSERNAME\tROLE\tSTATUS\tMUST_CHANGE_PW\tEMAIL")
	for _, u := range res.Items {
		st := "active"
		if u.DisabledAt != nil {
			st = "disabled"
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%t\t%s\n", u.ID, u.Username, u.GlobalRole, st, u.MustChangePassword, u.Email)
	}
	return tw.Flush()
}

func runUserSetRoleCLI(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	var roleStr string

	fs := flag.NewFlagSet("momiji user set-role", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)
	fs.StringVar(&roleStr, "role", "", "target global role (user, curator, admin)")

	target, err := parseTargetWithFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	role, err := authz.ParseGlobalRole(strings.TrimSpace(roleStr))
	if err != nil {
		return err
	}

	database, svc, logger, err := openUserCLIService(ctx, common, false, false)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	uid, err := svc.ResolveUserPublicID(ctx, target)
	if err != nil {
		return err
	}
	updated, err := svc.AdminPatchUser(ctx, authz.System("cli"), uid, users.AdminPatchUserInput{
		HasGlobalRole: true,
		GlobalRole:    role,
	})
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "Updated %s (%s) role to %s\n", updated.Username, updated.ID, updated.GlobalRole)
	return nil
}

func runUserToggleDisabledCLI(ctx context.Context, args []string, disabled bool, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	name := "momiji user enable"
	if disabled {
		name = "momiji user disable"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)

	target, err := parseTargetWithFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	database, svc, logger, err := openUserCLIService(ctx, common, false, false)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	uid, err := svc.ResolveUserPublicID(ctx, target)
	if err != nil {
		return err
	}
	updated, err := svc.AdminPatchUser(ctx, authz.System("cli"), uid, users.AdminPatchUserInput{
		HasDisabled: true,
		Disabled:    disabled,
	})
	if err != nil {
		return err
	}
	state := "enabled"
	if disabled {
		state = "disabled"
	}
	_, _ = fmt.Fprintf(stdout, "User %s (%s) is now %s\n", updated.Username, updated.ID, state)
	return nil
}

func runUserForcePasswordChangeCLI(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	fs := flag.NewFlagSet("momiji user force-password-change", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)

	target, err := parseTargetWithFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	database, svc, logger, err := openUserCLIService(ctx, common, false, false)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	uid, err := svc.ResolveUserPublicID(ctx, target)
	if err != nil {
		return err
	}
	updated, err := svc.AdminPatchUser(ctx, authz.System("cli"), uid, users.AdminPatchUserInput{
		HasMustChangePassword: true,
		MustChangePassword:    true,
	})
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "Flagged %s (%s) for password change on next login\n", updated.Username, updated.ID)
	return nil
}

func runUserSetPasswordCLI(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	var passwordStdin bool
	var mustChangePassword bool

	fs := flag.NewFlagSet("momiji user set-password", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)
	fs.BoolVar(&passwordStdin, "password-stdin", false, "read password from stdin (strips a single trailing newline)")
	fs.BoolVar(&mustChangePassword, "must-change-password", false, "require password change on next login")

	target, err := parseTargetWithFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	password, err := readCLIPassword(stdin, stderr, passwordStdin)
	if err != nil {
		return err
	}

	database, svc, logger, err := openUserCLIService(ctx, common, false, true)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	uid, err := svc.ResolveUserPublicID(ctx, target)
	if err != nil {
		return err
	}
	updated, err := svc.AdminSetPassword(ctx, authz.System("cli"), uid, password, mustChangePassword)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "Updated password for %s (%s) and revoked active sessions\n", updated.Username, updated.ID)
	return nil
}

func runUserRevokeSessionsCLI(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	fs := flag.NewFlagSet("momiji user revoke-sessions", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)

	target, err := parseTargetWithFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	database, svc, logger, err := openUserCLIService(ctx, common, false, false)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	uid, err := svc.ResolveUserPublicID(ctx, target)
	if err != nil {
		return err
	}
	if err := svc.RevokeUserSessions(ctx, authz.System("cli"), uid); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "Revoked all active sessions for %s (%s)\n", target, uid)
	return nil
}

func runUserResetLinkCLI(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	var ttlFlag time.Duration
	var publicBaseURL string

	fs := flag.NewFlagSet("momiji user reset-link", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)
	fs.Var(duration.Flag(&ttlFlag), "ttl", "optional reset link lifetime (e.g. 30m, 24h, 5d)")
	fs.StringVar(&publicBaseURL, "public-base-url", "", "optional public base URL for formatting link")

	target, err := parseTargetWithFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	ttlSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "ttl" {
			ttlSet = true
		}
	})

	database, svc, logger, err := openUserCLIService(ctx, common, true, false)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	uid, err := svc.ResolveUserPublicID(ctx, target)
	if err != nil {
		return err
	}
	var ttlPtr *time.Duration
	if ttlSet {
		ttlPtr = &ttlFlag
	}
	link, err := svc.CreateResetLink(ctx, authz.System("cli"), uid, ttlPtr, "cli", publicBaseURL)
	if err != nil {
		return err
	}
	printTokenLink(stdout, "Reset", link)
	return nil
}

func runUserInviteCreateCLI(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	var common cliCommonFlags
	roleStr := "user"
	maxUses := 1
	ttl := 7 * 24 * time.Hour
	var noExpiry bool
	var note string

	fs := flag.NewFlagSet("momiji user invite create", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registerCommonCLIFlags(fs, &common)
	fs.StringVar(&roleStr, "role", roleStr, "granted role (user, curator)")
	fs.IntVar(&maxUses, "max-uses", maxUses, "maximum registrations allowed")
	fs.Var(duration.Flag(&ttl), "ttl", "invite lifetime (e.g. 24h, 7d, 2w)")
	fs.BoolVar(&noExpiry, "no-expiry", false, "do not expire invite")
	fs.StringVar(&note, "note", "", "optional invite note")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	ttlSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "ttl" {
			ttlSet = true
		}
	})

	role, err := authz.ParseGlobalRole(strings.TrimSpace(roleStr))
	if err != nil {
		return err
	}

	database, svc, logger, err := openUserCLIService(ctx, common, true, false)
	if err != nil {
		return err
	}
	defer func() { //nolint:contextcheck // io.Closer runs best-effort PRAGMA optimize on shutdown.
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	var ttlPtr *time.Duration
	if ttlSet {
		ttlPtr = &ttl
	}

	res, err := svc.CreateInvite(ctx, authz.System("cli"), users.CreateInviteInput{
		GrantedRole: role,
		Note:        note,
		MaxUses:     &maxUses,
		TTL:         ttlPtr,
		NoExpiry:    noExpiry,
	})
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "Created invite %s (role=%s, max_uses=%d)\n", res.Invite.ID, res.Invite.GrantedRole, maxUses)
	printTokenLink(stdout, "Invite", res.Link)
	return nil
}

func printTokenLink(w io.Writer, label string, link users.GeneratedTokenLink) {
	_, _ = fmt.Fprintf(w, "%s token: %s\n", label, link.Token)
	_, _ = fmt.Fprintf(w, "%s path:  %s\n", label, link.Path)
	if link.URL != "" {
		_, _ = fmt.Fprintf(w, "%s url:   %s\n", label, link.URL)
	}
	if link.ExpiresAt != nil {
		_, _ = fmt.Fprintf(w, "Expires at: %s\n", link.ExpiresAt.Format(time.RFC3339))
	}
}

func parseTargetWithFlags(fs *flag.FlagSet, args []string) (string, error) {
	var positional []string
	remaining := args
	for len(remaining) > 0 {
		if err := fs.Parse(remaining); err != nil {
			return "", err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		positional = append(positional, rest[0])
		remaining = rest[1:]
	}
	if len(positional) != 1 || strings.TrimSpace(positional[0]) == "" {
		return "", fmt.Errorf("%s requires exactly one <username-or-id> argument", fs.Name())
	}
	return strings.TrimSpace(positional[0]), nil
}

func readCLIPassword(stdin io.Reader, stderr io.Writer, fromStdin bool) (string, error) {
	if fromStdin {
		raw, err := io.ReadAll(io.LimitReader(stdin, 4096))
		if err != nil {
			return "", fmt.Errorf("read password from stdin: %w", err)
		}
		pw := string(raw)
		if before, ok := strings.CutSuffix(pw, "\n"); ok {
			pw = strings.TrimSuffix(before, "\r")
		}
		if pw == "" {
			return "", errors.New("password read from stdin must not be empty")
		}
		return pw, nil
	}

	if f, ok := stdin.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		_, _ = fmt.Fprint(stderr, "Password: ")
		first, err := term.ReadPassword(int(f.Fd()))
		_, _ = fmt.Fprintln(stderr)
		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}
		_, _ = fmt.Fprint(stderr, "Confirm password: ")
		second, err := term.ReadPassword(int(f.Fd()))
		_, _ = fmt.Fprintln(stderr)
		if err != nil {
			return "", fmt.Errorf("read password confirmation: %w", err)
		}
		if string(first) != string(second) {
			return "", errors.New("passwords do not match")
		}
		return string(first), nil
	}

	return "", errors.New("no interactive TTY available; pass --password-stdin or --generate-reset-link")
}
