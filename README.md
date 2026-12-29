# Momiji (紅葉)

[![CI](https://github.com/vulpeculaconst/momiji/actions/workflows/ci.yml/badge.svg)](https://github.com/vulpeculaconst/momiji/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/vulpeculaconst/momiji?include_prereleases)](https://github.com/vulpeculaconst/momiji/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Momiji is a self-hosted, multi-user Kanji & Radical study workspace and Spaced Repetition System (SRS) packaged as a single static Go/SQLite binary with an embedded React 19 offline-ready PWA.

> [!WARNING]
> **Early Alpha (`0.1.0-alpha.x`)**: Momiji is under active development. APIs, database schemas, and configuration defaults may change before `1.0.0`.

## Features

- **Multi-user accounts & roles**: Invite/open registration, sessions, password resets, and admin management.
- **Kanji, radical & vocabulary lexicon**: Built-in bilingual (`ja` / `en` / `de`) 214 Kangxi radical catalog paired with runtime sync for KANJIDIC2, JMdict vocabulary & German glosses (`MOMIJI_SYNC_VOCAB_SCOPE=common`), JmdictFurigana per-kanji reading alignment, KanjiVG stroke order & structural components (with KRADFILE fallback), and optional curated German gloss overlays.
- **Nested decks & courses**: Kanji → Vocab and Built-from component deck hierarchies with anchor readings, per-locale overlays, sharing, and cloning.
- **FSRS-6 spaced repetition (SRS)**: Deck enrollment, dependency-ordered lessons with guided stroke tracing and learn-check graduation, cross-deck canonical progress, sibling burying, timezone-aware daily rollover, and customizable FSRS retention and parameters.
- **6-facet ad-hoc study sessions**: Typed, Flip, and Writing study modes with a stroke-guided Focus Canvas across kanji, radicals, and vocabulary.
- **Personal study overlays & spotlight search**: Private mnemonics, notes, synonyms, tags, and bookmarks with fast keyboard-driven lookup.
- **Bilingual interactive `/guides` & offline-ready PWA**: English and German UI, interactive study/product guides, zero external CDNs, and a strict static Content Security Policy.

## Quick Start (Docker Compose)

Pre-built multi-architecture images (`linux/amd64` and `linux/arm64`) are published to GitHub Container Registry (`ghcr.io/vulpeculaconst/momiji`).

```bash
cd examples/docker-compose
cp .env.example .env
docker compose up -d

# Populate the kanji & radical lexicon (uses a shared volume under UID/GID 65532)
docker compose run --rm momiji sync
```

Momiji listens on port `8080` (`GET /healthz` for health probes). See [examples/docker-compose/README.md](examples/docker-compose/README.md) for reverse-proxy HTTPS setup, admin CLI commands, offline lexicon archives, and optional curated German gloss overlay configuration.

Static Linux `amd64` / `arm64` binary archives and `SHA256SUMS.txt` are also attached to each [GitHub Release](https://github.com/vulpeculaconst/momiji/releases).

## Development

Requires **Go 1.27+**, **Node.js 24+**, and **GNU Make**:

```bash
npm install     # Install @momiji/core and web workspace dependencies
make hooks      # Optional: enable repo pre-commit and pre-push hooks
make dev        # Start hot-reload Go API (:8080) + Vite React SPA (:5173)
make check      # Run Go vet/lint/race tests, Biome lint, tsc, and Vitest
make build      # Build static single-binary production output -> ./bin/momiji
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for codegen (`make generate`), release automation, and architecture doc links.

## License & Attributions

Momiji source code is licensed under the [MIT License](LICENSE).

External dictionary and stroke-order files (KANJIDIC2, KRADFILE, JMdict, WaDoku, JmdictFurigana, KanjiVG) are **not** bundled in this repository or container images; when synced by an operator, they remain subject to their upstream licenses (CC BY-SA 4.0 / EDRDG, Wadoku.de-Daten Lizenz 1.0, and CC BY-SA 3.0). The built-in Kangxi radical catalog is dedicated under CC0 1.0. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for full details.
