# Momiji Docker Compose Example

This directory provides a production-oriented Docker Compose setup for running Momiji in a non-root (`65532:65532`) read-only distroless container with persistent SQLite storage.

## 1. Quick Start

```bash
cp .env.example .env
```

Review `.env` before starting:

- **Behind an HTTPS reverse proxy (recommended)**: keep `MOMIJI_ALLOW_INSECURE_COOKIES=false`, set `MOMIJI_PUBLIC_BASE_URL=https://your-domain.example`, and set `MOMIJI_TRUSTED_PROXIES` to your proxy IP/CIDR (for example `127.0.0.1,172.16.0.0/12`).
- **Local plain-HTTP LAN only** (such as `http://raspberrypi.local:8080`): set `MOMIJI_ALLOW_INSECURE_COOKIES=true` so browser session cookies work without TLS.

Start Momiji:

```bash
docker compose up -d
```

On an empty database with `MOMIJI_ALLOW_INITIAL_SETUP=true` and `MOMIJI_SETUP_TOKEN` unset, Momiji logs a generated one-time initial admin setup token on first start:

```bash
docker compose logs momiji
```

## 2. Deploying on Raspberry Pi 5 (`linux/arm64`)

A Raspberry Pi 5 running 64-bit Raspberry Pi OS or Ubuntu uses `linux/arm64`. Cross-build the container image from the repository root on your workstation:

```bash
# Single-architecture build for Raspberry Pi 5 (64-bit)
make image IMAGE_PLATFORM=linux/arm64

# Or push a multi-architecture image index (amd64 + arm64) to a registry
make image-multiarch \
  IMAGE_PLATFORMS=linux/amd64,linux/arm64 \
  IMAGE_NAME=ghcr.io/<your-org>/momiji \
  IMAGE_PUSH=true
```

### Transferring a locally built image without a registry

If you built locally with `make image IMAGE_PLATFORM=linux/arm64` (using `podman` or `docker`):

```bash
# Save on workstation (use podman save or docker save)
podman save -o momiji-arm64.tar momiji:latest
scp momiji-arm64.tar pi@raspberrypi.local:/tmp/

# Load on Raspberry Pi 5
ssh pi@raspberrypi.local 'docker load -i /tmp/momiji-arm64.tar && rm -f /tmp/momiji-arm64.tar'
```

Then run `docker compose up -d` on the Pi with `MOMIJI_IMAGE=momiji:latest` in `.env`.

## 3. Syncing the Lexicon

Momiji starts with an empty kanji/radical lexicon until you run a lexicon sync. Built-in Kangxi radicals are always included; KANJIDIC2, KRADFILE, and KanjiVG stroke order are fetched from their configured HTTPS URLs (or read from a local source directory).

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

# Force re-import even if upstream source metadata is unchanged
docker compose run --rm momiji sync --force

# Overwrite curated fields instead of merging (default mode is "merge")
docker compose run --rm momiji sync --mode overwrite
```

### Option B: Sync automatically on startup

Set `MOMIJI_SYNC_ON_STARTUP=true` in `.env` and recreate the service (`docker compose up -d`). On startup, Momiji triggers an asynchronous background sync job and skips unchanged upstream sources on subsequent restarts.

### Option C: Sync from the Admin UI or HTTP API

Set `MOMIJI_ENABLE_JOBS_API=true` in `.env` and recreate the service (`docker compose up -d`). Admins can then start and monitor sync jobs from the Admin UI or via `POST /api/v1/lexicon/sync`.

### Optional German kanji meanings & offline local archives

- **German kanji meanings (opt-in)**: set `MOMIJI_SYNC_JMDICT_URL=https://www.edrdg.org/pub/Nihongo/JMdict.gz` and/or `MOMIJI_SYNC_KANJI_DE_URL=<https-url>` in `.env`.
- **Disable KanjiVG stroke-order download**: leave `MOMIJI_SYNC_KANJIVG_URL` commented out to keep the default KanjiVG release, or uncomment `MOMIJI_SYNC_KANJIVG_URL=` (explicit empty string) in `.env` / `compose.yaml` to skip KanjiVG.
- **Offline / pre-downloaded sources**: place `kanjidic2.xml(.gz)`, `kradfile(.gz)`, and optional `JMdict(.gz)`, `kanji_glosses_de.json(.gz)`, or `kanjivg-*.zip` in `./sources/`, uncomment `- ./sources:/sources:ro` in `compose.yaml`, and either set `MOMIJI_SYNC_SOURCE_DIR=/sources` in `.env` or run:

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
