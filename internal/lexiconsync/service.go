package lexiconsync

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/search"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const (
	kanjiSyncBatchSize       = 250
	builtinCatalogSourceURL  = "embedded://radicals_catalog.json"
	builtinScopeTagPrefix    = "scope:"
	edrdgLicenseName         = "CC BY-SA 4.0"
	edrdgLicenseURL          = "https://creativecommons.org/licenses/by-sa/4.0/"
	edrdgSourceURL           = "https://www.edrdg.org/edrdg/licence.html"
	edrdgHolderName          = "Electronic Dictionary Research and Development Group (EDRDG)"
	jmdictFuriganaSourceURL  = "https://github.com/Doublevil/JmdictFurigana"
	jmdictFuriganaHolderName = "Doublevil & JmdictFurigana contributors (based on EDRDG JMdict)"
	wadokuLicenseName        = "Wadoku.de-Daten Lizenz 1.0"
	wadokuLicenseURL         = "https://www.wadoku.de/wiki/display/WAD/Wadoku.de-Daten+Lizenz"
	wadokuSourceURL          = "https://www.wadoku.de/"
	wadokuHolderName         = "Ulrich Apel & WaDoku e.V. / WaDoku contributors"
	kanjivgLicenseName       = "CC BY-SA 3.0"
	kanjivgLicenseURL        = "https://creativecommons.org/licenses/by-sa/3.0/"
	kanjivgSourceURL         = "https://kanjivg.tagaini.net/"
	kanjivgHolderName        = "Ulrich Apel"
	lexiconKindRadical       = "radical"
	lexiconKindKanji         = "kanji"
	componentRoleDefault     = "component"
	tagKeyCategory           = "category"
	tagValJinmeiyo           = "jinmeiyo"
	stageFetching            = "fetching"
	stageParsing             = "parsing"
	stageRadicals            = "radicals"
	stageKanji               = "kanji"
	stageStrokes             = "strokes"
	stageLinks               = "links"
)

// Service orchestrates lexicon source loading, parsing, attribution reporting,
// and atomic SQLite synchronization under single-flight job control.
type Service struct {
	db     *db.DB
	runner pkgjobs.JobRunner
	cfg    SourceConfig
	loader SourceLoader
	logger *slog.Logger
}

// NewService constructs a lexicon sync Service. If loader is nil, a default
// HTTPSourceLoader is used; if logger is nil, slog.Default() is used.
func NewService(
	database *db.DB,
	runner pkgjobs.JobRunner,
	cfg SourceConfig,
	loader SourceLoader,
	logger *slog.Logger,
) *Service {
	if loader == nil {
		loader = NewHTTPSourceLoader(nil)
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		db:     database,
		runner: runner,
		cfg:    cfg,
		loader: loader,
		logger: logger,
	}
}

type syncParamsWire struct {
	SourceMode string `json:"sourceMode"`
	Scope      string `json:"scope"`
	VocabScope string `json:"vocabScope,omitempty"`
	MergeMode  string `json:"mergeMode"`
	Force      bool   `json:"force"`
}

type syncResultWire struct {
	RadicalsCreated        int  `json:"radicalsCreated"`
	RadicalsUpdated        int  `json:"radicalsUpdated"`
	KanjiCreated           int  `json:"kanjiCreated"`
	KanjiUpdated           int  `json:"kanjiUpdated"`
	ComponentsLinked       int  `json:"componentsLinked"`
	GermanMeaningsLinked   int  `json:"germanMeaningsLinked"`
	KanjiStrokesLinked     int  `json:"kanjiStrokesLinked"`
	VocabCreated           int  `json:"vocabCreated"`
	VocabUpdated           int  `json:"vocabUpdated"`
	VocabKanjiLinked       int  `json:"vocabKanjiLinked"`
	VocabFuriganaAligned   int  `json:"vocabFuriganaAligned"`
	VocabFuriganaHeuristic int  `json:"vocabFuriganaHeuristic"`
	SkippedUnchanged       bool `json:"skippedUnchanged"`
}

// RunSync validates opts and runs a lexicon synchronization synchronously under runner.
func (s *Service) RunSync(ctx context.Context, actor authz.Principal, trigger pkgjobs.Trigger, opts SyncOptions) (SyncRun, error) {
	if err := authz.CanTriggerLexiconSync(actor, true); err != nil {
		return SyncRun{}, err
	}
	params, paramsJSON, err := s.prepareSync(trigger, opts)
	if err != nil {
		return SyncRun{}, err
	}

	run, err := s.runner.RunSync(ctx, JobTypeLexiconSync, trigger, paramsJSON, func(jobCtx context.Context, _ pkgjobs.Run, progress pkgjobs.ProgressFunc) (string, error) {
		return s.executeSync(jobCtx, params, progress)
	})
	if err != nil {
		return run, mapRunnerError(err)
	}
	return run, nil
}

// StartAsync validates opts and starts a lexicon synchronization asynchronously under runner.
func (s *Service) StartAsync(ctx context.Context, actor authz.Principal, trigger pkgjobs.Trigger, opts SyncOptions) (SyncRun, error) {
	if err := authz.CanTriggerLexiconSync(actor, true); err != nil {
		return SyncRun{}, err
	}
	params, paramsJSON, err := s.prepareSync(trigger, opts)
	if err != nil {
		return SyncRun{}, err
	}

	run, err := s.runner.StartAsync(ctx, JobTypeLexiconSync, trigger, paramsJSON, func(jobCtx context.Context, _ pkgjobs.Run, progress pkgjobs.ProgressFunc) (string, error) {
		return s.executeSync(jobCtx, params, progress)
	})
	if err != nil {
		return run, mapRunnerError(err)
	}
	return run, nil
}

// ListAttributions returns licensing, provenance, and sync-status metadata for
// the built-in radical catalog and external EDRDG sources.
func (s *Service) ListAttributions(ctx context.Context) ([]Attribution, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("lexiconsync: database is required")
	}

	rows, err := s.db.ReadQueries().ListSyncSources(ctx)
	if err != nil {
		return nil, fmt.Errorf("list sync sources: %w", err)
	}

	byKey := make(map[string]sqlcgen.LexiconSyncSource, len(rows))
	for _, row := range rows {
		byKey[row.SourceKey] = row
	}

	items := []Attribution{
		buildBuiltinAttribution(byKey[SourceKeyRadicalsBuiltin]),
		buildKanjidicAttribution(byKey[SourceKeyKanjidic2]),
		buildKradfileAttribution(byKey[SourceKeyKradfile]),
		buildJMdictAttribution(byKey[SourceKeyJMdict]),
		buildWaDokuAttribution(byKey[SourceKeyWaDoku]),
		buildJMdictFuriganaAttribution(byKey[SourceKeyJMdictFurigana]),
		buildKanjiVGAttribution(byKey[SourceKeyKanjiVG]),
	}
	if overlayRow, ok := byKey[SourceKeyKanjiDEOverlay]; ok {
		items = append(items, buildKanjiDEOverlayAttribution(overlayRow))
	}
	return items, nil
}

func buildBuiltinAttribution(row sqlcgen.LexiconSyncSource) Attribution {
	return Attribution{
		Key:         SourceKeyRadicalsBuiltin,
		Name:        "Built-in Kangxi Radical & Variant Catalog",
		Holder:      "Momiji",
		License:     "CC0 1.0",
		LicenseURL:  "https://creativecommons.org/publicdomain/zero/1.0/",
		SourceURL:   builtinCatalogSourceURL,
		Notice:      "Curated Kangxi radical and positional-variant catalog authored for Momiji and dedicated to the public domain under CC0 1.0.",
		Adaptations: []string{},
		Active:      true,
		SyncedAt:    syncedAtPtr(row.SyncedAt),
	}
}

func buildKanjidicAttribution(row sqlcgen.LexiconSyncSource) Attribution {
	active := row.SourceKey == SourceKeyKanjidic2
	return Attribution{
		Key:        SourceKeyKanjidic2,
		Name:       "KANJIDIC2",
		Holder:     edrdgHolderName,
		License:    edrdgLicenseName,
		LicenseURL: edrdgLicenseURL,
		SourceURL:  edrdgSourceURL,
		Notice:     "Uses the KANJIDIC2 dictionary file (compiled by James William Breen and the Electronic Dictionary Research and Development Group). This file is the property of the Electronic Dictionary Research and Development Group, and is used in conformance with the Group's licence (CC BY-SA 4.0).",
		Adaptations: []string{
			"Unicode NFC normalization of characters, readings, and meanings",
			"Okurigana dot splitting into reading stem and okurigana suffix",
			"Joyo grade and Jinmeiyo (grades 9-10) category tag mapping",
			"Scope filtering (joyo, standard, or all)",
			"Subsetting into Momiji SQLite tables",
		},
		Active:   active,
		SyncedAt: syncedAtPtr(row.SyncedAt),
	}
}

func buildKradfileAttribution(row sqlcgen.LexiconSyncSource) Attribution {
	active := row.SourceKey == SourceKeyKradfile
	return Attribution{
		Key:        SourceKeyKradfile,
		Name:       "KRADFILE / RADKFILE",
		Holder:     edrdgHolderName,
		License:    edrdgLicenseName,
		LicenseURL: edrdgLicenseURL,
		SourceURL:  edrdgSourceURL,
		Notice:     "Uses the KRADFILE / RADKFILE kanji-radical decomposition file (compiled by James William Breen and the Electronic Dictionary Research and Development Group). This file is the property of the Electronic Dictionary Research and Development Group, and is used in conformance with the Group's licence (CC BY-SA 4.0).",
		Adaptations: []string{
			"EUC-JP to UTF-8 Unicode NFC transcoding",
			"KRADFILE stand-in glyph aliasing to canonical and positional radical slugs",
		},
		Active:   active,
		SyncedAt: syncedAtPtr(row.SyncedAt),
	}
}

func buildJMdictAttribution(row sqlcgen.LexiconSyncSource) Attribution {
	active := row.SourceKey == SourceKeyJMdict
	return Attribution{
		Key:        SourceKeyJMdict,
		Name:       "JMdict",
		Holder:     "Electronic Dictionary Research and Development Group (EDRDG) & Ulrich Apel / WaDokuJT contributors",
		License:    edrdgLicenseName,
		LicenseURL: edrdgLicenseURL,
		SourceURL:  edrdgSourceURL,
		Notice:     "Uses vocabulary entries (English and German glosses) and single-kanji German glosses from the JMdict dictionary file (Electronic Dictionary Research and Development Group, incorporating German translations originating from Ulrich Apel / WaDokuJT). Used in conformance with the EDRDG licence (CC BY-SA 4.0).",
		Adaptations: []string{
			"Subsetted vocabulary sync (common priority entries or full dictionary) into Momiji SQLite tables",
			"Single-kanji and okurigana-stem German gloss extraction cross-matched against KANJIDIC2 readings as a fallback when WaDoku is disabled or lacks an entry",
			"Priority ranking by common-word tags, primary form position, nf frequency buckets, POS tags, and concise German gloss scoring while preserving canonical POS/misc/field/dialect metadata",
			"Unicode NFC normalization, stripping verbose encyclopedic parentheticals and demoting reading-echo/biographical citations in German glosses, case-insensitive deduplication, and search-only form separation",
		},
		Active:   active,
		SyncedAt: syncedAtPtr(row.SyncedAt),
	}
}

func buildWaDokuAttribution(row sqlcgen.LexiconSyncSource) Attribution {
	active := row.SourceKey == SourceKeyWaDoku
	return Attribution{
		Key:        SourceKeyWaDoku,
		Name:       "WaDoku",
		Holder:     wadokuHolderName,
		License:    wadokuLicenseName,
		LicenseURL: wadokuLicenseURL,
		SourceURL:  wadokuSourceURL,
		Notice:     "Uses German dictionary entries from the WaDoku Japanese–German dictionary XML export (Ulrich Apel & WaDoku e.V. / WaDoku contributors, https://www.wadoku.de/), used in conformance with the Wadoku.de-Daten Lizenz 1.0.",
		Adaptations: []string{
			"Normalized orthographies, readings, and glosses to Unicode NFC; excluded irregular/mistake spellings (type=\"irreg\", type=\"mistake\") and stripped editorial orthography markers (×, △, ▽, ·, ･)",
			"Filtered or demoted proper-noun/title domain entries (e.g. Familienn., Persönlichk., Filmtitel, Werktitel) and omitted auxiliary fields (<def>, <expl>, <birthdeath>, <ref>, pitch accent, and etymology)",
			"Flattened nested <sense> hierarchies, stripped verbose encyclopedic parentheticals, deduplicated case-insensitively, ranked concise glosses first, and capped outputs (up to 6 meanings per kanji; up to 8 senses × 6 glosses per vocabulary entry)",
			"Subsetted to synced JMdict vocabulary and KANJIDIC2 kanji/okurigana readings via POS-aware (form, reading) matching into Momiji SQLite tables (kanji_meanings and vocab_sense_glosses with locale = 'de')",
		},
		Active:   active,
		SyncedAt: syncedAtPtr(row.SyncedAt),
	}
}

func buildJMdictFuriganaAttribution(row sqlcgen.LexiconSyncSource) Attribution {
	active := row.SourceKey == SourceKeyJMdictFurigana
	return Attribution{
		Key:        SourceKeyJMdictFurigana,
		Name:       "JmdictFurigana",
		Holder:     jmdictFuriganaHolderName,
		License:    edrdgLicenseName,
		LicenseURL: edrdgLicenseURL,
		SourceURL:  jmdictFuriganaSourceURL,
		Notice:     "Uses furigana segmentation mappings from JmdictFurigana (derived from EDRDG JMdict), licensed under Creative Commons Attribution-ShareAlike 4.0 (CC BY-SA 4.0).",
		Adaptations: []string{
			"Filtered to active kanji-bearing (form, reading) vocabulary pairs in Momiji SQLite tables",
			"Per-kanji reading extraction with rendaku, handakuon, sokuonbin, okurigana, and reduplication resolution",
			"Heuristic DP alignment fallback for pairs absent from JmdictFurigana",
		},
		Active:   active,
		SyncedAt: syncedAtPtr(row.SyncedAt),
	}
}

func buildKanjiVGAttribution(row sqlcgen.LexiconSyncSource) Attribution {
	active := row.SourceKey == SourceKeyKanjiVG
	return Attribution{
		Key:        SourceKeyKanjiVG,
		Name:       "KanjiVG",
		Holder:     kanjivgHolderName,
		License:    kanjivgLicenseName,
		LicenseURL: kanjivgLicenseURL,
		SourceURL:  kanjivgSourceURL,
		Notice:     "Kanji stroke order diagrams are based on data from KanjiVG (Copyright © 2009–2022 Ulrich Apel, https://kanjivg.tagaini.net/), licensed under Creative Commons Attribution-ShareAlike 3.0 (CC BY-SA 3.0).",
		Adaptations: []string{
			"Extracted ordered SVG path geometry (<path d=\"...\">) per Unicode codepoint on the original 109x109 viewBox",
			"Extracted direct structural component links and positional roles from <g kvg:element> trees, with KRADFILE fallback",
			"Excluded non-canonical calligraphic variant files (e.g. Kaisho variants)",
			"Subsetting to synced lexicon kanji in Momiji SQLite tables",
			"Runtime Tatsutagawa Folio stroke styling (ink colors, rounded caps/joins, start-point marker, and squircle guide frames) without altering underlying path geometry",
		},
		Active:   active,
		SyncedAt: syncedAtPtr(row.SyncedAt),
	}
}

func buildKanjiDEOverlayAttribution(row sqlcgen.LexiconSyncSource) Attribution {
	meta, ok := decodeOverlayAttributionMetadata(row.MetadataJson)
	if !ok {
		meta = KanjiDEOverlaySource{
			Name:    "German Kanji Gloss Overlay",
			Holder:  "Operator-supplied overlay",
			License: "Custom",
			Notice:  "Optional curated German kanji gloss overlay.",
		}
	}
	return Attribution{
		Key:        SourceKeyKanjiDEOverlay,
		Name:       meta.Name,
		Holder:     meta.Holder,
		License:    meta.License,
		LicenseURL: meta.LicenseURL,
		SourceURL:  meta.SourceURL,
		Notice:     meta.Notice,
		Adaptations: []string{
			"Strict JSON schema validation and verified-entry filtering",
			"Unicode NFC normalization",
		},
		Active:   true,
		SyncedAt: syncedAtPtr(row.SyncedAt),
	}
}

func syncedAtPtr(epoch int64) *time.Time {
	if epoch <= 0 {
		return nil
	}
	t := time.Unix(epoch, 0).UTC()
	return &t
}

func (s *Service) prepareSync(trigger pkgjobs.Trigger, opts SyncOptions) (SyncParams, string, error) {
	if s == nil || s.db == nil || s.runner == nil {
		return SyncParams{}, "", errors.New("lexiconsync: service is not initialized")
	}
	if !trigger.IsValid() {
		return SyncParams{}, "", fmt.Errorf("%w: invalid trigger %q", pkgjobs.ErrInvalidInput, trigger)
	}

	var issues []ValidationIssue

	scope := Scope(strings.ToLower(strings.TrimSpace(string(opts.Scope))))
	if scope == "" {
		scope = ScopeStandard
	} else if !scope.IsValid() {
		issues = append(issues, ValidationIssue{
			Field: "scope",
			Code:  "lexicon.sync.invalid_scope",
		})
	}

	vocabScope := VocabScope(strings.ToLower(strings.TrimSpace(string(opts.VocabScope))))
	if vocabScope == "" {
		vocabScope = VocabScopeCommon
	} else if !vocabScope.IsValid() {
		issues = append(issues, ValidationIssue{
			Field: "vocabScope",
			Code:  "lexicon.sync.invalid_vocab_scope",
		})
	}

	mergeMode := MergeMode(strings.ToLower(strings.TrimSpace(string(opts.MergeMode))))
	if mergeMode == "" {
		mergeMode = MergeModeMerge
	} else if !mergeMode.IsValid() {
		issues = append(issues, ValidationIssue{
			Field: "mode",
			Code:  "lexicon.sync.invalid_mode",
		})
	}

	if len(issues) > 0 {
		return SyncParams{}, "", &ValidationError{Issues: issues}
	}

	sourceMode := SourceModeRemote
	if strings.TrimSpace(s.cfg.SourceDir) != "" {
		sourceMode = SourceModeLocal
	}

	params := SyncParams{
		SourceMode: sourceMode,
		Scope:      scope,
		VocabScope: vocabScope,
		MergeMode:  mergeMode,
		Force:      opts.Force,
	}

	raw, err := json.Marshal(syncParamsWire{
		SourceMode: string(params.SourceMode),
		Scope:      string(params.Scope),
		VocabScope: string(params.VocabScope),
		MergeMode:  string(params.MergeMode),
		Force:      params.Force,
	})
	if err != nil {
		return SyncParams{}, "", fmt.Errorf("marshal sync params: %w", err)
	}

	return params, string(raw), nil
}

func mapRunnerError(err error) error {
	if errors.Is(err, pkgjobs.ErrAlreadyRunning) {
		return ErrAlreadyRunning
	}
	return err
}

func decodeSyncParams(raw string) SyncParams {
	var wire syncParamsWire
	if strings.TrimSpace(raw) == "" {
		return SyncParams{}
	}
	if err := json.Unmarshal([]byte(raw), &wire); err != nil {
		return SyncParams{}
	}
	return SyncParams{
		SourceMode: SourceMode(wire.SourceMode),
		Scope:      Scope(wire.Scope),
		VocabScope: VocabScope(wire.VocabScope),
		MergeMode:  MergeMode(wire.MergeMode),
		Force:      wire.Force,
	}
}

func marshalSyncResult(res SyncResult) (string, error) {
	raw, err := json.Marshal(syncResultWire(res))
	if err != nil {
		return "", fmt.Errorf("marshal sync result: %w", err)
	}
	return string(raw), nil
}

func (s *Service) executeSync(ctx context.Context, params SyncParams, progress pkgjobs.ProgressFunc) (string, error) {
	if err := reportProgress(ctx, progress, stageFetching, 0, 0); err != nil {
		return "", err
	}

	rq := s.db.ReadQueries()
	prevRows, err := rq.ListSyncSources(ctx)
	if err != nil {
		return "", fmt.Errorf("read sync sources: %w", err)
	}
	prevSources := buildCachedSources(prevRows)
	builtinSHA := BuiltinAssetsSHA256()

	fetched, err := s.loader.Load(ctx, s.cfg, prevSources, params.Force)
	if err != nil {
		s.logger.ErrorContext(ctx, "lexicon source load failed",
			slog.String("source_mode", string(params.SourceMode)),
			slog.Any("error", err),
		)
		return "", fmt.Errorf("load lexicon sources: %w", err)
	}

	if _, ok := fetched[SourceKeyKanjidic2]; !ok {
		return "", errors.New("lexiconsync: loader did not return kanjidic2 source")
	}
	if _, ok := fetched[SourceKeyKradfile]; !ok {
		return "", errors.New("lexiconsync: loader did not return kradfile source")
	}

	radCount, err := rq.CountRadicalsTotal(ctx)
	if err != nil {
		return "", fmt.Errorf("count radicals: %w", err)
	}
	kanjiCount, err := rq.CountKanjiTotal(ctx)
	if err != nil {
		return "", fmt.Errorf("count kanji: %w", err)
	}
	vocabCount, err := rq.CountVocabTotal(ctx)
	if err != nil {
		return "", fmt.Errorf("count vocab: %w", err)
	}
	furiganaCount, err := rq.CountVocabFuriganaTotal(ctx)
	if err != nil {
		return "", fmt.Errorf("count vocab furigana: %w", err)
	}

	if canShortCircuitSync(params, fetched, prevSources, builtinSHA, s.cfg.AllowUnverifiedGlosses, radCount, kanjiCount, vocabCount, furiganaCount) {
		s.logger.InfoContext(ctx, "lexicon sync skipped unchanged sources",
			slog.String("scope", string(params.Scope)),
			slog.String("vocab_scope", string(params.VocabScope)),
			slog.String("merge_mode", string(params.MergeMode)),
		)
		return marshalSyncResult(SyncResult{SkippedUnchanged: true})
	}

	if err := s.ensurePayloadsPresent(ctx, fetched); err != nil {
		return "", err
	}

	if err := reportProgress(ctx, progress, stageParsing, 0, 0); err != nil {
		return "", err
	}

	catalog, err := LoadRadicalCatalog()
	if err != nil {
		return "", fmt.Errorf("load embedded radical catalog: %w", err)
	}

	kradAliases, err := LoadKRADFILEAliases(catalog)
	if err != nil {
		return "", fmt.Errorf("load embedded kradfile aliases: %w", err)
	}

	parsedKanji, err := ParseKANJIDIC2(fetched[SourceKeyKanjidic2].Data, params.Scope)
	if err != nil {
		return "", fmt.Errorf("parse kanjidic2: %w", err)
	}

	var (
		readingIndex   map[string]KanjiReadingIndex
		jmdictMeanings map[string][]ParsedMeaning
		wadokuData     *WaDokuData
	)
	if _, hasJMdict := fetched[SourceKeyJMdict]; hasJMdict {
		readingIndex = BuildKanjiReadingIndex(parsedKanji)
	} else if _, hasWaDoku := fetched[SourceKeyWaDoku]; hasWaDoku {
		readingIndex = BuildKanjiReadingIndex(parsedKanji)
	}
	if jmdictSrc, ok := fetched[SourceKeyJMdict]; ok {
		jmdictMeanings, err = ParseJMdictGermanKanji(jmdictSrc.Data, readingIndex)
		if err != nil {
			return "", fmt.Errorf("parse jmdict: %w", err)
		}
	}
	if wadokuSrc, ok := fetched[SourceKeyWaDoku]; ok {
		_, hasJMdict := fetched[SourceKeyJMdict]
		includeVocab := params.VocabScope != VocabScopeNone && hasJMdict
		wadokuData, err = parseWaDokuStreamWithOptions(wadokuSrc.Data, readingIndex, includeVocab, maxWaDokuDecompressedBytes)
		if err != nil {
			return "", fmt.Errorf("parse wadoku: %w", err)
		}
		// Release WaDoku archive buffer immediately after streaming parse.
		wadokuSrc.Data = nil
		fetched[SourceKeyWaDoku] = wadokuSrc
		s.logger.InfoContext(ctx, "parsed WaDoku German lexicon",
			slog.Int("kanji_meanings", len(wadokuData.KanjiMeanings)),
			slog.Bool("vocab_index", includeVocab),
		)
	}

	var overlayMeanings map[string][]ParsedMeaning
	var overlayMetaJSON string
	if overlaySrc, ok := fetched[SourceKeyKanjiDEOverlay]; ok {
		parsedOverlay, ovErr := ParseKanjiDEOverlay(overlaySrc.Data, s.cfg.AllowUnverifiedGlosses)
		if ovErr != nil {
			return "", fmt.Errorf("parse kanji_de_overlay: %w", ovErr)
		}
		overlayMeanings = parsedOverlay.MeaningsByChar
		overlayMetaJSON, err = encodeOverlayAttributionMetadata(parsedOverlay.Source)
		if err != nil {
			return "", err
		}
		s.logger.InfoContext(ctx, "parsed German kanji gloss overlay",
			slog.Int("imported_kanji", parsedOverlay.ImportedCount),
			slog.Int("skipped_unverified", parsedOverlay.SkippedUnverified),
			slog.Bool("allow_unverified", s.cfg.AllowUnverifiedGlosses),
		)
	}

	var wadokuKanjiMeanings map[string][]ParsedMeaning
	var wadokuVocab *WaDokuVocabIndex
	if wadokuData != nil {
		wadokuKanjiMeanings = wadokuData.KanjiMeanings
		wadokuVocab = wadokuData.VocabIndex
	}
	germanLinked := mergeGermanMeanings(parsedKanji, jmdictMeanings, wadokuKanjiMeanings, overlayMeanings)

	kradMap, err := ParseKRADFILE(fetched[SourceKeyKradfile].Data, catalog, kradAliases)
	if err != nil {
		return "", fmt.Errorf("parse kradfile: %w", err)
	}

	var kanjivgEntries map[string]ParsedKanjiVGEntry
	var kanjivgStrokes map[string][]string
	if kanjivgSrc, ok := fetched[SourceKeyKanjiVG]; ok {
		kanjivgEntries, err = ParseKanjiVGWithStructure(kanjivgSrc.Data)
		if err != nil {
			return "", fmt.Errorf("parse kanjivg: %w", err)
		}
		kanjivgStrokes = make(map[string][]string, len(kanjivgEntries))
		for char, entry := range kanjivgEntries {
			if len(entry.Strokes) > 0 {
				kanjivgStrokes[char] = entry.Strokes
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	allRadicals := catalog.Radicals()
	canonicalRadicals, variantRadicals := splitRadicals(allRadicals)
	totalRadicals := len(canonicalRadicals) + len(variantRadicals)

	if err := reportProgress(ctx, progress, stageRadicals, 0, totalRadicals); err != nil {
		return "", err
	}

	var stats SyncResult
	stats.GermanMeaningsLinked = germanLinked
	radicalIDBySlug, err := s.syncCanonicalRadicals(ctx, canonicalRadicals, params.MergeMode, &stats)
	if err != nil {
		return "", err
	}
	if err := reportProgress(ctx, progress, stageRadicals, len(canonicalRadicals), totalRadicals); err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	if err := s.syncVariantRadicals(ctx, variantRadicals, radicalIDBySlug, params.MergeMode, &stats); err != nil {
		return "", err
	}
	if err := reportProgress(ctx, progress, stageRadicals, totalRadicals, totalRadicals); err != nil {
		return "", err
	}

	radicalIDByKangxi := make(map[int]int64, maxKangxiNumber)
	for _, rad := range canonicalRadicals {
		if rad.KangxiNumber != nil {
			if id, ok := radicalIDBySlug[rad.Slug]; ok {
				radicalIDByKangxi[*rad.KangxiNumber] = id
			}
		}
	}

	kanjiIDByChar, err := s.syncKanjiBatches(ctx, parsedKanji, radicalIDByKangxi, params.MergeMode, progress, &stats)
	if err != nil {
		return "", err
	}

	if err := s.syncKanjiComponentsBatches(ctx, parsedKanji, kanjivgEntries, kradMap, kradAliases, radicalIDBySlug, kanjiIDByChar, params.MergeMode, progress, &stats); err != nil {
		return "", err
	}

	if len(kanjivgStrokes) > 0 {
		if err := s.syncKanjiStrokesBatches(ctx, kanjiIDByChar, kanjivgStrokes, params.MergeMode, progress, &stats); err != nil {
			return "", err
		}
	}

	if jmdictSrc, ok := fetched[SourceKeyJMdict]; ok && params.VocabScope != VocabScopeNone {
		if err := s.syncJMdictVocabStream(ctx, jmdictSrc.Data, wadokuVocab, kanjiIDByChar, params.VocabScope, progress, &stats); err != nil {
			return "", err
		}
		// Release JMdict archive buffer immediately after streaming vocab writes.
		jmdictSrc.Data = nil
		fetched[SourceKeyJMdict] = jmdictSrc
	}

	if err := s.syncFurigana(ctx, fetched, progress, &stats); err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := reportProgress(ctx, progress, stageLinks, 0, 0); err != nil {
		return "", err
	}

	if err := s.syncOriginLinksAndSources(ctx, allRadicals, radicalIDBySlug, kanjiIDByChar, builtinSHA, params.Scope, params.VocabScope, params.MergeMode, overlayMetaJSON, fetched); err != nil {
		return "", err
	}

	s.logger.InfoContext(ctx, "lexicon sync completed",
		slog.String("scope", string(params.Scope)),
		slog.String("vocab_scope", string(params.VocabScope)),
		slog.String("merge_mode", string(params.MergeMode)),
		slog.Int("radicals_created", stats.RadicalsCreated),
		slog.Int("radicals_updated", stats.RadicalsUpdated),
		slog.Int("kanji_created", stats.KanjiCreated),
		slog.Int("kanji_updated", stats.KanjiUpdated),
		slog.Int("components_linked", stats.ComponentsLinked),
		slog.Int("german_meanings_linked", stats.GermanMeaningsLinked),
		slog.Int("kanji_strokes_linked", stats.KanjiStrokesLinked),
		slog.Int("vocab_created", stats.VocabCreated),
		slog.Int("vocab_updated", stats.VocabUpdated),
		slog.Int("vocab_kanji_linked", stats.VocabKanjiLinked),
		slog.Int("vocab_furigana_aligned", stats.VocabFuriganaAligned),
		slog.Int("vocab_furigana_heuristic", stats.VocabFuriganaHeuristic),
	)

	return marshalSyncResult(stats)
}

func (s *Service) ensurePayloadsPresent(ctx context.Context, fetched map[string]FetchedSource) error {
	keysToCheck := []string{SourceKeyKanjidic2, SourceKeyKradfile}
	for _, optKey := range []string{SourceKeyJMdict, SourceKeyWaDoku, SourceKeyJMdictFurigana, SourceKeyKanjiDEOverlay, SourceKeyKanjiVG} {
		if _, present := fetched[optKey]; present {
			keysToCheck = append(keysToCheck, optKey)
		}
	}

	needsReload := false
	for _, key := range keysToCheck {
		src := fetched[key]
		if src.NotModified || len(src.Data) == 0 {
			needsReload = true
			break
		}
	}
	if !needsReload {
		return nil
	}

	// Only pass cached validators for sources that already gave us fresh Data,
	// so any source that returned 304 is fetched unconditionally.
	retryPrev := make(map[string]CachedSource, len(keysToCheck))
	for _, key := range keysToCheck {
		src := fetched[key]
		if !src.NotModified && len(src.Data) > 0 {
			retryPrev[key] = CachedSource{
				Key:          key,
				SourceURL:    src.URL,
				ETag:         src.ETag,
				LastModified: src.LastModified,
				SHA256:       src.SHA256,
			}
		}
	}

	retryFetched, err := s.loader.Load(ctx, s.cfg, retryPrev, false)
	if err != nil {
		return fmt.Errorf("reload uncached lexicon sources: %w", err)
	}

	for _, key := range keysToCheck {
		if fetched[key].NotModified || len(fetched[key].Data) == 0 {
			rf, ok := retryFetched[key]
			if !ok || rf.NotModified || len(rf.Data) == 0 {
				return fmt.Errorf("lexiconsync: source %s returned empty payload on unconditional fetch", key)
			}
			fetched[key] = rf
		}
	}
	return nil
}

func (s *Service) syncCanonicalRadicals(
	ctx context.Context,
	canonicals []ParsedRadical,
	mergeMode MergeMode,
	stats *SyncResult,
) (map[string]int64, error) {
	var slugMap map[string]int64
	var created, updated int

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		var err error
		slugMap, err = loadRadicalSlugMap(ctx, q)
		if err != nil {
			return err
		}
		created = 0
		updated = 0
		syncedIDs := make([]int64, 0, len(canonicals))

		for _, rad := range canonicals {
			wasCreated, err := upsertRadical(ctx, q, rad, sql.NullInt64{}, slugMap, mergeMode)
			if err != nil {
				return err
			}
			syncedIDs = append(syncedIDs, slugMap[rad.Slug])
			if wasCreated {
				created++
			} else {
				updated++
			}
		}
		if err := search.SyncRadicalFTSBatch(ctx, q, syncedIDs); err != nil {
			return fmt.Errorf("sync canonical radicals fts: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("sync canonical radicals: %w", err)
	}

	stats.RadicalsCreated += created
	stats.RadicalsUpdated += updated
	return slugMap, nil
}

func (s *Service) syncVariantRadicals(
	ctx context.Context,
	variants []ParsedRadical,
	slugMap map[string]int64,
	mergeMode MergeMode,
	stats *SyncResult,
) error {
	var created, updated int

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		txSlugMap, err := loadRadicalSlugMap(ctx, q)
		if err != nil {
			return err
		}
		created = 0
		updated = 0
		syncedIDs := make([]int64, 0, len(variants))

		for _, rad := range variants {
			canonID, ok := txSlugMap[rad.CanonicalSlug]
			if !ok {
				return fmt.Errorf("variant radical %q references missing canonical slug %q", rad.Slug, rad.CanonicalSlug)
			}
			wasCreated, err := upsertRadical(ctx, q, rad, sql.NullInt64{Int64: canonID, Valid: true}, txSlugMap, mergeMode)
			if err != nil {
				return err
			}
			syncedIDs = append(syncedIDs, txSlugMap[rad.Slug])
			if wasCreated {
				created++
			} else {
				updated++
			}
		}
		maps.Copy(slugMap, txSlugMap)
		if err := search.SyncRadicalFTSBatch(ctx, q, syncedIDs); err != nil {
			return fmt.Errorf("sync variant radicals fts: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("sync variant radicals: %w", err)
	}

	stats.RadicalsCreated += created
	stats.RadicalsUpdated += updated
	return nil
}

func loadRadicalSlugMap(ctx context.Context, q *sqlcgen.Queries) (map[string]int64, error) {
	rows, err := q.ListAllRadicalSlugIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list radical slug ids: %w", err)
	}
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.Slug] = r.ID
	}
	return out, nil
}

func upsertRadical(
	ctx context.Context,
	q *sqlcgen.Queries,
	rad ParsedRadical,
	canonicalID sql.NullInt64,
	slugMap map[string]int64,
	mergeMode MergeMode,
) (bool, error) {
	charParam := sql.NullString{String: rad.Character, Valid: rad.Character != ""}
	kangxiParam := nullIntPtr64(rad.KangxiNumber)

	radID, exists := slugMap[rad.Slug]
	if !exists {
		pubID, err := publicid.New()
		if err != nil {
			return false, fmt.Errorf("generate radical public id (%s): %w", rad.Slug, err)
		}
		entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     lexiconKindRadical,
		})
		if err != nil {
			return false, fmt.Errorf("create radical lexicon entry (%s): %w", rad.Slug, err)
		}
		if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
			ID:                 entry.ID,
			Slug:               rad.Slug,
			Character:          charParam,
			KangxiNumber:       kangxiParam,
			CanonicalRadicalID: canonicalID,
			StrokeCount:        int64(rad.StrokeCount),
			JapaneseName:       rad.Names["ja"],
		}); err != nil {
			return false, fmt.Errorf("create radical (%s): %w", rad.Slug, err)
		}
		radID = entry.ID
		slugMap[rad.Slug] = radID
	} else {
		if _, err := q.UpdateSyncedRadical(ctx, sqlcgen.UpdateSyncedRadicalParams{
			Character:          charParam,
			KangxiNumber:       kangxiParam,
			CanonicalRadicalID: canonicalID,
			StrokeCount:        int64(rad.StrokeCount),
			JapaneseName:       rad.Names["ja"],
			ID:                 radID,
		}); err != nil {
			return false, fmt.Errorf("update radical (%s): %w", rad.Slug, err)
		}
		if _, err := q.TouchLexiconEntry(ctx, radID); err != nil {
			return false, fmt.Errorf("touch radical entry (%s): %w", rad.Slug, err)
		}
	}

	if err := syncRadicalPositions(ctx, q, radID, rad.Slug, rad.Positions, mergeMode); err != nil {
		return false, err
	}
	if err := syncRadicalTranslations(ctx, q, radID, rad.Slug, rad.Names, mergeMode); err != nil {
		return false, err
	}

	return !exists, nil
}

func syncRadicalPositions(
	ctx context.Context,
	q *sqlcgen.Queries,
	radID int64,
	slug string,
	positions []string,
	mergeMode MergeMode,
) error {
	if mergeMode == MergeModeOverwrite {
		if _, err := q.DeleteRadicalPositionsForSync(ctx, radID); err != nil {
			return fmt.Errorf("delete radical positions (%s): %w", slug, err)
		}
	}
	for _, pos := range positions {
		if err := q.InsertRadicalPositionIgnore(ctx, sqlcgen.InsertRadicalPositionIgnoreParams{
			RadicalID: radID,
			Position:  pos,
		}); err != nil {
			return fmt.Errorf("insert radical position (%s, %s): %w", slug, pos, err)
		}
	}
	return nil
}

func syncRadicalTranslations(
	ctx context.Context,
	q *sqlcgen.Queries,
	radID int64,
	slug string,
	names map[string]string,
	mergeMode MergeMode,
) error {
	for _, locale := range slices.Sorted(maps.Keys(names)) {
		if locale != "en" && locale != "de" {
			continue
		}
		name := names[locale]
		if mergeMode == MergeModeOverwrite {
			if err := q.UpsertRadicalTranslationName(ctx, sqlcgen.UpsertRadicalTranslationNameParams{
				RadicalID: radID,
				Locale:    locale,
				Name:      name,
			}); err != nil {
				return fmt.Errorf("upsert radical translation (%s, %s): %w", slug, locale, err)
			}
			continue
		}
		if err := q.InsertRadicalTranslationIgnore(ctx, sqlcgen.InsertRadicalTranslationIgnoreParams{
			RadicalID: radID,
			Locale:    locale,
			Name:      name,
		}); err != nil {
			return fmt.Errorf("insert radical translation (%s, %s): %w", slug, locale, err)
		}
	}
	return nil
}

func (s *Service) syncKanjiBatches(
	ctx context.Context,
	parsedKanji []ParsedKanji,
	radicalIDByKangxi map[int]int64,
	mergeMode MergeMode,
	progress pkgjobs.ProgressFunc,
	stats *SyncResult,
) (map[string]int64, error) {
	existingRows, err := s.db.ReadQueries().ListAllKanjiCharIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list kanji character ids: %w", err)
	}
	kanjiIDByChar := make(map[string]int64, len(existingRows)+len(parsedKanji))
	for _, row := range existingRows {
		kanjiIDByChar[row.Character] = row.ID
	}

	totalKanji := len(parsedKanji)
	if err := reportProgress(ctx, progress, stageKanji, 0, totalKanji); err != nil {
		return nil, err
	}

	for start := 0; start < totalKanji; start += kanjiSyncBatchSize {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		end := min(start+kanjiSyncBatchSize, totalKanji)
		batch := parsedKanji[start:end]

		var batchCreated, batchUpdated int
		batchNewIDs := make(map[string]int64, len(batch))

		err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			batchCreated = 0
			batchUpdated = 0
			clear(batchNewIDs)
			syncedIDs := make([]int64, 0, len(batch))

			for _, pk := range batch {
				wasCreated, err := upsertKanji(
					ctx,
					q,
					pk,
					radicalIDByKangxi,
					kanjiIDByChar,
					batchNewIDs,
					mergeMode,
				)
				if err != nil {
					return err
				}
				if id, ok := batchNewIDs[pk.Character]; ok {
					syncedIDs = append(syncedIDs, id)
				} else if id, ok := kanjiIDByChar[pk.Character]; ok {
					syncedIDs = append(syncedIDs, id)
				}
				if wasCreated {
					batchCreated++
				} else {
					batchUpdated++
				}
			}
			if err := search.SyncKanjiFTSBatch(ctx, q, syncedIDs); err != nil {
				return fmt.Errorf("sync kanji batch fts: %w", err)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("sync kanji batch [%d:%d]: %w", start, end, err)
		}

		maps.Copy(kanjiIDByChar, batchNewIDs)
		stats.KanjiCreated += batchCreated
		stats.KanjiUpdated += batchUpdated

		if err := reportProgress(ctx, progress, stageKanji, end, totalKanji); err != nil {
			return nil, err
		}
	}

	return kanjiIDByChar, nil
}

func upsertKanji(
	ctx context.Context,
	q *sqlcgen.Queries,
	pk ParsedKanji,
	radicalIDByKangxi map[int]int64,
	kanjiIDByChar map[string]int64,
	batchNewIDs map[string]int64,
	mergeMode MergeMode,
) (created bool, err error) {
	var kangxiRadID sql.NullInt64
	if pk.KangxiNumber != nil {
		if rid, ok := radicalIDByKangxi[*pk.KangxiNumber]; ok {
			kangxiRadID = sql.NullInt64{Int64: rid, Valid: true}
		}
	}

	jlptParam := nullIntPtr64(pk.JLPTLevel)
	joyoParam := nullIntPtr64(pk.JoyoGrade)
	freqParam := nullIntPtr64(pk.FrequencyRank)

	kanjiID, exists := batchNewIDs[pk.Character]
	if !exists {
		kanjiID, exists = kanjiIDByChar[pk.Character]
	}

	if !exists {
		pubID, idErr := publicid.New()
		if idErr != nil {
			return false, fmt.Errorf("generate kanji public id (%s): %w", pk.Character, idErr)
		}
		entry, entryErr := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     lexiconKindKanji,
		})
		if entryErr != nil {
			return false, fmt.Errorf("create kanji lexicon entry (%s): %w", pk.Character, entryErr)
		}
		if _, createErr := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID:              entry.ID,
			Character:       pk.Character,
			StrokeCount:     int64(pk.StrokeCount),
			KangxiRadicalID: kangxiRadID,
			JlptLevel:       jlptParam,
			JoyoGrade:       joyoParam,
			FrequencyRank:   freqParam,
		}); createErr != nil {
			return false, fmt.Errorf("create kanji (%s): %w", pk.Character, createErr)
		}
		kanjiID = entry.ID
		batchNewIDs[pk.Character] = kanjiID
	} else {
		if _, updErr := q.UpdateSyncedKanji(ctx, sqlcgen.UpdateSyncedKanjiParams{
			StrokeCount:     int64(pk.StrokeCount),
			KangxiRadicalID: kangxiRadID,
			JlptLevel:       jlptParam,
			JoyoGrade:       joyoParam,
			FrequencyRank:   freqParam,
			ID:              kanjiID,
		}); updErr != nil {
			return false, fmt.Errorf("update kanji (%s): %w", pk.Character, updErr)
		}
		if _, touchErr := q.TouchLexiconEntry(ctx, kanjiID); touchErr != nil {
			return false, fmt.Errorf("touch kanji entry (%s): %w", pk.Character, touchErr)
		}
	}

	if err := syncKanjiReadings(ctx, q, kanjiID, pk.Character, pk.Readings, mergeMode); err != nil {
		return false, err
	}
	if err := syncKanjiMeanings(ctx, q, kanjiID, pk.Character, pk.Meanings, mergeMode); err != nil {
		return false, err
	}
	if pk.IsJinmeiyo {
		if err := q.InsertEntryTagIgnore(ctx, sqlcgen.InsertEntryTagIgnoreParams{
			EntryID: kanjiID,
			Key:     tagKeyCategory,
			Value:   tagValJinmeiyo,
		}); err != nil {
			return false, fmt.Errorf("insert jinmeiyo tag (%s): %w", pk.Character, err)
		}
	}

	return !exists, nil
}

func syncKanjiReadings(
	ctx context.Context,
	q *sqlcgen.Queries,
	kanjiID int64,
	character string,
	readings []ParsedReading,
	mergeMode MergeMode,
) error {
	if mergeMode == MergeModeOverwrite {
		if _, err := q.DeleteKanjiReadingsForSync(ctx, kanjiID); err != nil {
			return fmt.Errorf("delete kanji readings (%s): %w", character, err)
		}
	}
	for _, r := range readings {
		if err := q.InsertKanjiReadingIgnore(ctx, sqlcgen.InsertKanjiReadingIgnoreParams{
			KanjiID:     kanjiID,
			ReadingType: r.Type,
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
			IsPrimary:   boolToInt64(r.IsPrimary),
			IsJoyo:      boolToInt64(r.IsJoyo),
			SortOrder:   int64(r.SortOrder),
		}); err != nil {
			return fmt.Errorf("insert kanji reading (%s): %w", character, err)
		}
	}
	return nil
}

func syncKanjiMeanings(
	ctx context.Context,
	q *sqlcgen.Queries,
	kanjiID int64,
	character string,
	meanings []ParsedMeaning,
	mergeMode MergeMode,
) error {
	if mergeMode == MergeModeOverwrite {
		seenLocale := map[string]struct{}{"de": {}}
		locales := []string{"de"}
		for _, m := range meanings {
			if _, ok := seenLocale[m.Locale]; !ok {
				seenLocale[m.Locale] = struct{}{}
				locales = append(locales, m.Locale)
			}
		}
		slices.Sort(locales)
		for _, loc := range locales {
			if _, err := q.DeleteKanjiMeaningsByLocaleForSync(ctx, sqlcgen.DeleteKanjiMeaningsByLocaleForSyncParams{
				KanjiID: kanjiID,
				Locale:  loc,
			}); err != nil {
				return fmt.Errorf("delete kanji meanings (%s, %s): %w", character, loc, err)
			}
		}
	}
	for _, m := range meanings {
		if err := q.InsertKanjiMeaningIgnore(ctx, sqlcgen.InsertKanjiMeaningIgnoreParams{
			KanjiID:   kanjiID,
			Locale:    m.Locale,
			Meaning:   m.Text,
			IsPrimary: boolToInt64(m.IsPrimary),
			SortOrder: int64(m.SortOrder),
		}); err != nil {
			return fmt.Errorf("insert kanji meaning (%s, %s): %w", character, m.Locale, err)
		}
	}
	return nil
}

func (s *Service) syncKanjiComponentsBatches(
	ctx context.Context,
	parsedKanji []ParsedKanji,
	kanjivgEntries map[string]ParsedKanjiVGEntry,
	kradMap map[string][]string,
	kradAliases *KRADFILEAliases,
	radicalIDBySlug map[string]int64,
	kanjiIDByChar map[string]int64,
	mergeMode MergeMode,
	progress pkgjobs.ProgressFunc,
	stats *SyncResult,
) error {
	totalKanji := len(parsedKanji)
	if err := reportProgress(ctx, progress, stageLinks, 0, totalKanji); err != nil {
		return err
	}

	var kanjivgKanjiCount, kradFallbackCount int
	for start := 0; start < totalKanji; start += kanjiSyncBatchSize {
		if err := ctx.Err(); err != nil {
			return err
		}

		end := min(start+kanjiSyncBatchSize, totalKanji)
		batch := parsedKanji[start:end]

		var batchLinked, batchKVG, batchFallback int
		err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			batchLinked = 0
			batchKVG = 0
			batchFallback = 0
			for _, pk := range batch {
				kanjiID, ok := kanjiIDByChar[pk.Character]
				if !ok {
					continue
				}

				var components []resolvedComponent
				if entry, hasKVG := kanjivgEntries[pk.Character]; hasKVG && entry.Root != nil {
					components = resolveKanjiVGComponents(pk.Character, kanjiID, entry.Root, kradAliases, radicalIDBySlug, kanjiIDByChar)
				}
				if len(components) > 0 {
					batchKVG++
				} else {
					components = resolveKRADFILEComponents(kanjiID, kradMap[pk.Character], radicalIDBySlug)
					if len(components) > 0 {
						batchFallback++
					}
				}

				linked, linkErr := syncKanjiComponents(ctx, q, kanjiID, pk.Character, components, mergeMode)
				if linkErr != nil {
					return linkErr
				}
				batchLinked += linked
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("sync kanji components batch [%d:%d]: %w", start, end, err)
		}

		kanjivgKanjiCount += batchKVG
		kradFallbackCount += batchFallback
		stats.ComponentsLinked += batchLinked

		if err := reportProgress(ctx, progress, stageLinks, end, totalKanji); err != nil {
			return err
		}
	}

	if len(kanjivgEntries) > 0 {
		s.logger.InfoContext(ctx, "linked kanji components from KanjiVG with KRADFILE fallback",
			slog.Int("kanjivg_kanji", kanjivgKanjiCount),
			slog.Int("kradfile_fallback_kanji", kradFallbackCount),
			slog.Int("components_linked", stats.ComponentsLinked),
		)
	}

	return nil
}

func resolveKRADFILEComponents(kanjiID int64, componentSlugs []string, radicalIDBySlug map[string]int64) []resolvedComponent {
	if len(componentSlugs) == 0 {
		return nil
	}
	out := make([]resolvedComponent, 0, len(componentSlugs))
	seen := make(map[int64]struct{}, len(componentSlugs))
	for _, slug := range componentSlugs {
		compID, ok := radicalIDBySlug[slug]
		if !ok || compID == kanjiID {
			continue
		}
		if _, dup := seen[compID]; dup {
			continue
		}
		seen[compID] = struct{}{}
		out = append(out, resolvedComponent{ComponentID: compID})
	}
	return out
}

func syncKanjiComponents(
	ctx context.Context,
	q *sqlcgen.Queries,
	kanjiID int64,
	character string,
	components []resolvedComponent,
	mergeMode MergeMode,
) (int, error) {
	if mergeMode == MergeModeOverwrite {
		if _, err := q.DeleteKanjiComponentsByRole(ctx, sqlcgen.DeleteKanjiComponentsByRoleParams{
			KanjiID: kanjiID,
			Role:    componentRoleDefault,
		}); err != nil {
			return 0, fmt.Errorf("delete kanji components (%s): %w", character, err)
		}
	}

	linked := 0
	for _, comp := range components {
		if err := q.InsertKanjiComponentIgnore(ctx, sqlcgen.InsertKanjiComponentIgnoreParams{
			KanjiID:     kanjiID,
			ComponentID: comp.ComponentID,
			Role:        componentRoleDefault,
			Position:    comp.Position,
			SortOrder:   int64(linked),
		}); err != nil {
			return 0, fmt.Errorf("insert kanji component (%s, id=%d): %w", character, comp.ComponentID, err)
		}
		linked++
	}
	return linked, nil
}

func (s *Service) syncKanjiStrokesBatches(
	ctx context.Context,
	kanjiIDByChar map[string]int64,
	kanjivgMap map[string][]string,
	mergeMode MergeMode,
	progress pkgjobs.ProgressFunc,
	stats *SyncResult,
) error {
	matchedChars := make([]string, 0, len(kanjiIDByChar))
	unmatchedIDs := make([]int64, 0)
	for char, kanjiID := range kanjiIDByChar {
		if len(kanjivgMap[char]) > 0 {
			matchedChars = append(matchedChars, char)
		} else if mergeMode == MergeModeOverwrite {
			unmatchedIDs = append(unmatchedIDs, kanjiID)
		}
	}
	slices.Sort(matchedChars)
	slices.Sort(unmatchedIDs)

	total := len(matchedChars)
	if err := reportProgress(ctx, progress, stageStrokes, 0, total); err != nil {
		return err
	}

	for start := 0; start < total; start += kanjiSyncBatchSize {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := min(start+kanjiSyncBatchSize, total)
		batch := matchedChars[start:end]

		err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			for _, char := range batch {
				kanjiID := kanjiIDByChar[char]
				if _, delErr := q.DeleteKanjiStrokesForSync(ctx, kanjiID); delErr != nil {
					return fmt.Errorf("delete kanji strokes (%s): %w", char, delErr)
				}
				for idx, svgPath := range kanjivgMap[char] {
					if insErr := q.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
						KanjiID:     kanjiID,
						StrokeIndex: int64(idx + 1),
						SvgPath:     svgPath,
					}); insErr != nil {
						return fmt.Errorf("insert kanji stroke (%s #%d): %w", char, idx+1, insErr)
					}
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("sync kanji strokes batch [%d:%d]: %w", start, end, err)
		}

		stats.KanjiStrokesLinked += len(batch)
		if err := reportProgress(ctx, progress, stageStrokes, end, total); err != nil {
			return err
		}
	}

	for start := 0; start < len(unmatchedIDs); start += kanjiSyncBatchSize {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := min(start+kanjiSyncBatchSize, len(unmatchedIDs))
		batchIDs := unmatchedIDs[start:end]
		err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			for _, kanjiID := range batchIDs {
				if _, delErr := q.DeleteKanjiStrokesForSync(ctx, kanjiID); delErr != nil {
					return fmt.Errorf("delete stale kanji strokes (id=%d): %w", kanjiID, delErr)
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("prune stale kanji strokes batch [%d:%d]: %w", start, end, err)
		}
	}

	return nil
}

func (s *Service) syncOriginLinksAndSources(
	ctx context.Context,
	radicals []ParsedRadical,
	radicalIDBySlug map[string]int64,
	kanjiIDByChar map[string]int64,
	builtinSHA string,
	scope Scope,
	vocabScope VocabScope,
	mergeMode MergeMode,
	overlayMetaJSON string,
	fetched map[string]FetchedSource,
) error {
	return s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		for _, rad := range radicals {
			if rad.OriginKanji == "" {
				continue
			}
			radID, okRad := radicalIDBySlug[rad.Slug]
			kanjiID, okKanji := kanjiIDByChar[rad.OriginKanji]
			if !okRad || !okKanji {
				continue
			}
			if err := q.InsertRadicalOriginKanjiIgnore(ctx, sqlcgen.InsertRadicalOriginKanjiIgnoreParams{
				RadicalID: radID,
				KanjiID:   kanjiID,
			}); err != nil {
				return fmt.Errorf("insert radical origin kanji (%s -> %s): %w", rad.Slug, rad.OriginKanji, err)
			}
		}

		if err := q.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
			SourceKey:     SourceKeyRadicalsBuiltin,
			SourceUrl:     builtinCatalogSourceURL,
			Etag:          formatBuiltinTag(scope, s.cfg.AllowUnverifiedGlosses),
			LastModified:  "",
			ContentSha256: builtinSHA,
		}); err != nil {
			return fmt.Errorf("upsert radicals_builtin sync source: %w", err)
		}

		for _, key := range []string{SourceKeyKanjidic2, SourceKeyKradfile} {
			src := fetched[key]
			if err := q.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
				SourceKey:     key,
				SourceUrl:     src.URL,
				Etag:          src.ETag,
				LastModified:  src.LastModified,
				ContentSha256: src.SHA256,
			}); err != nil {
				return fmt.Errorf("upsert %s sync source: %w", key, err)
			}
		}

		for _, optKey := range []string{SourceKeyJMdict, SourceKeyWaDoku, SourceKeyJMdictFurigana, SourceKeyKanjiDEOverlay, SourceKeyKanjiVG} {
			src, present := fetched[optKey]
			if !present {
				if mergeMode == MergeModeOverwrite {
					if _, err := q.DeleteSyncSource(ctx, optKey); err != nil {
						return fmt.Errorf("delete stale %s sync source: %w", optKey, err)
					}
					if optKey == SourceKeyKanjiVG {
						if _, err := q.DeleteAllKanjiStrokesForSync(ctx); err != nil {
							return fmt.Errorf("delete stale kanji strokes on overwrite: %w", err)
						}
					}
				}
				continue
			}
			metaJSON := ""
			if optKey == SourceKeyKanjiDEOverlay {
				metaJSON = overlayMetaJSON
			}
			if err := q.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
				SourceKey:     optKey,
				SourceUrl:     src.URL,
				Etag:          src.ETag,
				LastModified:  src.LastModified,
				ContentSha256: src.SHA256,
				MetadataJson:  metaJSON,
			}); err != nil {
				return fmt.Errorf("upsert %s sync source: %w", optKey, err)
			}
		}

		// Track JMdict vocabulary sync state separately so changing vocabScope invalidates cache.
		if jmdictSrc, ok := fetched[SourceKeyJMdict]; ok && vocabScope != VocabScopeNone {
			vocabMetaJSON, err := encodeVocabSourceMetadata(vocabScope)
			if err != nil {
				return err
			}
			if err := q.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
				SourceKey:     SourceKeyJMdictVocab,
				SourceUrl:     jmdictSrc.URL,
				Etag:          jmdictSrc.ETag,
				LastModified:  jmdictSrc.LastModified,
				ContentSha256: jmdictSrc.SHA256,
				MetadataJson:  vocabMetaJSON,
			}); err != nil {
				return fmt.Errorf("upsert %s sync source: %w", SourceKeyJMdictVocab, err)
			}
		} else if mergeMode == MergeModeOverwrite && vocabScope == VocabScopeNone {
			// Clear sync state marker only; never delete vocab rows so user decks/overlays stay intact.
			if _, err := q.DeleteSyncSource(ctx, SourceKeyJMdictVocab); err != nil {
				return fmt.Errorf("delete stale %s sync source: %w", SourceKeyJMdictVocab, err)
			}
		}

		return nil
	})
}

func buildCachedSources(rows []sqlcgen.LexiconSyncSource) map[string]CachedSource {
	out := make(map[string]CachedSource, len(rows))
	for _, r := range rows {
		out[r.SourceKey] = CachedSource{
			Key:          r.SourceKey,
			SourceURL:    r.SourceUrl,
			ETag:         r.Etag,
			LastModified: r.LastModified,
			SHA256:       r.ContentSha256,
			MetadataJSON: r.MetadataJson,
			SyncedAt:     time.Unix(r.SyncedAt, 0).UTC(),
		}
	}
	return out
}

func canShortCircuitSync(
	params SyncParams,
	fetched map[string]FetchedSource,
	prev map[string]CachedSource,
	builtinSHA string,
	allowUnverified bool,
	radCount int64,
	kanjiCount int64,
	vocabCount int64,
	furiganaCount int64,
) bool {
	if params.Force || params.MergeMode != MergeModeMerge {
		return false
	}
	if radCount <= 0 || kanjiCount <= 0 {
		return false
	}
	// Handle v13 -> v14 upgrades cleanly even when all source SHAs match.
	if vocabCount > 0 && furiganaCount == 0 {
		return false
	}
	prevBuiltin, ok := prev[SourceKeyRadicalsBuiltin]
	if !ok || prevBuiltin.SHA256 != builtinSHA {
		return false
	}
	prevScope, prevAllowUnverified := parseBuiltinTag(prevBuiltin.ETag)
	if !scopeCovers(prevScope, params.Scope) || prevAllowUnverified != allowUnverified {
		return false
	}
	if !isSourceUnchanged(fetched[SourceKeyKanjidic2], prev[SourceKeyKanjidic2]) ||
		!isSourceUnchanged(fetched[SourceKeyKradfile], prev[SourceKeyKradfile]) {
		return false
	}
	for _, optKey := range []string{SourceKeyJMdict, SourceKeyWaDoku, SourceKeyJMdictFurigana, SourceKeyKanjiDEOverlay, SourceKeyKanjiVG} {
		src, hasFetched := fetched[optKey]
		prevSrc, hasPrev := prev[optKey]
		if hasFetched != hasPrev {
			return false
		}
		if hasFetched && !isSourceUnchanged(src, prevSrc) {
			return false
		}
	}
	if jmdictSrc, hasJMdict := fetched[SourceKeyJMdict]; hasJMdict && params.VocabScope != VocabScopeNone {
		if vocabCount <= 0 {
			return false
		}
		prevVocab, hasPrevVocab := prev[SourceKeyJMdictVocab]
		if !hasPrevVocab || !isSourceUnchanged(jmdictSrc, prevVocab) {
			return false
		}
		prevVocabScope := decodeVocabSourceScope(prevVocab.MetadataJSON)
		if !vocabScopeCovers(prevVocabScope, params.VocabScope) {
			return false
		}
	}
	return true
}

func isSourceUnchanged(src FetchedSource, prev CachedSource) bool {
	if src.NotModified {
		return true
	}
	return prev.SHA256 != "" && src.SHA256 != "" && src.SHA256 == prev.SHA256
}

func formatBuiltinTag(scope Scope, allowUnverified bool) string {
	tag := builtinScopeTagPrefix + string(scope)
	if allowUnverified {
		tag += "|unverified"
	}
	return tag
}

func parseBuiltinTag(etag string) (Scope, bool) {
	raw, ok := strings.CutPrefix(etag, builtinScopeTagPrefix)
	if !ok {
		return "", false
	}
	scopeRaw, suffix, hasSep := strings.Cut(raw, "|")
	s := Scope(scopeRaw)
	if !s.IsValid() {
		return "", false
	}
	return s, hasSep && suffix == "unverified"
}

func mergeGermanMeanings(
	parsedKanji []ParsedKanji,
	jmdictMeanings map[string][]ParsedMeaning,
	wadokuMeanings map[string][]ParsedMeaning,
	overlayMeanings map[string][]ParsedMeaning,
) int {
	linked := 0
	for i := range parsedKanji {
		char := parsedKanji[i].Character
		var otherMeanings []ParsedMeaning
		var kdDEMeanings []ParsedMeaning
		for _, m := range parsedKanji[i].Meanings {
			if m.Locale == "de" {
				kdDEMeanings = append(kdDEMeanings, m)
			} else {
				otherMeanings = append(otherMeanings, m)
			}
		}

		var winningDE []ParsedMeaning
		switch {
		case len(overlayMeanings[char]) > 0:
			winningDE = overlayMeanings[char]
		case len(wadokuMeanings[char]) > 0:
			winningDE = wadokuMeanings[char]
		case len(kdDEMeanings) > 0:
			winningDE = kdDEMeanings
		case len(jmdictMeanings[char]) > 0:
			winningDE = jmdictMeanings[char]
		}

		if len(winningDE) > 0 {
			linked++
			combined := make([]ParsedMeaning, 0, len(otherMeanings)+len(winningDE))
			combined = append(combined, otherMeanings...)
			combined = append(combined, winningDE...)
			parsedKanji[i].Meanings = combined
		} else {
			parsedKanji[i].Meanings = otherMeanings
		}
	}
	return linked
}

func scopeCovers(prev, req Scope) bool {
	switch prev {
	case ScopeAll:
		return req == ScopeJoyo || req == ScopeStandard || req == ScopeAll
	case ScopeStandard:
		return req == ScopeJoyo || req == ScopeStandard
	case ScopeJoyo:
		return req == ScopeJoyo
	default:
		return false
	}
}

func splitRadicals(all []ParsedRadical) (canonicals, variants []ParsedRadical) {
	canonicals = make([]ParsedRadical, 0, maxKangxiNumber)
	variants = make([]ParsedRadical, 0, len(all))
	for _, r := range all {
		if r.CanonicalSlug == "" {
			canonicals = append(canonicals, r)
		} else {
			variants = append(variants, r)
		}
	}
	return canonicals, variants
}

func reportProgress(ctx context.Context, progress pkgjobs.ProgressFunc, stage string, current, total int) error {
	if progress == nil {
		return nil
	}
	return progress(ctx, stage, current, total)
}

func nullIntPtr64(v *int) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*v), Valid: true}
}

func boolToInt64(v bool) int64 {
	if v {
		return 1
	}
	return 0
}
