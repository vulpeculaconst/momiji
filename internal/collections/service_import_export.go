package collections

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const exportSQLChunkSize = 400

type exportNodeRaw struct {
	node           sqlcgen.ListCollectionSubtreeRow
	items          []sqlcgen.ListCollectionItemsForCloneRow
	translations   []sqlcgen.CollectionItemOverlayTranslation
	synonyms       []sqlcgen.CollectionItemOverlaySynonym
	readingRules   []sqlcgen.CollectionItemOverlayReadingRule
	customReadings []sqlcgen.CollectionItemOverlayCustomReading
	meaningRules   []sqlcgen.CollectionItemOverlayMeaningRule
}

// Export builds a portable momiji.deck.v1 snapshot of collectionID and its entire descendant
// subtree, preserving item ordering, depth-1 parent attachments, enabled-locale overlays, and
// effective root locales.
func (s *Service) Export(ctx context.Context, actor authz.Principal, collectionID string, includeNotes bool) (DeckExport, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return DeckExport{}, err
	}
	if !publicid.IsValid(collectionID) {
		return DeckExport{}, ErrInvalidID
	}

	var (
		exported   DeckExport
		deckCount  int
		totalItems int
	)

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanCloneCollection(actor, res.access); err != nil {
			return err
		}

		nodes, err := q.ListCollectionSubtree(ctx, res.target.ID)
		if err != nil {
			return fmt.Errorf("collections: list subtree for export: %w", err)
		}
		if len(nodes) == 0 {
			return authz.ErrNotFound
		}

		deckCount = len(nodes)
		rawByID := make(map[int64]*exportNodeRaw, len(nodes))
		childrenByParent := make(map[int64][]sqlcgen.ListCollectionSubtreeRow, len(nodes))
		seenEntryIDs := make(map[int64]struct{})
		allEntryIDs := make([]int64, 0)

		for i, n := range nodes {
			items, err := q.ListCollectionItemsForClone(ctx, n.ID)
			if err != nil {
				return fmt.Errorf("collections: list items for export: %w", err)
			}

			raw := &exportNodeRaw{
				node:  n,
				items: items,
			}
			if len(items) > 0 {
				raw.translations, err = q.ListCollectionItemOverlayTranslationsByCollectionID(ctx, n.ID)
				if err != nil {
					return fmt.Errorf("collections: list overlay translations for export: %w", err)
				}
				raw.synonyms, err = q.ListCollectionItemOverlaySynonymsByCollectionID(ctx, n.ID)
				if err != nil {
					return fmt.Errorf("collections: list overlay synonyms for export: %w", err)
				}
				raw.readingRules, err = q.ListCollectionItemOverlayReadingRulesByCollectionID(ctx, n.ID)
				if err != nil {
					return fmt.Errorf("collections: list overlay reading rules for export: %w", err)
				}
				raw.customReadings, err = q.ListCollectionItemOverlayCustomReadingsByCollectionID(ctx, n.ID)
				if err != nil {
					return fmt.Errorf("collections: list overlay custom readings for export: %w", err)
				}
				raw.meaningRules, err = q.ListCollectionItemOverlayMeaningRulesByCollectionID(ctx, n.ID)
				if err != nil {
					return fmt.Errorf("collections: list overlay meaning rules for export: %w", err)
				}

				totalItems += len(items)
				for _, it := range items {
					if _, exists := seenEntryIDs[it.EntryID]; !exists {
						seenEntryIDs[it.EntryID] = struct{}{}
						allEntryIDs = append(allEntryIDs, it.EntryID)
					}
				}
			}

			rawByID[n.ID] = raw
			if i > 0 && n.ParentCollectionID.Valid {
				childrenByParent[n.ParentCollectionID.Int64] = append(childrenByParent[n.ParentCollectionID.Int64], n)
			}
		}

		for parentID := range childrenByParent {
			slices.SortFunc(childrenByParent[parentID], func(a, b sqlcgen.ListCollectionSubtreeRow) int {
				if c := cmp.Compare(a.SortOrder.Int64, b.SortOrder.Int64); c != 0 {
					return c
				}
				return cmp.Compare(a.PublicID, b.PublicID)
			})
		}

		summaryByID, sourcesByEntryID, err := loadExportEntryRefs(ctx, q, allEntryIDs)
		if err != nil {
			return err
		}

		enabledLocales := slices.Clone(res.effective.EnabledLocales)
		rootID := nodes[0].ID

		var buildNode func(nodeID int64) (DeckExportNode, error)
		buildNode = func(nodeID int64) (DeckExportNode, error) {
			raw := rawByID[nodeID]
			n := raw.node

			descDoc, err := richtext.ParseStored(n.Description)
			if err != nil {
				return DeckExportNode{}, fmt.Errorf("collections: parse exported description: %w", err)
			}

			items, err := buildExportNodeItems(raw, summaryByID, sourcesByEntryID, enabledLocales, includeNotes)
			if err != nil {
				return DeckExportNode{}, err
			}

			childRows := childrenByParent[nodeID]
			children := make([]DeckExportNode, 0, len(childRows))
			for _, ch := range childRows {
				childNode, err := buildNode(ch.ID)
				if err != nil {
					return DeckExportNode{}, err
				}
				children = append(children, childNode)
			}

			return DeckExportNode{
				Title:       n.Title,
				Description: descDoc,
				Settings:    buildExportNodeSettings(n, nodeID == rootID, res.effective),
				Items:       items,
				Children:    children,
			}, nil
		}

		rootNode, err := buildNode(rootID)
		if err != nil {
			return err
		}

		exported = DeckExport{
			Format:     DeckExportFormatV1,
			ExportedAt: s.nowFn().UTC(),
			Deck:       rootNode,
		}
		return nil
	})
	if err != nil {
		return DeckExport{}, err
	}

	s.logger.DebugContext(ctx, "collection exported",
		slog.String("collection_id", collectionID),
		slog.Int("deck_count", deckCount),
		slog.Int("item_count", totalItems),
	)
	return exported, nil
}

func loadExportEntryRefs(
	ctx context.Context,
	q *sqlcgen.Queries,
	entryIDs []int64,
) (map[int64]sqlcgen.ListLexiconEntrySummariesByIDsRow, map[int64]map[string]string, error) {
	summaryByID := make(map[int64]sqlcgen.ListLexiconEntrySummariesByIDsRow, len(entryIDs))
	sourcesByEntryID := make(map[int64]map[string]string)
	if len(entryIDs) == 0 {
		return summaryByID, sourcesByEntryID, nil
	}

	for chunk := range slices.Chunk(entryIDs, exportSQLChunkSize) {
		rows, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: list lexicon entry summaries for export: %w", err)
		}
		for _, row := range rows {
			summaryByID[row.ID] = row
		}

		sources, err := q.ListEntrySourcesByEntryIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: list lexicon entry sources for export: %w", err)
		}
		for _, src := range sources {
			m := sourcesByEntryID[src.EntryID]
			if m == nil {
				m = make(map[string]string)
				sourcesByEntryID[src.EntryID] = m
			}
			if _, exists := m[src.SourceKey]; !exists {
				m[src.SourceKey] = src.ExternalID
			}
		}
	}

	return summaryByID, sourcesByEntryID, nil
}

func buildExportEntryRef(row sqlcgen.ListLexiconEntrySummariesByIDsRow, sources map[string]string) DeckExportEntryRef {
	kind := EntryKind(row.Kind)
	ref := DeckExportEntryRef{
		Kind: kind,
	}
	if len(sources) > 0 {
		ref.Sources = maps.Clone(sources)
	}
	switch kind {
	case EntryKindRadical:
		if row.RadicalSlug.Valid {
			ref.Slug = row.RadicalSlug.String
		}
		if row.RadicalCharacter.Valid {
			ref.Character = row.RadicalCharacter.String
		}
	case EntryKindKanji:
		if row.KanjiCharacter.Valid {
			ref.Character = row.KanjiCharacter.String
		}
	case EntryKindVocab:
		if row.VocabDisplayForm.Valid {
			ref.DisplayForm = row.VocabDisplayForm.String
		}
		if row.VocabPrimaryReading.Valid {
			ref.PrimaryReading = row.VocabPrimaryReading.String
		}
	}
	return ref
}

func buildExportNodeSettings(
	n sqlcgen.ListCollectionSubtreeRow,
	isExportRoot bool,
	effective EffectiveCollectionSettings,
) *CollectionSettings {
	if isExportRoot {
		primary := effective.PrimaryLocale
		settings := &CollectionSettings{
			EnabledLocales: slices.Clone(effective.EnabledLocales),
			PrimaryLocale:  &primary,
		}
		if !n.ParentCollectionID.Valid {
			inc := effective.DefaultIncludeComponents
			skip := effective.DefaultSkipEarlierItems
			settings.DefaultIncludeComponents = &inc
			settings.DefaultSkipEarlierItems = &skip
		} else {
			if n.DefaultIncludeComponents.Valid {
				inc := IncludeComponentsMode(n.DefaultIncludeComponents.String)
				settings.DefaultIncludeComponents = &inc
			}
			settings.DefaultSkipEarlierItems = nullBoolPtr(n.DefaultSkipEarlierItems)
		}
		return settings
	}

	if !n.DefaultIncludeComponents.Valid && !n.DefaultSkipEarlierItems.Valid {
		return nil
	}
	settings := &CollectionSettings{
		DefaultSkipEarlierItems: nullBoolPtr(n.DefaultSkipEarlierItems),
	}
	if n.DefaultIncludeComponents.Valid {
		inc := IncludeComponentsMode(n.DefaultIncludeComponents.String)
		settings.DefaultIncludeComponents = &inc
	}
	return settings
}

func buildExportNodeItems(
	raw *exportNodeRaw,
	summaryByID map[int64]sqlcgen.ListLexiconEntrySummariesByIDsRow,
	sourcesByEntryID map[int64]map[string]string,
	enabledLocales []string,
	includeNotes bool,
) ([]DeckExportItem, error) {
	if len(raw.items) == 0 {
		return make([]DeckExportItem, 0), nil
	}

	enabledSet := make(map[string]bool, len(enabledLocales))
	for _, loc := range enabledLocales {
		enabledSet[loc] = true
	}
	includeLocale := func(loc string) bool {
		return len(enabledSet) == 0 || enabledSet[loc]
	}

	trByEntry := make(map[int64][]sqlcgen.CollectionItemOverlayTranslation)
	for _, tr := range raw.translations {
		if includeLocale(tr.Locale) {
			trByEntry[tr.EntryID] = append(trByEntry[tr.EntryID], tr)
		}
	}
	synByEntry := make(map[int64][]sqlcgen.CollectionItemOverlaySynonym)
	for _, syn := range raw.synonyms {
		if includeLocale(syn.Locale) {
			synByEntry[syn.EntryID] = append(synByEntry[syn.EntryID], syn)
		}
	}
	rrByEntry := make(map[int64][]sqlcgen.CollectionItemOverlayReadingRule)
	for _, rr := range raw.readingRules {
		rrByEntry[rr.EntryID] = append(rrByEntry[rr.EntryID], rr)
	}
	crByEntry := make(map[int64][]sqlcgen.CollectionItemOverlayCustomReading)
	for _, cr := range raw.customReadings {
		crByEntry[cr.EntryID] = append(crByEntry[cr.EntryID], cr)
	}
	mrByEntry := make(map[int64][]sqlcgen.CollectionItemOverlayMeaningRule)
	for _, mr := range raw.meaningRules {
		if includeLocale(mr.Locale) {
			mrByEntry[mr.EntryID] = append(mrByEntry[mr.EntryID], mr)
		}
	}

	buildOverlay := func(it sqlcgen.ListCollectionItemsForCloneRow) (*entryoverlay.DeckOverlay, error) {
		var noteDoc *richtext.Document
		if includeNotes {
			var err error
			noteDoc, err = richtext.ParseStored(it.Note)
			if err != nil {
				return nil, fmt.Errorf("collections: parse exported item note: %w", err)
			}
		}

		rrRows := rrByEntry[it.EntryID]
		readingRules := make([]entryoverlay.ReadingKey, 0, len(rrRows))
		for _, rr := range rrRows {
			readingRules = append(readingRules, entryoverlay.ReadingKey{
				ReadingType: entryoverlay.ReadingType(rr.ReadingType),
				Reading:     rr.Reading,
				Okurigana:   rr.Okurigana,
			})
		}

		crRows := crByEntry[it.EntryID]
		customReadings := make([]entryoverlay.CustomReading, 0, len(crRows))
		for _, cr := range crRows {
			customReadings = append(customReadings, entryoverlay.CustomReading{
				ReadingType: entryoverlay.ReadingType(cr.ReadingType),
				Reading:     cr.Reading,
				Okurigana:   cr.Okurigana,
				IsPrimary:   cr.IsPrimary != 0,
				SortOrder:   int(cr.SortOrder),
			})
		}

		translations := make(map[string]entryoverlay.DeckLocaleOverlay)
		getOrInit := func(loc string) entryoverlay.DeckLocaleOverlay {
			if tr, ok := translations[loc]; ok {
				return tr
			}
			return entryoverlay.DeckLocaleOverlay{
				MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
			}
		}

		for _, trRow := range trByEntry[it.EntryID] {
			mm, err := richtext.ParseStored(trRow.MeaningMnemonic)
			if err != nil {
				return nil, fmt.Errorf("collections: parse exported meaning mnemonic: %w", err)
			}
			rm, err := richtext.ParseStored(trRow.ReadingMnemonic)
			if err != nil {
				return nil, fmt.Errorf("collections: parse exported reading mnemonic: %w", err)
			}
			tr := getOrInit(trRow.Locale)
			tr.MeaningSelectionMode = entryoverlay.SelectionMode(trRow.MeaningSelectionMode)
			tr.MeaningMnemonic = mm
			tr.ReadingMnemonic = rm
			translations[trRow.Locale] = tr
		}
		for _, synRow := range synByEntry[it.EntryID] {
			tr := getOrInit(synRow.Locale)
			tr.Synonyms = append(tr.Synonyms, synRow.Synonym)
			translations[synRow.Locale] = tr
		}
		for _, mrRow := range mrByEntry[it.EntryID] {
			tr := getOrInit(mrRow.Locale)
			tr.MeaningRules = append(tr.MeaningRules, mrRow.MeaningNorm)
			translations[mrRow.Locale] = tr
		}
		for loc, tr := range translations {
			if tr.IsEmpty() {
				delete(translations, loc)
			}
		}
		if len(translations) == 0 {
			translations = nil
		}

		ov := entryoverlay.DeckOverlay{
			ReadingSelectionMode: entryoverlay.SelectionMode(it.ReadingSelectionMode),
			ReadingRules:         readingRules,
			CustomReadings:       customReadings,
			Note:                 noteDoc,
			Translations:         translations,
		}
		if ov.IsEmpty(enabledLocales...) {
			return nil, nil
		}
		return &ov, nil
	}

	topIDs := make(map[int64]bool, len(raw.items))
	for _, it := range raw.items {
		if !it.ParentEntryID.Valid {
			topIDs[it.EntryID] = true
		}
	}

	topItems := make([]DeckExportItem, 0, len(topIDs))
	topIndexByEntryID := make(map[int64]int, len(topIDs))
	refsByEntryID := make(map[int64]DeckExportEntryRef, len(raw.items))
	overlaysByEntryID := make(map[int64]*entryoverlay.DeckOverlay, len(raw.items))

	for _, it := range raw.items {
		summary, ok := summaryByID[it.EntryID]
		if !ok {
			return nil, fmt.Errorf("collections: missing lexicon entry %d during export", it.EntryID)
		}
		ref := buildExportEntryRef(summary, sourcesByEntryID[it.EntryID])
		ov, err := buildOverlay(it)
		if err != nil {
			return nil, err
		}
		refsByEntryID[it.EntryID] = ref
		overlaysByEntryID[it.EntryID] = ov

		if !it.ParentEntryID.Valid || !topIDs[it.ParentEntryID.Int64] {
			topIndexByEntryID[it.EntryID] = len(topItems)
			topItems = append(topItems, DeckExportItem{
				Entry:   ref,
				Overlay: ov,
			})
		}
	}

	for _, it := range raw.items {
		if !it.ParentEntryID.Valid || !topIDs[it.ParentEntryID.Int64] {
			continue
		}
		parentIdx := topIndexByEntryID[it.ParentEntryID.Int64]
		topItems[parentIdx].AttachedItems = append(topItems[parentIdx].AttachedItems, DeckExportAttachedItem{
			Role:    ParentRole(it.ParentRole.String),
			Entry:   refsByEntryID[it.EntryID],
			Overlay: overlaysByEntryID[it.EntryID],
		})
	}

	return topItems, nil
}
