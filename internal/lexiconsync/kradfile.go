package lexiconsync

import (
	"bufio"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"maps"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/unicode/norm"
)

//go:embed data/kradfile_aliases.json
var embeddedKRADFILEAliases []byte

const (
	kradfileAliasesSchemaVersion = 1
	aliasKindKRADFILE            = "kradfile"
	aliasKindUnicode             = "unicode"
	aliasKindShinjitai           = "shinjitai"
)

type kradfileAliasesFileJSON struct {
	SchemaVersion int                     `json:"schemaVersion"`
	Aliases       []kradfileAliasItemJSON `json:"aliases"`
}

type kradfileAliasItemJSON struct {
	Alias      string `json:"alias"`
	TargetSlug string `json:"targetSlug"`
	Kind       string `json:"kind"`
}

// KRADFILEAliases maps legacy EUC-JP KRADFILE stand-in tokens, Unicode radical
// supplement codepoints, and Shinjitai glyphs to RadicalCatalog entries.
type KRADFILEAliases struct {
	catalog     *RadicalCatalog
	byAlias     map[string]ParsedRadical
	targetSlugs map[string]string
}

// LoadKRADFILEAliases parses and validates the embedded KRADFILE alias table
// against the given radical catalog.
func LoadKRADFILEAliases(catalog *RadicalCatalog) (*KRADFILEAliases, error) {
	return parseKRADFILEAliases(embeddedKRADFILEAliases, catalog)
}

func parseKRADFILEAliases(raw []byte, catalog *RadicalCatalog) (*KRADFILEAliases, error) {
	if catalog == nil {
		return nil, errors.New("kradfile aliases: radical catalog is required")
	}

	var doc kradfileAliasesFileJSON
	if err := decodeStrictJSON(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse kradfile aliases json: %w", err)
	}
	if doc.SchemaVersion != kradfileAliasesSchemaVersion {
		return nil, fmt.Errorf("kradfile aliases: unsupported schemaVersion %d", doc.SchemaVersion)
	}

	res := &KRADFILEAliases{
		catalog:     catalog,
		byAlias:     make(map[string]ParsedRadical, len(doc.Aliases)),
		targetSlugs: make(map[string]string, len(doc.Aliases)),
	}

	for i, entry := range doc.Aliases {
		if !isSingleNFCRune(entry.Alias) {
			return nil, fmt.Errorf("kradfile aliases[%d]: alias %q must be a single NFC rune", i, entry.Alias)
		}
		if _, dup := res.byAlias[entry.Alias]; dup {
			return nil, fmt.Errorf("kradfile aliases[%d]: duplicate alias %q", i, entry.Alias)
		}
		switch entry.Kind {
		case aliasKindKRADFILE, aliasKindUnicode, aliasKindShinjitai:
		default:
			return nil, fmt.Errorf("kradfile aliases[%d]: invalid kind %q for alias %q", i, entry.Kind, entry.Alias)
		}

		target, ok := catalog.BySlug(entry.TargetSlug)
		if !ok {
			return nil, fmt.Errorf("kradfile aliases[%d]: unknown targetSlug %q for alias %q", i, entry.TargetSlug, entry.Alias)
		}
		// Only legacy EUC-JP stand-in overrides (e.g. 老 -> old-top) may shadow a catalog character.
		if existing, collides := catalog.ByCharacter(entry.Alias); collides && entry.Kind != aliasKindKRADFILE {
			return nil, fmt.Errorf("kradfile aliases[%d]: %s alias %q collides with catalog radical %q", i, entry.Kind, entry.Alias, existing.Slug)
		}

		res.byAlias[entry.Alias] = target
		res.targetSlugs[entry.Alias] = target.Slug
	}

	return res, nil
}

// ResolveToken resolves a KRADFILE token, checking aliases before catalog character and slug lookups.
func (a *KRADFILEAliases) ResolveToken(token string) (ParsedRadical, bool) {
	normalized := norm.NFC.String(strings.TrimSpace(token))
	if normalized == "" {
		return ParsedRadical{}, false
	}
	if rad, ok := a.byAlias[normalized]; ok {
		return cloneParsedRadical(rad), true
	}
	if rad, ok := a.catalog.ByCharacter(normalized); ok {
		return rad, true
	}
	return a.catalog.BySlug(normalized)
}

// Aliases returns a copy of the alias-to-targetSlug mapping.
func (a *KRADFILEAliases) Aliases() map[string]string {
	return maps.Clone(a.targetSlugs)
}

// ParseKRADFILE parses a plain or gzipped KRADFILE (UTF-8 or EUC-JP) and maps
// each kanji character to its ordered, deduplicated radical slugs.
func ParseKRADFILE(data []byte, catalog *RadicalCatalog, aliases *KRADFILEAliases) (map[string][]string, error) {
	if catalog == nil {
		return nil, errors.New("kradfile: radical catalog is required")
	}
	if aliases == nil {
		return nil, errors.New("kradfile: alias table is required")
	}

	rc, err := openMaybeGzipReader(data, maxDecompressedBytes)
	if err != nil {
		return nil, fmt.Errorf("kradfile: %w", err)
	}
	defer func() {
		_ = rc.Close()
	}()

	raw, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("kradfile: read payload: %w", err)
	}

	textBytes := raw
	if !utf8.Valid(raw) {
		decoded, decErr := japanese.EUCJP.NewDecoder().Bytes(raw)
		if decErr != nil {
			return nil, fmt.Errorf("kradfile: decode euc-jp: %w", decErr)
		}
		if !utf8.Valid(decoded) {
			return nil, errors.New("kradfile: decoded payload is not valid utf-8")
		}
		textBytes = decoded
	}

	result := make(map[string][]string)
	scanner := bufio.NewScanner(bytes.NewReader(textBytes))
	scanner.Buffer(make([]byte, 0, 16*1024), 1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		lhs, rhs, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("kradfile: line %d missing ':' separator", lineNum)
		}

		kanjiChar := norm.NFC.String(strings.TrimSpace(lhs))
		if kanjiChar == "" || utf8.RuneCountInString(kanjiChar) != 1 {
			return nil, fmt.Errorf("kradfile: line %d invalid kanji character %q", lineNum, lhs)
		}

		tokens := strings.Fields(rhs)
		if len(tokens) == 0 {
			continue
		}

		seen := make(map[string]struct{}, len(tokens))
		slugs := make([]string, 0, len(tokens))
		for _, tok := range tokens {
			rad, found := aliases.ResolveToken(tok)
			if !found {
				continue
			}
			if _, dup := seen[rad.Slug]; dup {
				continue
			}
			seen[rad.Slug] = struct{}{}
			slugs = append(slugs, rad.Slug)
		}

		if len(slugs) > 0 {
			result[kanjiChar] = slugs
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("kradfile: scan lines: %w", err)
	}

	return result, nil
}
