// Command openapi exports Momiji's OpenAPI 3.1 specification from the Go Huma
// route and DTO definitions without opening a database or starting a server.
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/vulpeculaconst/momiji/internal/auth"
	"github.com/vulpeculaconst/momiji/internal/collections"
	"github.com/vulpeculaconst/momiji/internal/jobs"
	"github.com/vulpeculaconst/momiji/internal/kanji"
	"github.com/vulpeculaconst/momiji/internal/lexicon"
	"github.com/vulpeculaconst/momiji/internal/lexiconsync"
	"github.com/vulpeculaconst/momiji/internal/overlays"
	"github.com/vulpeculaconst/momiji/internal/radicals"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/srs"
	"github.com/vulpeculaconst/momiji/internal/study"
	"github.com/vulpeculaconst/momiji/internal/users"
	"github.com/vulpeculaconst/momiji/internal/vocab"
)

func main() {
	outPath := flag.String("out", "", "optional output file path (defaults to stdout)")
	flag.Parse()

	if err := export(*outPath); err != nil {
		fmt.Fprintf(os.Stderr, "openapi: %v\n", err)
		os.Exit(1)
	}
}

func export(outPath string) error {
	mux := http.NewServeMux()
	api := server.NewAPI(mux, server.APIOptions{})

	auth.NewHandler(nil, false, 0, nil).Register(api)
	users.NewHandler(nil, false, 0, nil).Register(api)
	radicals.NewHandler(nil, nil).Register(api)
	kanji.NewHandler(nil, nil).Register(api)
	vocab.NewHandler(nil, nil).Register(api)
	lexicon.NewHandler(nil, nil).Register(api)
	overlays.NewHandler(nil, nil, nil).Register(api)
	collections.NewHandler(nil, nil, nil).Register(api)
	study.NewHandler(nil, nil, nil).Register(api)
	srs.NewHandler(nil, nil, nil).Register(api)
	jobs.NewHandler(nil, nil, false).Register(api)
	lexiconsync.NewHandler(nil, nil, false).Register(api)

	raw, err := api.OpenAPI().YAML()
	if err != nil {
		return fmt.Errorf("marshal openapi yaml: %w", err)
	}

	if outPath == "" {
		_, err = io.Writer(os.Stdout).Write(raw)
		return err
	}

	//nolint:gosec // G301: exported OpenAPI output directory uses standard repo permissions.
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(outPath), err)
	}
	//nolint:gosec // G306: exported OpenAPI spec is non-sensitive and intentionally world-readable.
	if err := os.WriteFile(outPath, raw, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}
