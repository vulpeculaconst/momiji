# Configuration & Operator UX
> Layered YAML/JSON/env/`*_FILE` config loading, `SecretString` hygiene, aggregated startup validation, and `momiji config` CLI UX.

**Read when:** Adding or modifying `internal/config`, YAML/JSON config schemas, `MOMIJI_*` env vars, `*_FILE` secrets, `momiji config` subcommands, or startup validation guards.

## Rules

| Do | Don't |
|---|---|
| Parse and validate `internal/config` once in `cmd/momiji` (shared across the root command and all subcommands; see `cmd/momiji`); pass narrow typed structs to features. | Import `internal/config` or call `os.Getenv` inside feature packages or adapters. |
| Support `.yaml`/`.yml` (canonical in docs via `go.yaml.in/yaml/v4` with `WithKnownFields()` + `WithUniqueKeys()`) and `.json` (strict `encoding/json` `DisallowUnknownFields()`); reject unknown extensions. | Sniff formats, accept unknown keys silently, or override struct `UnmarshalYAML` (drops `WithKnownFields()`). |
| Use a nested `snake_case` hierarchy without repeating parent prefixes (e.g., `auth.session.ttl` / `auth.session.idle_ttl`, not flat `auth.session_ttl`); derive `MOMIJI_<PATH>` mechanically from the nested path and track presence with `os.LookupEnv`. | Repeat parent prefixes, invent divergent env names, or treat empty env strings inconsistently. |
| Express every behavior toggle as an explicit, fail-closed capability flag. | Branch on environment mode (`isDev`, `MOMIJI_ENV`, `dev`/`staging`/`prod`) in config, features, or adapters. |
| Load secrets via `*_FILE` or env; hard-fail if both direct secret and `*_FILE` are set. | Add secret CLI flags (exposes values via `/proc/<pid>/cmdline`). |
| Aggregate **all** validation errors at startup (`yaml.path (MOMIJI_VAR, --flag): message`) and redact URLs in error text. | Fail on the first invalid field or echo raw URLs containing credentials. |

### Precedence & Merge Semantics
1. **Compiled safe defaults** — zero config file needed for bare binary (`./momiji`), `make dev`, or container.
2. **Optional config file** — `--config` overrides `MOMIJI_CONFIG` (no implicit cwd auto-discovery).
3. **`MOMIJI_*` env overrides** — `os.LookupEnv` uniformly; explicit `""` or YAML `null` disables optional `*string` URLs/strings (e.g., optional feed URLs). Slices (e.g., proxy, origin, and scope lists) replace wholesale via env.
4. **`*_FILE` secret paths** — bounded 64 KiB read, reject directories and empty content after stripping one trailing `\r?\n`; emit startup `Warn` when `mode & 0o077 != 0` (do not hard-fail for `0444` container bind mounts).
5. **Explicit CLI flags** — supported consistently across the root command and all subcommands (including `momiji --config ... <subcmd>`).

### Secret Redaction & Operator CLI
- **`SecretString`:** wrap secrets with value-receiver `LogValue()`, `String()`, `GoString()`, `MarshalJSON()`, and `MarshalYAML()` returning `"[REDACTED]"`.
- **`momiji config check [--config path]`:** strict parse + secret-file read + full aggregated validation (no DB open; exits `0`/`1`).
- **`momiji config show [--config path] [--format yaml|json] [--sources]`:** redacted effective config with per-key origin (`default` | `file` | `env` | `file-secret` | `flag`).
- **`momiji config schema`:** emits JSON Schema 2020-12 (also generated into `schemas/config.schema.json` by `make generate` for IDE autocomplete).

### Schema Design Rules & Source of Truth
- **Sole live source of truth:** `internal/config` and generated `schemas/config.schema.json` define the live keys, types, and defaults—inspect them directly instead of duplicating flag inventories here.
- **Nested grouping:** group related keys into nested structs without repeating parent prefixes (see rule above).
- **Durations:** use a shared human-readable duration type (e.g., `30d`, `15m`) instead of ambiguous integer units.
- **Disableable optionals:** use `*string` for optional URLs/strings so explicit `""` or YAML `null` disables them.
- **Secrets:** wrap secret values in `SecretString` paired with `*_file`/`*_FILE` (strict XOR with direct secret).
- **Multi-instance collections:** keep object arrays (e.g., identity providers) config-file-canonical rather than flattening them into env vars.

### Fail-Closed Startup Guards
- **Hard fail:** contradictory security flags (e.g., insecure cookies with an `https://` public base URL); missing prerequisites for enabled features (e.g., enabled OIDC providers without a valid `https://` public base URL); dual secret sources (direct secret and `*_FILE` both set); invalid, duplicate, or reserved provider slugs or issuers; inverted bounds (e.g., idle TTL > absolute TTL).
- **Startup `Warn`:** non-loopback bind without a public base URL; bootstrap secret supplied while bootstrap is disabled; group/world-readable secret files (`mode & 0o077 != 0`).

**See also:** [security-hardening.md](./security-hardening.md) · [architecture-boundaries.md](./architecture-boundaries.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
