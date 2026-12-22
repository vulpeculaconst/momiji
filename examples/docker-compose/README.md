# Momiji Docker Compose Example

This directory provides a production-oriented Docker Compose setup for running Momiji in a non-root (`65532:65532`) read-only distroless container with persistent SQLite storage.

Pre-built multi-architecture images (`linux/amd64` and `linux/arm64`) are published to GHCR at `ghcr.io/vulpeculaconst/momiji`.

## 1. Quick Start

```bash
cp .env.example .env
```

Review `.env` before starting:

- **Image tag (`MOMIJI_IMAGE`)**: Defaults to `ghcr.io/vulpeculaconst/momiji:main`. Pin a specific release tag (for example `ghcr.io/vulpeculaconst/momiji:0.1.0-alpha.4`) for reproducible deployments, or `:latest` once stable `0.1.0+` releases are published.
- **Behind an HTTPS reverse proxy (recommended)**: keep `MOMIJI_ALLOW_INSECURE_COOKIES=false`, set `MOMIJI_PUBLIC_BASE_URL=https://your-domain.example`, and set `MOMIJI_TRUSTED_PROXIES` to your proxy IP/CIDR (for example `127.0.0.1,172.16.0.0/12`).
- **Local plain-HTTP LAN only** (such as `http://momiji.local:8080`): set `MOMIJI_ALLOW_INSECURE_COOKIES=true` so browser session cookies work without TLS.

Pull and start Momiji:

```bash
docker compose pull
docker compose up -d
```

On an empty database with `MOMIJI_ALLOW_INITIAL_SETUP=true` and `MOMIJI_SETUP_TOKEN` unset, Momiji logs a generated one-time initial admin setup token on first start:

```bash
docker compose logs momiji
```

## 2. Building Locally (Optional)

If you prefer building from source instead of pulling pre-built multi-arch images from GHCR, uncomment the `build:` block in `compose.yaml` or run from the repository root:

```bash
# Native single-architecture build
make image

# Cross-build a specific architecture (e.g. linux/arm64)
make image IMAGE_PLATFORM=linux/arm64

# Multi-architecture OCI archive or registry push
make image-multiarch IMAGE_PLATFORMS=linux/amd64,linux/arm64
```

To transfer a locally built single-arch image without a registry:

```bash
docker save -o momiji-image.tar momiji:latest   # or podman save
scp momiji-image.tar user@target-host:/tmp/
ssh user@target-host 'docker load -i /tmp/momiji-image.tar && rm -f /tmp/momiji-image.tar'
```

Then set `MOMIJI_IMAGE=momiji:latest` in `.env` and run `docker compose up -d`.

## 3. Syncing the Lexicon

Momiji starts with an empty kanji/radical lexicon until you run a lexicon sync. Built-in Kangxi radicals are always included; KANJIDIC2, KRADFILE, JMdict (vocabulary and German kanji glosses), JmdictFurigana (per-kanji reading alignment), and KanjiVG stroke order are fetched from their configured HTTPS URLs (or read from a local source directory).

### Option A: One-shot CLI sync (recommended)

Run `momiji sync` via `docker compose run --rm`:

```bash
docker compose run --rm momiji sync
```

This works whether the `momiji` server container is running or stopped: both share the `momiji-data:/data` volume under UID/GID `65532:65532` with SQLite WAL mode, and CLI sync leaves live server jobs untouched.

Useful flags:

```bash
# Sync only Joyo kanji, or all KANJIDIC2 kanji (default scope is "standard")
docker compose run --rm momiji sync --scope joyo
docker compose run --rm momiji sync --scope all

# Control JMdict vocabulary scope: none, common (default), or all
docker compose run --rm momiji sync --vocab-scope none
docker compose run --rm momiji sync --vocab-scope all

# Force re-import even if upstream source metadata is unchanged
docker compose run --rm momiji sync --force

# Overwrite curated fields instead of merging (default mode is "merge")
docker compose run --rm momiji sync --mode overwrite
```

### Option B: Sync automatically on startup

Set `MOMIJI_SYNC_ON_STARTUP=true` in `.env` and recreate the service (`docker compose up -d`). On startup, Momiji triggers an asynchronous background sync job and skips unchanged upstream sources on subsequent restarts.

### Option C: Sync from the Admin UI or HTTP API

Set `MOMIJI_ENABLE_JOBS_API=true` in `.env` and recreate the service (`docker compose up -d`). Admins can then start and monitor sync jobs from the Admin UI or via `POST /api/v1/lexicon/sync`.

### JMdict vocabulary, JmdictFurigana, German overlays & offline local archives

- **EDRDG `JMdict.gz` (enabled by default)**: Momiji syncs bilingual (`en`/`de`) vocabulary entries controlled by `MOMIJI_SYNC_VOCAB_SCOPE` / `--vocab-scope` (`none`, `common` default, or `all`) and extracts single-kanji German glosses whose readings match KANJIDIC2 `on`/`kun` readings. Leave `MOMIJI_SYNC_JMDICT_URL` unset (commented out) to use the built-in default (`https://www.edrdg.org/pub/Nihongo/JMdict.gz`), or uncomment `MOMIJI_SYNC_JMDICT_URL=` (explicit empty string) in `.env` / `compose.yaml` to disable JMdict sync.
- **`JmdictFurigana` (enabled by default)**: Momiji aligns per-kanji readings and rendaku/okurigana forms against `JmdictFurigana` (falling back to a heuristic DP aligner for missing pairs). Leave `MOMIJI_SYNC_JMDICT_FURIGANA_URL` unset (commented out) to use the built-in default release archive, or uncomment `MOMIJI_SYNC_JMDICT_FURIGANA_URL=` (explicit empty string) in `.env` / `compose.yaml` to disable JmdictFurigana sync.
- **Curated German Overlay (`kanji_glosses_de.json` / `.json.gz`)**: Set `MOMIJI_SYNC_KANJI_DE_URL=<https-url>` in `.env` (or place `kanji_glosses_de.json(.gz)` in `./sources/`). Overlay entries take precedence over `JMdict.gz` and fill bound-morpheme kanji; unverified entries (`"verified": false`) are skipped by default unless `MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES=true` is set.

  ```json
  {
    "schemaVersion": 1,
    "source": {
      "name": "Course German Kanji Glossary",
      "holder": "Example University",
      "license": "CC BY-SA 4.0",
      "licenseUrl": "https://creativecommons.org/licenses/by-sa/4.0/",
      "sourceUrl": "https://example.edu/kanji-de",
      "notice": "Attribution text surfaced in /api/v1/lexicon/attributions."
    },
    "entries": [
      {
        "character": "学",
        "meanings": ["lernen", "Wissenschaft", "Schule"],
        "origin": "human",
        "verified": true
      }
    ]
  }
  ```

  (`origin` must be `"human"`, `"external"`, or `"ai_assisted"`.)

- **Disable KanjiVG stroke-order download**: leave `MOMIJI_SYNC_KANJIVG_URL` commented out to keep the default KanjiVG release, or uncomment `MOMIJI_SYNC_KANJIVG_URL=` (explicit empty string) in `.env` / `compose.yaml` to skip KanjiVG.
- **Offline / pre-downloaded sources**: place `kanjidic2.xml(.gz)`, `kradfile(.gz)`, and optional `JMdict(.gz)`, `JmdictFurigana.json.tar.gz` / `JmdictFurigana.json.gz` / `JmdictFurigana.json.zip` / `JmdictFurigana.json`, `kanji_glosses_de.json(.gz)`, or `kanjivg-*.zip` in `./sources/`, uncomment `- ./sources:/sources:ro` in `compose.yaml`, and either set `MOMIJI_SYNC_SOURCE_DIR=/sources` in `.env` or run:

```bash
docker compose run --rm -v ./sources:/sources:ro momiji sync --source-dir /sources
```

### Scheduled syncs (cron)

To refresh upstream lexicon sources periodically on the host (for example weekly on Sunday at 04:00):

```cron
0 4 * * 0 cd /path/to/momiji/examples/docker-compose && docker compose run --rm -T momiji sync
```

## 4. Storage, Permissions & Admin CLI

- **Named volume (default)**: `momiji-data:/data` is initialized with `0700` permissions owned by `65532:65532` in the image.
- **Host bind mount (optional)**: if you replace `momiji-data:/data` with `./data:/data`, pre-create the host directory with matching ownership and permissions:

  ```bash
  mkdir -p ./data
  sudo chown 65532:65532 ./data
  chmod 700 ./data
  ```

- **Break-glass user CLI**: run user administration commands against the same volume with `docker compose run --rm`:

  ```bash
  docker compose run --rm momiji user list
  docker compose run --rm momiji user create --username admin --role admin
  ```

- **Health check**: probe `GET http://localhost:8080/healthz` externally (for example from Caddy, Nginx, or a systemd timer); the distroless image intentionally contains no shell or `curl`.
