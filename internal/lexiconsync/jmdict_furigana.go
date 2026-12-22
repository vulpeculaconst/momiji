package lexiconsync

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/furigana"
)

const (
	maxJMdictFuriganaZipEntries       = 16
	maxJMdictFuriganaTarEntries       = 16
	maxJMdictFuriganaJSONEntries      = 1_500_000
	maxJMdictFuriganaSegmentsPerEntry = 64
	tarHeaderSize                     = 512
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// FuriganaPairKey identifies a normalized (form, reading) pair in JmdictFurigana.
type FuriganaPairKey struct {
	Form    string
	Reading string
}

type jmdictFuriganaSegmentWire struct {
	Ruby string `json:"ruby"`
	Rt   string `json:"rt,omitempty"`
}

type jmdictFuriganaEntryWire struct {
	Text     string                      `json:"text"`
	Reading  string                      `json:"reading"`
	Furigana []jmdictFuriganaSegmentWire `json:"furigana"`
}

func makeFuriganaPairKey(form, reading string) FuriganaPairKey {
	return FuriganaPairKey{
		Form:    norm.NFC.String(strings.TrimSpace(form)),
		Reading: furigana.NormalizeReadingKana(reading),
	}
}

func marshalFuriganaSegmentsJSON(segs []furigana.Segment) (string, error) {
	wire := make([]jmdictFuriganaSegmentWire, 0, len(segs))
	for _, s := range segs {
		wire = append(wire, jmdictFuriganaSegmentWire{
			Ruby: s.Ruby,
			Rt:   s.Rt,
		})
	}
	raw, err := json.Marshal(wire)
	if err != nil {
		return "", fmt.Errorf("marshal furigana segments: %w", err)
	}
	return string(raw), nil
}

// ParseJMdictFurigana streams JmdictFurigana entries from a .json, .json.gz,
// .json.tar.gz, or .json.zip payload (stripping an optional UTF-8 BOM).
// When neededPairs is non-nil, only matching (form, reading) pairs are retained.
func ParseJMdictFurigana(
	data []byte,
	neededPairs map[FuriganaPairKey]struct{},
) (map[FuriganaPairKey][]furigana.Segment, error) {
	return parseJMdictFuriganaWithLimits(
		data,
		neededPairs,
		maxJMdictFuriganaZipEntries,
		maxJMdictFuriganaTarEntries,
		maxJMdictFuriganaJSONEntries,
		maxJMdictFuriganaDecompressedBytes,
	)
}

func parseJMdictFuriganaWithLimits(
	data []byte,
	neededPairs map[FuriganaPairKey]struct{},
	maxZipEntries int,
	maxTarEntries int,
	maxJSONEntries int,
	maxDecompressed int64,
) (map[FuriganaPairKey][]furigana.Segment, error) {
	if len(data) == 0 {
		return nil, errors.New("jmdict_furigana payload is empty")
	}

	if bytes.HasPrefix(data, []byte("PK\x03\x04")) || bytes.HasPrefix(data, []byte("PK\x05\x06")) {
		return parseJMdictFuriganaZip(data, neededPairs, maxZipEntries, maxJSONEntries, maxDecompressed)
	}

	rc, err := openMaybeGzipReader(data, maxDecompressed)
	if err != nil {
		return nil, fmt.Errorf("open jmdict_furigana payload: %w", err)
	}
	defer func() {
		_ = rc.Close()
	}()

	br := bufio.NewReaderSize(rc, 32*1024)
	header, peekErr := br.Peek(tarHeaderSize)
	if peekErr != nil && !errors.Is(peekErr, io.EOF) {
		return nil, fmt.Errorf("peek jmdict_furigana header: %w", peekErr)
	}
	if hasTarHeader(header) {
		return parseJMdictFuriganaTar(br, neededPairs, maxTarEntries, maxJSONEntries)
	}
	return parseJMdictFuriganaJSONStream(br, neededPairs, maxJSONEntries)
}

func parseJMdictFuriganaZip(
	data []byte,
	neededPairs map[FuriganaPairKey]struct{},
	maxEntries int,
	maxJSONEntries int,
	maxDecompressed int64,
) (map[FuriganaPairKey][]furigana.Segment, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open jmdict_furigana zip: %w", err)
	}
	if len(zr.File) > maxEntries {
		return nil, fmt.Errorf("jmdict_furigana zip exceeds %d entries limit", maxEntries)
	}

	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !f.Mode().IsRegular() {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(path.Base(f.Name)), ".json") {
			continue
		}
		rc, openErr := f.Open()
		if openErr != nil {
			return nil, fmt.Errorf("open jmdict_furigana zip entry %q: %w", f.Name, openErr)
		}
		limited := &limitedErrorReader{
			r:         rc,
			remaining: maxDecompressed,
			limit:     maxDecompressed,
		}
		res, parseErr := parseJMdictFuriganaJSONStream(limited, neededPairs, maxJSONEntries)
		closeErr := rc.Close()
		if parseErr != nil {
			return nil, fmt.Errorf("parse jmdict_furigana zip entry %q: %w", f.Name, parseErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close jmdict_furigana zip entry %q: %w", f.Name, closeErr)
		}
		return res, nil
	}

	return nil, errors.New("jmdict_furigana zip contains no .json file")
}

func parseJMdictFuriganaTar(
	r io.Reader,
	neededPairs map[FuriganaPairKey]struct{},
	maxEntries int,
	maxJSONEntries int,
) (map[FuriganaPairKey][]furigana.Segment, error) {
	tr := tar.NewReader(r)
	entries := 0
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read jmdict_furigana tar entry: %w", err)
		}
		entries++
		if entries > maxEntries {
			return nil, fmt.Errorf("jmdict_furigana tar exceeds %d entries limit", maxEntries)
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != 0 {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(path.Base(hdr.Name)), ".json") {
			continue
		}
		res, parseErr := parseJMdictFuriganaJSONStream(tr, neededPairs, maxJSONEntries)
		if parseErr != nil {
			return nil, fmt.Errorf("parse jmdict_furigana tar entry %q: %w", hdr.Name, parseErr)
		}
		return res, nil
	}
	return nil, errors.New("jmdict_furigana tar contains no .json file")
}

func hasTarHeader(hdr []byte) bool {
	if len(hdr) < tarHeaderSize {
		return false
	}
	magic := hdr[257:263]
	isUstarOrGNU := bytes.Equal(magic, []byte("ustar\x00")) || bytes.Equal(magic, []byte("ustar "))
	isV7 := bytes.Equal(magic, []byte("\x00\x00\x00\x00\x00\x00"))
	if !isUstarOrGNU && !isV7 {
		return false
	}
	if isV7 {
		if hdr[0] == 0 {
			return false
		}
		trimmed := bytes.TrimPrefix(hdr, utf8BOM)
		trimmed = bytes.TrimLeft(trimmed, " \t\r\n")
		if len(trimmed) > 0 && trimmed[0] == '[' {
			return false
		}
	}
	rawChecksum := strings.Trim(string(hdr[148:156]), " \x00")
	expected, err := strconv.ParseInt(rawChecksum, 8, 64)
	if err != nil || expected < 0 {
		return false
	}
	var unsignedSum, signedSum int64
	for i, b := range hdr {
		if i >= 148 && i < 156 {
			b = ' '
		}
		unsignedSum += int64(b)
		signedSum += int64(int8(b))
	}
	return expected == unsignedSum || expected == signedSum
}

func parseJMdictFuriganaJSONStream(
	r io.Reader,
	neededPairs map[FuriganaPairKey]struct{},
	maxJSONEntries int,
) (map[FuriganaPairKey][]furigana.Segment, error) {
	br, ok := r.(*bufio.Reader)
	if !ok {
		br = bufio.NewReaderSize(r, 32*1024)
	}
	if prefix, err := br.Peek(len(utf8BOM)); err == nil && bytes.Equal(prefix, utf8BOM) {
		if _, err := br.Discard(len(utf8BOM)); err != nil {
			return nil, fmt.Errorf("strip utf-8 bom: %w", err)
		}
	}

	dec := json.NewDecoder(br)
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("read jmdict_furigana opening token: %w", err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		return nil, fmt.Errorf("expected jmdict_furigana JSON array, got %v", tok)
	}

	initialCap := 0
	if neededPairs != nil {
		initialCap = len(neededPairs)
	}
	out := make(map[FuriganaPairKey][]furigana.Segment, initialCap)
	count := 0
	for dec.More() {
		count++
		if count > maxJSONEntries {
			return nil, fmt.Errorf("jmdict_furigana exceeds %d JSON entries limit", maxJSONEntries)
		}
		var entry jmdictFuriganaEntryWire
		if err := dec.Decode(&entry); err != nil {
			return nil, fmt.Errorf("decode jmdict_furigana entry %d: %w", count, err)
		}
		key := makeFuriganaPairKey(entry.Text, entry.Reading)
		if key.Form == "" || key.Reading == "" {
			continue
		}
		if neededPairs != nil {
			if _, wanted := neededPairs[key]; !wanted {
				continue
			}
		}
		if _, exists := out[key]; exists {
			continue
		}
		segs, valid := validateJMdictFuriganaSegments(key, entry.Furigana)
		if !valid {
			continue
		}
		out[key] = segs
	}

	tok, err = dec.Token()
	if err != nil {
		return nil, fmt.Errorf("read jmdict_furigana closing token: %w", err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != ']' {
		return nil, fmt.Errorf("expected closing ']' in jmdict_furigana JSON array, got %v", tok)
	}
	return out, nil
}

func validateJMdictFuriganaSegments(
	key FuriganaPairKey,
	raw []jmdictFuriganaSegmentWire,
) ([]furigana.Segment, bool) {
	if len(raw) == 0 || len(raw) > maxJMdictFuriganaSegmentsPerEntry {
		return nil, false
	}
	segs := make([]furigana.Segment, 0, len(raw))
	var rubyBuf, readingBuf strings.Builder
	for _, s := range raw {
		ruby := norm.NFC.String(s.Ruby)
		if ruby == "" {
			return nil, false
		}
		rt := strings.TrimSpace(norm.NFC.String(s.Rt))
		segs = append(segs, furigana.Segment{Ruby: ruby, Rt: rt})
		rubyBuf.WriteString(ruby)
		if rt != "" {
			readingBuf.WriteString(rt)
		} else {
			readingBuf.WriteString(ruby)
		}
	}
	if rubyBuf.String() != key.Form {
		return nil, false
	}
	if furigana.NormalizeReadingKana(readingBuf.String()) != key.Reading {
		return nil, false
	}
	return segs, true
}
