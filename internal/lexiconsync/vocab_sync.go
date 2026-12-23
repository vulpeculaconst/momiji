package lexiconsync

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/search"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const (
	vocabSyncBatchSize     = 250
	vocabMaxFreqSortKey    = int64(2147483647)
	vocabSourceExternalKey = "jmdict"
	lexiconKindVocab       = "vocab"
	stageVocab             = "vocab"
)

type vocabSourceMetadata struct {
	VocabScope string `json:"vocabScope"`
}

func encodeVocabSourceMetadata(scope VocabScope) (string, error) {
	raw, err := json.Marshal(vocabSourceMetadata{VocabScope: string(scope)})
	if err != nil {
		return "", fmt.Errorf("encode vocab source metadata: %w", err)
	}
	return string(raw), nil
}

func decodeVocabSourceScope(metaJSON string) VocabScope {
	if strings.TrimSpace(metaJSON) == "" {
		return ""
	}
	var meta vocabSourceMetadata
	if err := json.Unmarshal([]byte(metaJSON), &meta); err != nil {
		return ""
	}
	s := VocabScope(strings.ToLower(strings.TrimSpace(meta.VocabScope)))
	if !s.IsValid() {
		return ""
	}
	return s
}

func vocabScopeCovers(prev, req VocabScope) bool {
	switch prev {
	case VocabScopeAll:
		return req == VocabScopeNone || req == VocabScopeCommon || req == VocabScopeAll
	case VocabScopeCommon:
		return req == VocabScopeNone || req == VocabScopeCommon
	case VocabScopeNone:
		return req == VocabScopeNone
	default:
		return req == VocabScopeNone
	}
}

func (s *Service) syncJMdictVocabStream(
	ctx context.Context,
	jmdictData []byte,
	wadokuVocab *WaDokuVocabIndex,
	kanjiIDByChar map[string]int64,
	vocabScope VocabScope,
	progress pkgjobs.ProgressFunc,
	stats *SyncResult,
) error {
	if vocabScope == "" || vocabScope == VocabScopeNone {
		return nil
	}
	if err := reportProgress(ctx, progress, stageVocab, 0, 0); err != nil {
		return err
	}

	processed := 0
	_, err := ParseJMdictStream(jmdictData, nil, vocabScope, vocabSyncBatchSize, func(batch []ParsedVocab) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if wadokuVocab != nil {
			for i := range batch {
				applyWaDokuVocabGermanSenses(&batch[i], wadokuVocab)
			}
		}
		if err := s.writeVocabBatch(ctx, batch, kanjiIDByChar, stats); err != nil {
			return err
		}
		processed += len(batch)
		return reportProgress(ctx, progress, stageVocab, processed, 0)
	})
	if err != nil {
		return fmt.Errorf("stream jmdict vocab: %w", err)
	}

	// Compact FTS5 index segments after bulk vocabulary sync.
	if processed > 0 {
		if err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			return q.OptimizeVocabFTS(ctx)
		}); err != nil {
			return fmt.Errorf("optimize vocab fts: %w", err)
		}
	}
	return nil
}

func applyWaDokuVocabGermanSenses(pv *ParsedVocab, wadokuVocab *WaDokuVocabIndex) {
	if pv == nil || wadokuVocab == nil {
		return
	}
	deSenses, ok := wadokuVocab.Lookup(*pv)
	if !ok || len(deSenses) == 0 {
		return
	}

	// Remove JMdict German fallback glosses, drop empty senses, and keep EN senses contiguous.
	kept := make([]ParsedVocabSense, 0, len(pv.Senses)+len(deSenses))
	for _, sense := range pv.Senses {
		nonDE := make([]ParsedVocabGloss, 0, len(sense.Glosses))
		for _, g := range sense.Glosses {
			if g.Locale == "de" {
				continue
			}
			g.SortOrder = len(nonDE)
			nonDE = append(nonDE, g)
		}
		if len(nonDE) == 0 {
			continue
		}
		sense.Glosses = nonDE
		sense.SortOrder = len(kept)
		kept = append(kept, sense)
	}

	// Append WaDoku German senses after EN senses with contiguous SortOrder.
	for _, glosses := range deSenses {
		gList := make([]ParsedVocabGloss, 0, len(glosses))
		for _, text := range glosses {
			gList = append(gList, ParsedVocabGloss{
				Locale:    "de",
				Gloss:     text,
				GlossNorm: strings.ToLower(text),
				IsExpl:    false,
				SortOrder: len(gList),
			})
		}
		kept = append(kept, ParsedVocabSense{
			SortOrder: len(kept),
			Glosses:   gList,
		})
	}
	pv.Senses = kept
}

func (s *Service) writeVocabBatch(
	ctx context.Context,
	batch []ParsedVocab,
	kanjiIDByChar map[string]int64,
	stats *SyncResult,
) error {
	if len(batch) == 0 {
		return nil
	}

	extIDs := make([]string, 0, len(batch))
	for _, pv := range batch {
		extIDs = append(extIDs, pv.ExternalID)
	}

	var created, updated, kanjiLinked int
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		existingByExt := make(map[string]int64, len(extIDs))
		for chunk := range slices.Chunk(extIDs, 400) {
			rows, err := q.ListEntrySourcesByExternalIDs(ctx, sqlcgen.ListEntrySourcesByExternalIDsParams{
				SourceKey:   vocabSourceExternalKey,
				ExternalIds: chunk,
			})
			if err != nil {
				return fmt.Errorf("list vocab entry sources: %w", err)
			}
			for _, r := range rows {
				existingByExt[r.ExternalID] = r.EntryID
			}
		}

		existingIDs := make([]int64, 0, len(existingByExt))
		for _, id := range existingByExt {
			existingIDs = append(existingIDs, id)
		}
		transByID := make(map[int64][]sqlcgen.VocabTranslation, len(existingIDs))
		tagsByID := make(map[int64][]sqlcgen.LexiconEntryTag, len(existingIDs))
		for chunk := range slices.Chunk(existingIDs, 400) {
			tRows, err := q.ListVocabTranslationsByVocabIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("list existing vocab translations: %w", err)
			}
			for _, tr := range tRows {
				transByID[tr.VocabID] = append(transByID[tr.VocabID], tr)
			}
			tagRows, err := q.ListEntryTagsByEntryIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("list existing vocab tags: %w", err)
			}
			for _, tg := range tagRows {
				tagsByID[tg.EntryID] = append(tagsByID[tg.EntryID], tg)
			}
		}

		for _, pv := range batch {
			freqSortKey := vocabMaxFreqSortKey
			if pv.FrequencyRank != nil && *pv.FrequencyRank >= 1 {
				freqSortKey = int64(*pv.FrequencyRank)
			}

			vocabID, exists := existingByExt[pv.ExternalID]
			if !exists {
				pubID, err := publicid.New()
				if err != nil {
					return fmt.Errorf("generate vocab public id: %w", err)
				}
				entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
					PublicID: pubID,
					Kind:     lexiconKindVocab,
				})
				if err != nil {
					return fmt.Errorf("create vocab lexicon entry (%s): %w", pv.ExternalID, err)
				}
				vocabID = entry.ID
				if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
					ID:               vocabID,
					DisplayForm:      pv.DisplayForm,
					PrimaryReading:   pv.PrimaryReading,
					IsCommon:         boolToInt64(pv.IsCommon),
					UsuallyKana:      boolToInt64(pv.UsuallyKana),
					FrequencyRank:    nullIntPtr64(pv.FrequencyRank),
					FrequencySortKey: freqSortKey,
					PosMask:          pv.POSMask,
				}); err != nil {
					return fmt.Errorf("create vocab (%s): %w", pv.ExternalID, err)
				}
				if err := q.UpsertLexiconEntrySource(ctx, sqlcgen.UpsertLexiconEntrySourceParams{
					SourceKey:  vocabSourceExternalKey,
					ExternalID: pv.ExternalID,
					EntryID:    vocabID,
				}); err != nil {
					return fmt.Errorf("upsert vocab entry source (%s): %w", pv.ExternalID, err)
				}
				created++
			} else {
				affected, err := q.UpdateSyncedVocab(ctx, sqlcgen.UpdateSyncedVocabParams{
					ID:               vocabID,
					DisplayForm:      pv.DisplayForm,
					PrimaryReading:   pv.PrimaryReading,
					IsCommon:         boolToInt64(pv.IsCommon),
					UsuallyKana:      boolToInt64(pv.UsuallyKana),
					FrequencyRank:    nullIntPtr64(pv.FrequencyRank),
					FrequencySortKey: freqSortKey,
					PosMask:          pv.POSMask,
				})
				if err != nil {
					return fmt.Errorf("update synced vocab (%s): %w", pv.ExternalID, err)
				}
				if affected == 0 {
					return fmt.Errorf("update synced vocab (%s): entry %d not found", pv.ExternalID, vocabID)
				}
				// Replace JMdict-owned structural children cleanly inside this batch tx.
				// Curator vocab_translations, jlpt_level, and non-sync tags remain untouched.
				if _, err := q.DeleteVocabSenses(ctx, vocabID); err != nil {
					return fmt.Errorf("delete vocab senses (%s): %w", pv.ExternalID, err)
				}
				if _, err := q.DeleteVocabReadings(ctx, vocabID); err != nil {
					return fmt.Errorf("delete vocab readings (%s): %w", pv.ExternalID, err)
				}
				if _, err := q.DeleteVocabForms(ctx, vocabID); err != nil {
					return fmt.Errorf("delete vocab forms (%s): %w", pv.ExternalID, err)
				}
				if _, err := q.DeleteVocabKanji(ctx, vocabID); err != nil {
					return fmt.Errorf("delete vocab kanji (%s): %w", pv.ExternalID, err)
				}
				updated++
			}

			formIDByText := make(map[string]int64, len(pv.Forms))
			for _, f := range pv.Forms {
				infoJSON, err := search.EncodeJSONStringArray(f.InfoTags)
				if err != nil {
					return err
				}
				priJSON, err := search.EncodeJSONStringArray(f.PriorityTags)
				if err != nil {
					return err
				}
				row, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
					VocabID:      vocabID,
					Form:         f.Form,
					IsPrimary:    boolToInt64(f.IsPrimary),
					IsCommon:     boolToInt64(f.IsCommon),
					IsSearchOnly: boolToInt64(f.IsSearchOnly),
					InfoTags:     infoJSON,
					PriorityTags: priJSON,
					SortOrder:    int64(f.SortOrder),
				})
				if err != nil {
					return fmt.Errorf("insert vocab form (%s): %w", pv.ExternalID, err)
				}
				formIDByText[f.Form] = row.ID
			}

			readingIDByText := make(map[string]int64, len(pv.Readings))
			for _, r := range pv.Readings {
				infoJSON, err := search.EncodeJSONStringArray(r.InfoTags)
				if err != nil {
					return err
				}
				priJSON, err := search.EncodeJSONStringArray(r.PriorityTags)
				if err != nil {
					return err
				}
				row, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
					VocabID:      vocabID,
					Reading:      r.Reading,
					IsPrimary:    boolToInt64(r.IsPrimary),
					IsCommon:     boolToInt64(r.IsCommon),
					IsSearchOnly: boolToInt64(r.IsSearchOnly),
					NoKanji:      boolToInt64(r.NoKanji),
					InfoTags:     infoJSON,
					PriorityTags: priJSON,
					SortOrder:    int64(r.SortOrder),
				})
				if err != nil {
					return fmt.Errorf("insert vocab reading (%s): %w", pv.ExternalID, err)
				}
				readingIDByText[r.Reading] = row.ID
				for _, formText := range r.AppliesToForms {
					if formID, ok := formIDByText[formText]; ok {
						if err := q.InsertVocabReadingRestriction(ctx, sqlcgen.InsertVocabReadingRestrictionParams{
							VocabID:   vocabID,
							ReadingID: row.ID,
							FormID:    formID,
						}); err != nil {
							return fmt.Errorf("insert vocab reading restriction (%s): %w", pv.ExternalID, err)
						}
					}
				}
			}

			for _, sense := range pv.Senses {
				sRow, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{
					VocabID:   vocabID,
					SortOrder: int64(sense.SortOrder),
				})
				if err != nil {
					return fmt.Errorf("insert vocab sense (%s): %w", pv.ExternalID, err)
				}
				for _, g := range sense.Glosses {
					if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
						SenseID:   sRow.ID,
						Locale:    g.Locale,
						Gloss:     g.Gloss,
						GlossNorm: g.GlossNorm,
						IsExpl:    boolToInt64(g.IsExpl),
						SortOrder: int64(g.SortOrder),
					}); err != nil {
						return fmt.Errorf("insert vocab sense gloss (%s): %w", pv.ExternalID, err)
					}
				}
				for _, t := range sense.Tags {
					if err := q.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{
						SenseID:   sRow.ID,
						TagKind:   t.Kind,
						Code:      t.Code,
						SortOrder: int64(t.SortOrder),
					}); err != nil {
						return fmt.Errorf("insert vocab sense tag (%s): %w", pv.ExternalID, err)
					}
				}
				for _, formText := range sense.AppliesToForms {
					if formID, ok := formIDByText[formText]; ok {
						if err := q.InsertVocabSenseFormRestriction(ctx, sqlcgen.InsertVocabSenseFormRestrictionParams{
							VocabID: vocabID,
							SenseID: sRow.ID,
							FormID:  formID,
						}); err != nil {
							return fmt.Errorf("insert vocab sense form restriction (%s): %w", pv.ExternalID, err)
						}
					}
				}
				for _, readingText := range sense.AppliesToReadings {
					if readingID, ok := readingIDByText[readingText]; ok {
						if err := q.InsertVocabSenseReadingRestriction(ctx, sqlcgen.InsertVocabSenseReadingRestrictionParams{
							VocabID:   vocabID,
							SenseID:   sRow.ID,
							ReadingID: readingID,
						}); err != nil {
							return fmt.Errorf("insert vocab sense reading restriction (%s): %w", pv.ExternalID, err)
						}
					}
				}
			}

			// Link constituent kanji across all non-search-only forms, aggregating in_primary_form = MAX(is_primary).
			links := extractVocabKanjiLinks(pv.Forms, kanjiIDByChar)
			for _, lnk := range links {
				if err := q.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
					VocabID:       vocabID,
					KanjiID:       lnk.kanjiID,
					InPrimaryForm: boolToInt64(lnk.inPrimaryForm),
					SortOrder:     int64(lnk.sortOrder),
				}); err != nil {
					return fmt.Errorf("insert vocab kanji (%s): %w", pv.ExternalID, err)
				}
				kanjiLinked++
			}

			// Skip DeleteVocabFTS on brand-new inserts to avoid secure_delete zeroing & FTS fragmentation.
			if exists {
				if _, err := q.DeleteVocabFTS(ctx, vocabID); err != nil {
					return fmt.Errorf("delete vocab fts (%s): %w", pv.ExternalID, err)
				}
			}
			ftsParams := buildVocabFTSParamsFromParsed(vocabID, pv, transByID[vocabID], tagsByID[vocabID])
			if err := q.InsertVocabFTS(ctx, ftsParams); err != nil {
				return fmt.Errorf("insert vocab fts (%s): %w", pv.ExternalID, err)
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("sync vocab batch: %w", err)
	}

	stats.VocabCreated += created
	stats.VocabUpdated += updated
	stats.VocabKanjiLinked += kanjiLinked
	return nil
}

type vocabKanjiLink struct {
	kanjiID       int64
	inPrimaryForm bool
	sortOrder     int
}

func extractVocabKanjiLinks(forms []ParsedVocabForm, kanjiIDByChar map[string]int64) []vocabKanjiLink {
	if len(kanjiIDByChar) == 0 {
		return nil
	}
	idxByKanjiID := make(map[int64]int)
	var out []vocabKanjiLink
	for _, f := range forms {
		if f.IsSearchOnly {
			continue
		}
		for _, r := range f.Form {
			kID, ok := kanjiIDByChar[string(r)]
			if !ok {
				continue
			}
			if idx, seen := idxByKanjiID[kID]; seen {
				if f.IsPrimary {
					out[idx].inPrimaryForm = true
				}
				continue
			}
			idxByKanjiID[kID] = len(out)
			out = append(out, vocabKanjiLink{
				kanjiID:       kID,
				inPrimaryForm: f.IsPrimary,
				sortOrder:     len(out),
			})
		}
	}
	return out
}

func buildVocabFTSParamsFromParsed(
	vocabID int64,
	pv ParsedVocab,
	translations []sqlcgen.VocabTranslation,
	tags []sqlcgen.LexiconEntryTag,
) sqlcgen.InsertVocabFTSParams {
	var (
		forms            []string
		formsChars       []string
		searchForms      []string
		readingsKana     []string
		readingsRomaji   []string
		glossesPrimary   []string
		glossesSecondary []string
		mnemonics        []string
		usageNotes       []string
		tagTokens        []string
	)

	for _, f := range pv.Forms {
		if f.IsSearchOnly {
			searchForms = append(searchForms, f.Form)
			formsChars = append(formsChars, search.SegmentCharsForFTS(f.Form))
		} else {
			forms = append(forms, f.Form)
			formsChars = append(formsChars, search.SegmentCharsForFTS(f.Form))
		}
	}
	if len(forms) == 0 && pv.DisplayForm != "" {
		forms = append(forms, pv.DisplayForm)
		formsChars = append(formsChars, search.SegmentCharsForFTS(pv.DisplayForm))
	}

	for _, r := range pv.Readings {
		if r.IsSearchOnly {
			searchForms = append(searchForms, r.Reading)
		} else {
			readingsKana = append(readingsKana, r.Reading)
			hira := search.KatakanaToHiragana(r.Reading)
			if hira != r.Reading {
				readingsKana = append(readingsKana, hira)
			}
			readingsRomaji = append(readingsRomaji, search.KanaToRomaji(r.Reading)...)
		}
	}

	minSenseByLoc := make(map[string]int, 4)
	for _, sense := range pv.Senses {
		for _, g := range sense.Glosses {
			if cur, ok := minSenseByLoc[g.Locale]; !ok || sense.SortOrder < cur {
				minSenseByLoc[g.Locale] = sense.SortOrder
			}
		}
	}
	for _, sense := range pv.Senses {
		for _, g := range sense.Glosses {
			if sense.SortOrder == minSenseByLoc[g.Locale] {
				glossesPrimary = append(glossesPrimary, g.Gloss)
			} else {
				glossesSecondary = append(glossesSecondary, g.Gloss)
			}
		}
	}

	for _, tr := range translations {
		if tr.MeaningMnemonic != "" {
			mnemonics = append(mnemonics, tr.MeaningMnemonic)
		}
		if tr.ReadingMnemonic != "" {
			mnemonics = append(mnemonics, tr.ReadingMnemonic)
		}
		if tr.UsageNote != "" {
			usageNotes = append(usageNotes, tr.UsageNote)
		}
	}

	for _, tg := range tags {
		tagTokens = append(tagTokens, tg.Key)
		if tg.Value != "" {
			tagTokens = append(tagTokens, tg.Value, tg.Key+":"+tg.Value)
		}
	}

	return sqlcgen.InsertVocabFTSParams{
		Rowid:            vocabID,
		Forms:            strings.Join(search.DedupeStrings(forms), " "),
		FormsChars:       strings.Join(search.DedupeStrings(formsChars), " "),
		SearchForms:      strings.Join(search.DedupeStrings(searchForms), " "),
		ReadingsKana:     strings.Join(search.DedupeStrings(readingsKana), " "),
		ReadingsRomaji:   strings.Join(search.DedupeStrings(readingsRomaji), " "),
		GlossesPrimary:   strings.Join(search.DedupeStrings(glossesPrimary), " "),
		GlossesSecondary: strings.Join(search.DedupeStrings(glossesSecondary), " "),
		Mnemonics:        strings.Join(search.DedupeStrings(mnemonics), " "),
		UsageNotes:       strings.Join(search.DedupeStrings(usageNotes), " "),
		Tags:             strings.Join(search.DedupeStrings(tagTokens), " "),
	}
}
