package lexiconsync

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	maxKanjiVGZipEntries             = 25_000
	maxKanjiVGEntryBytes             = 256 << 10
	maxKanjiVGTotalDecompressedBytes = 128 << 20
	maxKanjiVGStrokesPerKanji        = 64
	maxKanjiVGTreeDepth              = 64
	maxKanjiVGNodesPerKanji          = 512
	maxSVGPathBytes                  = 4096
)

// ParsedKanjiVGNode represents one <g> node inside a KanjiVG StrokePaths tree.
type ParsedKanjiVGNode struct {
	Element   string
	Original  string
	Position  string
	Part      string
	IsVariant bool
	Children  []ParsedKanjiVGNode
}

// ParsedKanjiVGEntry holds ordered SVG stroke paths and the optional parsed
// structural component tree rooted at the kanji's StrokePaths <g> element.
type ParsedKanjiVGEntry struct {
	Strokes []string
	Root    *ParsedKanjiVGNode
}

type resolvedComponent struct {
	ComponentID int64
	Position    sql.NullString
}

type kvgNodeBuilder struct {
	node     ParsedKanjiVGNode
	children []*kvgNodeBuilder
}

func newKVGNodeBuilder(attrs []xml.Attr) *kvgNodeBuilder {
	var node ParsedKanjiVGNode
	if v, ok := kvgAttrValue(attrs, "element"); ok {
		node.Element = norm.NFC.String(strings.TrimSpace(v))
	}
	if v, ok := kvgAttrValue(attrs, "original"); ok {
		node.Original = norm.NFC.String(strings.TrimSpace(v))
	}
	if v, ok := kvgAttrValue(attrs, "position"); ok {
		node.Position = strings.TrimSpace(v)
	}
	if v, ok := kvgAttrValue(attrs, "part"); ok {
		node.Part = strings.TrimSpace(v)
	}
	if v, ok := kvgAttrValue(attrs, "variant"); ok {
		node.IsVariant = strings.EqualFold(strings.TrimSpace(v), "true")
	}
	return &kvgNodeBuilder{node: node}
}

func (b *kvgNodeBuilder) build() *ParsedKanjiVGNode {
	if b == nil {
		return nil
	}
	out := b.node
	if len(b.children) > 0 {
		out.Children = make([]ParsedKanjiVGNode, len(b.children))
		for i, child := range b.children {
			out.Children[i] = *child.build()
		}
	}
	return &out
}

// ParseKanjiVG parses KanjiVG stroke order data from either a release ZIP archive
// (e.g., kanjivg-*-main.zip), a gzipped consolidated XML (kanjivg.xml.gz), or raw XML.
// Canonical non-variant single-kanji entries are returned keyed by NFC-normalized character.
func ParseKanjiVG(data []byte) (map[string][]string, error) {
	entries, err := ParseKanjiVGWithStructure(data)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]string, len(entries))
	for char, entry := range entries {
		out[char] = entry.Strokes
	}
	return out, nil
}

// ParseKanjiVGWithStructure parses KanjiVG stroke paths and nested <g> structural
// component metadata from either a release ZIP archive, a gzipped consolidated XML,
// or raw XML. Canonical non-variant single-kanji entries are returned keyed by
// NFC-normalized character.
func ParseKanjiVGWithStructure(data []byte) (map[string]ParsedKanjiVGEntry, error) {
	if len(data) == 0 {
		return nil, errors.New("kanjivg payload is empty")
	}

	if bytes.HasPrefix(data, []byte("PK\x03\x04")) || bytes.HasPrefix(data, []byte("PK\x05\x06")) {
		return parseKanjiVGZipWithLimits(data, maxKanjiVGZipEntries, maxKanjiVGEntryBytes, maxKanjiVGTotalDecompressedBytes)
	}

	rc, err := openMaybeGzipReader(data, maxKanjiVGTotalDecompressedBytes)
	if err != nil {
		return nil, fmt.Errorf("open kanjivg xml: %w", err)
	}
	defer func() {
		_ = rc.Close()
	}()

	return parseKanjiVGConsolidatedXMLReader(rc)
}

func parseKanjiVGZipWithLimits(
	data []byte,
	maxEntries int,
	maxEntryBytes int64,
	maxTotalBytes int64,
) (map[string]ParsedKanjiVGEntry, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open kanjivg zip: %w", err)
	}
	if len(zr.File) > maxEntries {
		return nil, fmt.Errorf("kanjivg zip exceeds %d entries limit", maxEntries)
	}

	out := make(map[string]ParsedKanjiVGEntry, len(zr.File))
	canonicalByChar := make(map[string]bool, len(zr.File))
	var totalRead int64

	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !f.Mode().IsRegular() {
			continue
		}
		char, isCanonical, ok := parseCanonicalKanjiVGFilename(path.Base(f.Name))
		if !ok {
			continue
		}

		rc, openErr := f.Open()
		if openErr != nil {
			return nil, fmt.Errorf("open kanjivg zip entry %q: %w", f.Name, openErr)
		}
		entryBytes, readErr := readLimited(rc, maxEntryBytes)
		closeErr := rc.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read kanjivg zip entry %q: %w", f.Name, readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close kanjivg zip entry %q: %w", f.Name, closeErr)
		}

		totalRead += int64(len(entryBytes))
		if totalRead > maxTotalBytes {
			return nil, fmt.Errorf("kanjivg zip exceeds %d bytes total decompressed limit", maxTotalBytes)
		}

		entry, parseErr := parseKanjiVGSingleSVG(entryBytes)
		if parseErr != nil {
			return nil, fmt.Errorf("parse kanjivg entry %q: %w", f.Name, parseErr)
		}
		if len(entry.Strokes) > 0 && len(entry.Strokes) <= maxKanjiVGStrokesPerKanji {
			if _, exists := out[char]; !exists || (isCanonical && !canonicalByChar[char]) {
				out[char] = entry
				canonicalByChar[char] = isCanonical
			}
		}
	}

	if len(out) == 0 {
		return nil, errors.New("kanjivg zip contained no valid canonical kanji entries")
	}
	return out, nil
}

func parseKanjiVGSingleSVG(xmlBytes []byte) (ParsedKanjiVGEntry, error) {
	dec := newStrictXMLDecoder(bytes.NewReader(xmlBytes))
	var (
		strokePathsDepth int
		nodeCount        int
		rootBuilder      *kvgNodeBuilder
		groupStack       []*kvgNodeBuilder
		paths            []string
		invalid          bool
	)

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return ParsedKanjiVGEntry{}, err
		}

		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "g":
				if strokePathsDepth > 0 {
					strokePathsDepth++
					if !invalid {
						if len(groupStack) >= maxKanjiVGTreeDepth || nodeCount >= maxKanjiVGNodesPerKanji {
							invalid = true
						} else {
							nodeCount++
							child := newKVGNodeBuilder(el.Attr)
							parent := groupStack[len(groupStack)-1]
							parent.children = append(parent.children, child)
							groupStack = append(groupStack, child)
						}
					}
					continue
				}
				if id, ok := xmlAttrValue(el.Attr, "id"); ok && strings.HasPrefix(id, "kvg:StrokePaths_") {
					suffix := strings.TrimPrefix(id, "kvg:StrokePaths_")
					if _, _, isCanonical := parseKanjiVGHexCodepoint(suffix); isCanonical {
						strokePathsDepth = 1
						nodeCount = 1
						rootBuilder = newKVGNodeBuilder(el.Attr)
						groupStack = []*kvgNodeBuilder{rootBuilder}
					}
				}
			case "path":
				if strokePathsDepth <= 0 || invalid {
					continue
				}
				if len(paths) >= maxKanjiVGStrokesPerKanji {
					invalid = true
					continue
				}
				d, ok := xmlAttrValue(el.Attr, "d")
				if !ok {
					invalid = true
					continue
				}
				cleanPath, validPath := validateSVGPath(d)
				if !validPath {
					invalid = true
					continue
				}
				paths = append(paths, cleanPath)
			}
		case xml.EndElement:
			if el.Name.Local == "g" && strokePathsDepth > 0 {
				if strokePathsDepth == len(groupStack) {
					groupStack = groupStack[:len(groupStack)-1]
				}
				strokePathsDepth--
			}
		}
	}

	if invalid || len(paths) == 0 {
		return ParsedKanjiVGEntry{}, nil
	}
	return ParsedKanjiVGEntry{
		Strokes: paths,
		Root:    rootBuilder.build(),
	}, nil
}

func parseKanjiVGConsolidatedXMLReader(r io.Reader) (map[string]ParsedKanjiVGEntry, error) {
	dec := newStrictXMLDecoder(r)
	out := make(map[string]ParsedKanjiVGEntry)
	canonicalByChar := make(map[string]bool)

	var (
		inKanji          bool
		activeChar       string
		activeCanonical  bool
		strokePathsDepth int
		nodeCount        int
		currentRoot      *kvgNodeBuilder
		groupStack       []*kvgNodeBuilder
		currentPaths     []string
		invalidEntry     bool
	)

	resetEntry := func() {
		activeChar = ""
		activeCanonical = false
		strokePathsDepth = 0
		nodeCount = 0
		currentRoot = nil
		groupStack = nil
		currentPaths = nil
		invalidEntry = false
	}

	storeEntry := func() {
		if !invalidEntry && activeChar != "" && len(currentPaths) > 0 && len(currentPaths) <= maxKanjiVGStrokesPerKanji {
			if _, exists := out[activeChar]; !exists || (activeCanonical && !canonicalByChar[activeChar]) {
				out[activeChar] = ParsedKanjiVGEntry{
					Strokes: currentPaths,
					Root:    currentRoot.build(),
				}
				canonicalByChar[activeChar] = activeCanonical
			}
		}
	}

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode kanjivg xml: %w", err)
		}

		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "kanji":
				inKanji = true
				resetEntry()
				if id, ok := xmlAttrValue(el.Attr, "id"); ok {
					if hexCode, hasPrefix := strings.CutPrefix(id, "kvg:kanji_"); hasPrefix {
						if char, canonical, valid := parseKanjiVGHexCodepoint(hexCode); valid {
							activeChar = char
							activeCanonical = canonical
						}
					}
				}
			case "g":
				if strokePathsDepth > 0 {
					strokePathsDepth++
					if !invalidEntry {
						if len(groupStack) >= maxKanjiVGTreeDepth || nodeCount >= maxKanjiVGNodesPerKanji {
							invalidEntry = true
						} else {
							nodeCount++
							child := newKVGNodeBuilder(el.Attr)
							parent := groupStack[len(groupStack)-1]
							parent.children = append(parent.children, child)
							groupStack = append(groupStack, child)
						}
					}
					continue
				}
				if id, ok := xmlAttrValue(el.Attr, "id"); ok && strings.HasPrefix(id, "kvg:StrokePaths_") {
					hexCode := strings.TrimPrefix(id, "kvg:StrokePaths_")
					if char, canonical, valid := parseKanjiVGHexCodepoint(hexCode); valid {
						if !inKanji && activeChar == "" {
							activeChar = char
							activeCanonical = canonical
						}
						if activeChar != "" {
							strokePathsDepth = 1
							nodeCount = 1
							currentRoot = newKVGNodeBuilder(el.Attr)
							groupStack = []*kvgNodeBuilder{currentRoot}
						}
					}
				}
			case "path":
				if strokePathsDepth <= 0 || invalidEntry {
					continue
				}
				if len(currentPaths) >= maxKanjiVGStrokesPerKanji {
					invalidEntry = true
					continue
				}
				d, ok := xmlAttrValue(el.Attr, "d")
				if !ok {
					invalidEntry = true
					continue
				}
				cleanPath, validPath := validateSVGPath(d)
				if !validPath {
					invalidEntry = true
					continue
				}
				currentPaths = append(currentPaths, cleanPath)
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "g":
				if strokePathsDepth > 0 {
					if strokePathsDepth == len(groupStack) {
						groupStack = groupStack[:len(groupStack)-1]
					}
					strokePathsDepth--
				}
			case "kanji":
				storeEntry()
				inKanji = false
				resetEntry()
			case "svg":
				if !inKanji {
					storeEntry()
					resetEntry()
				}
			}
		}
	}

	if len(out) == 0 {
		return nil, errors.New("kanjivg xml contained no valid canonical kanji entries")
	}
	return out, nil
}

func newStrictXMLDecoder(r io.Reader) *xml.Decoder {
	dec := xml.NewDecoder(r)
	dec.Strict = true
	return dec
}

func xmlAttrValue(attrs []xml.Attr, localName string) (string, bool) {
	for _, attr := range attrs {
		if attr.Name.Local == localName {
			return attr.Value, true
		}
	}
	return "", false
}

func kvgAttrValue(attrs []xml.Attr, localName string) (string, bool) {
	for _, attr := range attrs {
		if attr.Name.Local == localName && (attr.Name.Space == "" || attr.Name.Space == "kvg" || attr.Name.Space == "http://kanjivg.tagaini.net") {
			return attr.Value, true
		}
	}
	return "", false
}

func mapKanjiVGPosition(raw string) sql.NullString {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "left":
		return sql.NullString{String: "hen", Valid: true}
	case "right":
		return sql.NullString{String: "tsukuri", Valid: true}
	case "top":
		return sql.NullString{String: "kanmuri", Valid: true}
	case "bottom":
		return sql.NullString{String: "ashi", Valid: true}
	case "tare":
		return sql.NullString{String: "tare", Valid: true}
	case "nyo":
		return sql.NullString{String: "nyou", Valid: true}
	case "kamae", "kamae1", "kamae2":
		return sql.NullString{String: "kamae", Valid: true}
	case "nyoc", "tarec", "kamaec", "inside":
		return sql.NullString{String: "inside", Valid: true}
	default:
		return sql.NullString{}
	}
}

func resolveKanjiVGComponents(
	rootChar string,
	kanjiID int64,
	root *ParsedKanjiVGNode,
	aliases *KRADFILEAliases,
	radicalIDBySlug map[string]int64,
	kanjiIDByChar map[string]int64,
) []resolvedComponent {
	if root == nil {
		return nil
	}
	normRoot := norm.NFC.String(strings.TrimSpace(rootChar))
	seen := make(map[int64]struct{})
	var out []resolvedComponent

	resolveToken := func(token string) (int64, bool) {
		if token == "" || token == normRoot {
			return 0, false
		}
		if aliases != nil {
			if rad, ok := aliases.ResolveToken(token); ok {
				if rad.Character == "" || rad.Character != normRoot {
					if radID, exists := radicalIDBySlug[rad.Slug]; exists && radID != kanjiID {
						return radID, true
					}
				}
			}
		}
		if kID, ok := kanjiIDByChar[token]; ok && kID != kanjiID {
			return kID, true
		}
		return 0, false
	}

	addComponent := func(compID int64, pos sql.NullString) {
		if compID == 0 || compID == kanjiID {
			return
		}
		if _, dup := seen[compID]; dup {
			return
		}
		seen[compID] = struct{}{}
		out = append(out, resolvedComponent{
			ComponentID: compID,
			Position:    pos,
		})
	}

	var walk func(node ParsedKanjiVGNode, inheritedPos sql.NullString)
	walk = func(node ParsedKanjiVGNode, inheritedPos sql.NullString) {
		if node.Part != "" && node.Part != "1" {
			return
		}

		pos := mapKanjiVGPosition(node.Position)
		if !pos.Valid {
			pos = inheritedPos
		}

		el := norm.NFC.String(strings.TrimSpace(node.Element))
		orig := norm.NFC.String(strings.TrimSpace(node.Original))

		if el == "" || el == normRoot {
			for _, child := range node.Children {
				walk(child, pos)
			}
			return
		}

		if compID, ok := resolveToken(el); ok {
			addComponent(compID, pos)
			return
		}

		if orig != "" && orig != normRoot {
			if compID, ok := resolveToken(orig); ok {
				addComponent(compID, pos)
				return
			}
		}

		for _, child := range node.Children {
			walk(child, pos)
		}
	}

	walk(*root, sql.NullString{})
	return out
}

func parseCanonicalKanjiVGFilename(base string) (char string, isCanonical bool, ok bool) {
	stem, hasSuffix := strings.CutSuffix(base, ".svg")
	if !hasSuffix {
		return "", false, false
	}
	return parseKanjiVGHexCodepoint(stem)
}

func parseKanjiVGHexCodepoint(hexCode string) (char string, isCanonical bool, ok bool) {
	if len(hexCode) < 4 || len(hexCode) > 6 {
		return "", false, false
	}
	for i := range len(hexCode) {
		c := hexCode[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return "", false, false
		}
	}
	cp, err := strconv.ParseUint(hexCode, 16, 32)
	if err != nil || cp == 0 || cp > utf8.MaxRune {
		return "", false, false
	}
	r := rune(cp)
	if !utf8.ValidRune(r) {
		return "", false, false
	}
	raw := string(r)
	char = norm.NFC.String(raw)
	if char == "" || utf8.RuneCountInString(char) != 1 {
		return "", false, false
	}
	return char, raw == char, true
}

func validateSVGPath(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > maxSVGPathBytes {
		return "", false
	}
	for i := range len(trimmed) {
		if !isAllowedSVGPathByte(trimmed[i]) {
			return "", false
		}
	}
	if !hasValidLeadingMoveCommand(trimmed) {
		return "", false
	}
	return trimmed, true
}

func isAllowedSVGPathByte(c byte) bool {
	if (c >= '0' && c <= '9') || c == '.' || c == ',' || c == '+' || c == '-' || c == 'e' || c == 'E' {
		return true
	}
	if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
		return true
	}
	switch c {
	case 'M', 'm', 'L', 'l', 'H', 'h', 'V', 'v', 'C', 'c', 'S', 's', 'Q', 'q', 'T', 't', 'A', 'a', 'Z', 'z':
		return true
	default:
		return false
	}
}

func hasValidLeadingMoveCommand(d string) bool {
	if len(d) < 4 || (d[0] != 'M' && d[0] != 'm') {
		return false
	}
	pos := skipSVGPathSeparators(d, 1, false)
	x, nextPos, ok := scanSVGNumber(d, pos)
	if !ok || math.IsNaN(x) || math.IsInf(x, 0) {
		return false
	}
	pos = skipSVGPathSeparators(d, nextPos, true)
	y, _, ok := scanSVGNumber(d, pos)
	if !ok || math.IsNaN(y) || math.IsInf(y, 0) {
		return false
	}
	return true
}

func skipSVGPathSeparators(s string, pos int, allowComma bool) int {
	seenComma := false
	for pos < len(s) {
		switch s[pos] {
		case ' ', '\t', '\n', '\r':
			pos++
		case ',':
			if !allowComma || seenComma {
				return pos
			}
			seenComma = true
			pos++
		default:
			return pos
		}
	}
	return pos
}

func scanSVGNumber(s string, pos int) (float64, int, bool) {
	if pos >= len(s) {
		return 0, pos, false
	}
	start := pos
	if s[pos] == '+' || s[pos] == '-' {
		pos++
	}
	hasDigits := false
	for pos < len(s) && s[pos] >= '0' && s[pos] <= '9' {
		hasDigits = true
		pos++
	}
	if pos < len(s) && s[pos] == '.' {
		pos++
		for pos < len(s) && s[pos] >= '0' && s[pos] <= '9' {
			hasDigits = true
			pos++
		}
	}
	if !hasDigits {
		return 0, start, false
	}
	if pos < len(s) && (s[pos] == 'e' || s[pos] == 'E') {
		expPos := pos + 1
		if expPos < len(s) && (s[expPos] == '+' || s[expPos] == '-') {
			expPos++
		}
		expDigits := false
		for expPos < len(s) && s[expPos] >= '0' && s[expPos] <= '9' {
			expDigits = true
			expPos++
		}
		if expDigits {
			pos = expPos
		}
	}
	val, err := strconv.ParseFloat(s[start:pos], 64)
	if err != nil {
		return 0, start, false
	}
	return val, pos, true
}
