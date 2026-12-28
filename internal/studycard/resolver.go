package studycard

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

type ResolvedCollectionContext struct {
	TargetID       int64
	TargetPublicID string
	TargetTitle    string
	PrimaryLocale  string
	EnabledLocales []string
}

type ColEntryKey struct {
	CollectionID int64
	EntryID      int64
}

type CollectionNodeInfo struct {
	ID       int64
	PublicID string
	Title    string
	DFSIndex int
}

type RadicalBundle struct {
	Row          sqlcgen.ListRadicalsByIDsRow
	Translations []sqlcgen.RadicalTranslation
	Positions    []sqlcgen.RadicalPosition
	OriginKanji  *sqlcgen.ListRadicalOriginKanjiByRadicalIDsRow
}

type KanjiBundle struct {
	Row          sqlcgen.ListKanjiByIDsRow
	Readings     []sqlcgen.KanjiReading
	Meanings     []sqlcgen.KanjiMeaning
	Translations []sqlcgen.KanjiTranslation
	Components   []sqlcgen.ListKanjiComponentsResolvedByKanjiIDsRow
	Strokes      []string
}

type VocabBundle struct {
	Row          sqlcgen.ListVocabByIDsRow
	Readings     []sqlcgen.VocabReading
	Senses       []sqlcgen.VocabSense
	Glosses      []sqlcgen.ListVocabSenseGlossesByVocabIDsRow
	Tags         []sqlcgen.ListVocabSenseTagsByVocabIDsRow
	Translations []sqlcgen.VocabTranslation
	Kanji        []sqlcgen.ListVocabKanjiResolvedByVocabIDsRow
	Furigana     []sqlcgen.VocabFurigana
}

type DeckOverlayBundle struct {
	Translations   map[string]sqlcgen.ListCollectionItemOverlayTranslationsByCollectionIDsRow
	Synonyms       map[string][]sqlcgen.ListCollectionItemOverlaySynonymsByCollectionIDsRow
	ReadingRules   []sqlcgen.ListCollectionItemOverlayReadingRulesByCollectionIDsRow
	CustomReadings []sqlcgen.ListCollectionItemOverlayCustomReadingsByCollectionIDsRow
	MeaningRules   map[string][]string
}

// ResolveAccessibleCollection verifies that actor can view the collection identified by publicID
// and resolves its root locale settings. It returns authz.ErrNotFound when the collection or its
// ancestor chain cannot be found.
func ResolveAccessibleCollection(ctx context.Context, q *sqlcgen.Queries, actor authz.Principal, publicID string) (ResolvedCollectionContext, error) {
	target, err := q.GetCollectionByPublicID(ctx, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ResolvedCollectionContext{}, authz.ErrNotFound
		}
		return ResolvedCollectionContext{}, fmt.Errorf("studycard: get collection: %w", err)
	}

	var (
		rootID        int64
		primaryLocale string
		parentNodePtr *authz.CollectionNode
	)

	if !target.ParentCollectionID.Valid {
		rootID = target.ID
		primaryLocale = target.PrimaryLocale.String
	} else {
		ancestors, err := q.ListCollectionAncestors(ctx, target.ID)
		if err != nil {
			return ResolvedCollectionContext{}, fmt.Errorf("studycard: list collection ancestors: %w", err)
		}
		if len(ancestors) == 0 {
			return ResolvedCollectionContext{}, authz.ErrNotFound
		}
		rootAnc := ancestors[len(ancestors)-1]
		if rootAnc.ParentCollectionID.Valid {
			return ResolvedCollectionContext{}, authz.ErrNotFound
		}
		rootRow, err := q.GetCollectionByID(ctx, rootAnc.ID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ResolvedCollectionContext{}, authz.ErrNotFound
			}
			return ResolvedCollectionContext{}, fmt.Errorf("studycard: get root collection: %w", err)
		}
		if rootRow.ParentCollectionID.Valid {
			return ResolvedCollectionContext{}, authz.ErrNotFound
		}
		rootID = rootRow.ID
		primaryLocale = rootRow.PrimaryLocale.String
		rootOwnerUID, err := db.NewUserID(rootRow.OwnerUserID)
		if err != nil {
			return ResolvedCollectionContext{}, fmt.Errorf("studycard: invalid root owner user id: %w", err)
		}
		parentNode := authz.CollectionNode{
			OwnerUserID: rootOwnerUID,
			Kind:        authz.CollectionKindCourse,
			Visibility:  authz.CollectionVisibility(rootRow.Visibility.String),
		}
		parentNodePtr = &parentNode
	}

	memberRole := authz.CollectionRoleNone
	if actor.UserID.Valid() {
		roleStr, err := q.GetCollectionMemberRole(ctx, sqlcgen.GetCollectionMemberRoleParams{
			CollectionID: rootID,
			UserID:       actor.UserID.Int64(),
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return ResolvedCollectionContext{}, fmt.Errorf("studycard: get collection member role: %w", err)
		}
		if err == nil {
			memberRole = authz.CollectionMemberRole(roleStr)
		}
	}

	var targetParentID *int64
	if target.ParentCollectionID.Valid {
		pid := target.ParentCollectionID.Int64
		targetParentID = &pid
	}
	targetOwnerUID, err := db.NewUserID(target.OwnerUserID)
	if err != nil {
		return ResolvedCollectionContext{}, fmt.Errorf("studycard: invalid collection owner user id: %w", err)
	}
	targetNode := authz.CollectionNode{
		OwnerUserID:        targetOwnerUID,
		Kind:               authz.CollectionKindDeck,
		Visibility:         authz.CollectionVisibility(target.Visibility.String),
		ParentCollectionID: targetParentID,
	}
	access := authz.ResolveEffectiveRoot(targetNode, parentNodePtr, memberRole)
	if err := authz.CanViewCollection(actor, access); err != nil {
		return ResolvedCollectionContext{}, err
	}

	locales, err := q.ListCollectionLocales(ctx, rootID)
	if err != nil {
		return ResolvedCollectionContext{}, fmt.Errorf("studycard: list collection locales: %w", err)
	}
	if primaryLocale == "" {
		primaryLocale = "en"
	}
	if len(locales) == 0 {
		locales = []string{primaryLocale}
	}

	return ResolvedCollectionContext{
		TargetID:       target.ID,
		TargetPublicID: target.PublicID,
		TargetTitle:    target.Title,
		PrimaryLocale:  primaryLocale,
		EnabledLocales: locales,
	}, nil
}

// CollectOrderedCollections returns either the single target node or the full subtree in
// deterministic DFS pre-order (ListCollectionSubtree itself returns BFS order).
func CollectOrderedCollections(
	ctx context.Context,
	q *sqlcgen.Queries,
	colCtx ResolvedCollectionContext,
	includeSubcollections bool,
) ([]CollectionNodeInfo, error) {
	if !includeSubcollections {
		return []CollectionNodeInfo{
			{
				ID:       colCtx.TargetID,
				PublicID: colCtx.TargetPublicID,
				Title:    colCtx.TargetTitle,
				DFSIndex: 0,
			},
		}, nil
	}

	rows, err := q.ListCollectionSubtree(ctx, colCtx.TargetID)
	if err != nil {
		return nil, fmt.Errorf("studycard: list collection subtree: %w", err)
	}
	if len(rows) == 0 {
		return []CollectionNodeInfo{
			{
				ID:       colCtx.TargetID,
				PublicID: colCtx.TargetPublicID,
				Title:    colCtx.TargetTitle,
				DFSIndex: 0,
			},
		}, nil
	}

	byID := make(map[int64]sqlcgen.ListCollectionSubtreeRow, len(rows))
	children := make(map[int64][]sqlcgen.ListCollectionSubtreeRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
		if row.ID != colCtx.TargetID && row.ParentCollectionID.Valid {
			pid := row.ParentCollectionID.Int64
			children[pid] = append(children[pid], row)
		}
	}
	for pid := range children {
		slices.SortFunc(children[pid], func(a, b sqlcgen.ListCollectionSubtreeRow) int {
			if c := cmp.Compare(a.SortOrder.Int64, b.SortOrder.Int64); c != 0 {
				return c
			}
			return cmp.Compare(a.PublicID, b.PublicID)
		})
	}

	ordered := make([]CollectionNodeInfo, 0, len(rows))
	visited := make(map[int64]bool, len(rows))
	var walk func(id int64)
	walk = func(id int64) {
		if visited[id] {
			return
		}
		visited[id] = true
		node, ok := byID[id]
		if !ok {
			return
		}
		ordered = append(ordered, CollectionNodeInfo{
			ID:       node.ID,
			PublicID: node.PublicID,
			Title:    node.Title,
			DFSIndex: len(ordered),
		})
		for _, child := range children[id] {
			walk(child.ID)
		}
	}
	walk(colCtx.TargetID)
	return ordered, nil
}

// GroupCollectionItemsParentFirst performs a defensive per-collection grouping pass so
// each top-level parent kanji emits its attached component children first (in sort_order),
// then the parent kanji itself, then its attached vocab children (in sort_order):
// Radical/Component -> Kanji -> Vocab.
// Orphan children whose parent is absent from the same collection stay at their original slot.
func GroupCollectionItemsParentFirst(rows []sqlcgen.ListCollectionItemsByCollectionIDsRow) []sqlcgen.ListCollectionItemsByCollectionIDsRow {
	if len(rows) <= 1 {
		return rows
	}
	out := make([]sqlcgen.ListCollectionItemsByCollectionIDsRow, 0, len(rows))
	for start := 0; start < len(rows); {
		colID := rows[start].CollectionID
		end := start + 1
		for end < len(rows) && rows[end].CollectionID == colID {
			end++
		}
		group := rows[start:end]
		present := make(map[int64]bool, len(group))
		for _, r := range group {
			present[r.EntryID] = true
		}
		componentsByParent := make(map[int64][]sqlcgen.ListCollectionItemsByCollectionIDsRow)
		vocabByParent := make(map[int64][]sqlcgen.ListCollectionItemsByCollectionIDsRow)
		isAttached := make(map[int64]bool)
		for _, r := range group {
			if r.ParentEntryID.Valid && r.ParentEntryID.Int64 != r.EntryID && present[r.ParentEntryID.Int64] {
				pid := r.ParentEntryID.Int64
				if r.ParentRole.Valid && r.ParentRole.String == "component" {
					componentsByParent[pid] = append(componentsByParent[pid], r)
				} else {
					vocabByParent[pid] = append(vocabByParent[pid], r)
				}
				isAttached[r.EntryID] = true
			}
		}
		for _, r := range group {
			if isAttached[r.EntryID] {
				continue
			}
			if comps := componentsByParent[r.EntryID]; len(comps) > 0 {
				out = append(out, comps...)
			}
			out = append(out, r)
			if vocabs := vocabByParent[r.EntryID]; len(vocabs) > 0 {
				out = append(out, vocabs...)
			}
		}
		start = end
	}
	return out
}

func LoadRadicalBundles(ctx context.Context, q *sqlcgen.Queries, radicalIDs []int64, activeLocale string) (map[int64]*RadicalBundle, error) {
	bundles := make(map[int64]*RadicalBundle, len(radicalIDs))
	for chunk := range slices.Chunk(radicalIDs, SQLBatchChunkSize) {
		radRows, err := q.ListRadicalsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list radicals: %w", err)
		}
		for _, r := range radRows {
			bundles[r.ID] = &RadicalBundle{Row: r}
		}
		translations, err := q.ListRadicalTranslationsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list radical translations: %w", err)
		}
		for _, tr := range translations {
			if b, ok := bundles[tr.RadicalID]; ok {
				b.Translations = append(b.Translations, tr)
			}
		}
		positions, err := q.ListRadicalPositionsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list radical positions: %w", err)
		}
		for _, pos := range positions {
			if b, ok := bundles[pos.RadicalID]; ok {
				b.Positions = append(b.Positions, pos)
			}
		}
		origins, err := q.ListRadicalOriginKanjiByRadicalIDs(ctx, sqlcgen.ListRadicalOriginKanjiByRadicalIDsParams{
			ActiveLocale: activeLocale,
			RadicalIds:   chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("studycard: list radical origin kanji: %w", err)
		}
		for _, orig := range origins {
			if b, ok := bundles[orig.RadicalID]; ok {
				origCopy := orig
				b.OriginKanji = &origCopy
			}
		}
	}
	return bundles, nil
}

func BuildCanonicalRadicalMeanings(rows []sqlcgen.RadicalTranslation) []entryoverlay.CanonicalMeaning {
	meanings := make([]entryoverlay.CanonicalMeaning, 0, len(rows))
	for i, tr := range rows {
		if tr.Name == "" {
			continue
		}
		meanings = append(meanings, entryoverlay.CanonicalMeaning{
			Locale:    tr.Locale,
			Meaning:   tr.Name,
			IsPrimary: true,
			SortOrder: i,
		})
	}
	return meanings
}

func BuildCanonicalRadicalEntry(rb *RadicalBundle) (entryoverlay.CanonicalEntry, error) {
	mmByLoc := make(map[string]*richtext.Document, len(rb.Translations))
	for _, tr := range rb.Translations {
		mm, err := richtext.ParseStored(tr.Mnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("studycard: parse radical mnemonic: %w", err)
		}
		if mm != nil {
			mmByLoc[tr.Locale] = mm
		}
	}
	return entryoverlay.CanonicalEntry{
		Kind:             entryoverlay.EntryKindRadical,
		Meanings:         BuildCanonicalRadicalMeanings(rb.Translations),
		MeaningMnemonics: mmByLoc,
	}, nil
}

func LoadKanjiBundles(ctx context.Context, q *sqlcgen.Queries, kanjiIDs []int64, includeStrokes bool) (map[int64]*KanjiBundle, error) {
	bundles := make(map[int64]*KanjiBundle, len(kanjiIDs))
	for chunk := range slices.Chunk(kanjiIDs, SQLBatchChunkSize) {
		kanjiRows, err := q.ListKanjiByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list kanji: %w", err)
		}
		for _, r := range kanjiRows {
			bundles[r.ID] = &KanjiBundle{Row: r}
		}
		readings, err := q.ListKanjiReadingsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list kanji readings: %w", err)
		}
		for _, r := range readings {
			if b, ok := bundles[r.KanjiID]; ok {
				b.Readings = append(b.Readings, r)
			}
		}
		meanings, err := q.ListKanjiMeaningsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list kanji meanings: %w", err)
		}
		for _, m := range meanings {
			if b, ok := bundles[m.KanjiID]; ok {
				b.Meanings = append(b.Meanings, m)
			}
		}
		translations, err := q.ListKanjiTranslationsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list kanji translations: %w", err)
		}
		for _, tr := range translations {
			if b, ok := bundles[tr.KanjiID]; ok {
				b.Translations = append(b.Translations, tr)
			}
		}
		components, err := q.ListKanjiComponentsResolvedByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list kanji components: %w", err)
		}
		for _, c := range components {
			if b, ok := bundles[c.KanjiID]; ok {
				b.Components = append(b.Components, c)
			}
		}
		if includeStrokes {
			strokes, err := q.ListKanjiStrokesByKanjiIDs(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("studycard: list kanji strokes: %w", err)
			}
			for _, st := range strokes {
				if b, ok := bundles[st.KanjiID]; ok {
					b.Strokes = append(b.Strokes, st.SvgPath)
				}
			}
		}
	}
	return bundles, nil
}

func BuildCanonicalKanjiMeanings(rows []sqlcgen.KanjiMeaning) []entryoverlay.CanonicalMeaning {
	meanings := make([]entryoverlay.CanonicalMeaning, 0, len(rows))
	for _, m := range rows {
		meanings = append(meanings, entryoverlay.CanonicalMeaning{
			Locale:    m.Locale,
			Meaning:   m.Meaning,
			IsPrimary: m.IsPrimary != 0,
			SortOrder: int(m.SortOrder),
		})
	}
	return meanings
}

func BuildCanonicalKanjiEntry(kb *KanjiBundle) (entryoverlay.CanonicalEntry, error) {
	readings := make([]entryoverlay.CanonicalReading, 0, len(kb.Readings))
	for _, r := range kb.Readings {
		readings = append(readings, entryoverlay.CanonicalReading{
			ReadingType: entryoverlay.ReadingType(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
			IsPrimary:   r.IsPrimary != 0,
			IsJoyo:      r.IsJoyo != 0,
			SortOrder:   int(r.SortOrder),
		})
	}
	meaningMnemonics := make(map[string]*richtext.Document, len(kb.Translations))
	readingMnemonics := make(map[string]*richtext.Document, len(kb.Translations))
	for _, tr := range kb.Translations {
		mm, err := richtext.ParseStored(tr.MeaningMnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("studycard: parse kanji meaning mnemonic: %w", err)
		}
		rm, err := richtext.ParseStored(tr.ReadingMnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("studycard: parse kanji reading mnemonic: %w", err)
		}
		if mm != nil {
			meaningMnemonics[tr.Locale] = mm
		}
		if rm != nil {
			readingMnemonics[tr.Locale] = rm
		}
	}
	return entryoverlay.CanonicalEntry{
		Kind:             entryoverlay.EntryKindKanji,
		Readings:         readings,
		Meanings:         BuildCanonicalKanjiMeanings(kb.Meanings),
		MeaningMnemonics: meaningMnemonics,
		ReadingMnemonics: readingMnemonics,
	}, nil
}

func LoadVocabBundles(ctx context.Context, q *sqlcgen.Queries, vocabIDs []int64, locale string) (map[int64]*VocabBundle, error) {
	bundles := make(map[int64]*VocabBundle, len(vocabIDs))
	for chunk := range slices.Chunk(vocabIDs, SQLBatchChunkSize) {
		vRows, err := q.ListVocabByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list vocab: %w", err)
		}
		for _, r := range vRows {
			bundles[r.ID] = &VocabBundle{Row: r}
		}
		readings, err := q.ListVocabReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list vocab readings: %w", err)
		}
		for _, r := range readings {
			if b, ok := bundles[r.VocabID]; ok {
				b.Readings = append(b.Readings, r)
			}
		}
		senses, err := q.ListVocabSensesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list vocab senses: %w", err)
		}
		for _, s := range senses {
			if b, ok := bundles[s.VocabID]; ok {
				b.Senses = append(b.Senses, s)
			}
		}
		glosses, err := q.ListVocabSenseGlossesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list vocab sense glosses: %w", err)
		}
		for _, g := range glosses {
			if b, ok := bundles[g.VocabID]; ok {
				b.Glosses = append(b.Glosses, g)
			}
		}
		tags, err := q.ListVocabSenseTagsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list vocab sense tags: %w", err)
		}
		for _, t := range tags {
			if b, ok := bundles[t.VocabID]; ok {
				b.Tags = append(b.Tags, t)
			}
		}
		translations, err := q.ListVocabTranslationsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list vocab translations: %w", err)
		}
		for _, tr := range translations {
			if b, ok := bundles[tr.VocabID]; ok {
				b.Translations = append(b.Translations, tr)
			}
		}
		kanjiRows, err := q.ListVocabKanjiResolvedByVocabIDs(ctx, sqlcgen.ListVocabKanjiResolvedByVocabIDsParams{
			Locale:   locale,
			VocabIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("studycard: list vocab kanji: %w", err)
		}
		for _, kr := range kanjiRows {
			if b, ok := bundles[kr.VocabID]; ok {
				b.Kanji = append(b.Kanji, kr)
			}
		}
		fRows, err := q.ListVocabFuriganaByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list vocab furigana: %w", err)
		}
		for _, fr := range fRows {
			if b, ok := bundles[fr.VocabID]; ok {
				b.Furigana = append(b.Furigana, fr)
			}
		}
	}
	return bundles, nil
}

func BuildCanonicalVocabEntry(vb *VocabBundle) (entryoverlay.CanonicalEntry, error) {
	usuallyKana := vb.Row.UsuallyKana != 0
	readings := make([]entryoverlay.CanonicalReading, 0, len(vb.Readings))
	for _, r := range vb.Readings {
		if r.IsSearchOnly != 0 {
			continue
		}
		if !usuallyKana && r.NoKanji != 0 {
			continue
		}
		readings = append(readings, entryoverlay.CanonicalReading{
			ReadingType: entryoverlay.ReadingTypeVocab,
			Reading:     r.Reading,
			Okurigana:   "",
			IsPrimary:   r.IsPrimary != 0,
			SortOrder:   int(r.SortOrder),
		})
	}
	minSenseByLoc := make(map[string]int64, 4)
	for _, g := range vb.Glosses {
		if cur, ok := minSenseByLoc[g.Locale]; !ok || g.SenseSortOrder < cur {
			minSenseByLoc[g.Locale] = g.SenseSortOrder
		}
	}
	meanings := make([]entryoverlay.CanonicalMeaning, 0, len(vb.Glosses))
	seenGloss := make(map[entryoverlay.MeaningRule]struct{}, len(vb.Glosses))
	for _, g := range vb.Glosses {
		key := entryoverlay.MeaningRule{Locale: g.Locale, MeaningNorm: entryoverlay.NormalizeKey(g.Gloss)}
		if key.MeaningNorm == "" {
			continue
		}
		if _, dup := seenGloss[key]; dup {
			continue
		}
		seenGloss[key] = struct{}{}
		meanings = append(meanings, entryoverlay.CanonicalMeaning{
			Locale:    g.Locale,
			Meaning:   g.Gloss,
			IsPrimary: g.SenseSortOrder == minSenseByLoc[g.Locale] && g.IsExpl == 0,
			SortOrder: len(meanings),
		})
	}
	meaningMnemonics := make(map[string]*richtext.Document, len(vb.Translations))
	readingMnemonics := make(map[string]*richtext.Document, len(vb.Translations))
	for _, tr := range vb.Translations {
		mm, err := richtext.ParseStored(tr.MeaningMnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("studycard: parse vocab meaning mnemonic: %w", err)
		}
		rm, err := richtext.ParseStored(tr.ReadingMnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("studycard: parse vocab reading mnemonic: %w", err)
		}
		if mm != nil {
			meaningMnemonics[tr.Locale] = mm
		}
		if rm != nil {
			readingMnemonics[tr.Locale] = rm
		}
	}
	return entryoverlay.CanonicalEntry{
		Kind:             entryoverlay.EntryKindVocab,
		Readings:         readings,
		Meanings:         meanings,
		MeaningMnemonics: meaningMnemonics,
		ReadingMnemonics: readingMnemonics,
	}, nil
}

func LoadDeckOverlaysByCollectionIDs(
	ctx context.Context,
	q *sqlcgen.Queries,
	colIDs []int64,
	entryIDs []int64,
	enabledLocales []string,
) (map[ColEntryKey]*DeckOverlayBundle, error) {
	enabledSet := make(map[string]struct{}, len(enabledLocales))
	for _, loc := range enabledLocales {
		enabledSet[loc] = struct{}{}
	}
	bundles := make(map[ColEntryKey]*DeckOverlayBundle)
	get := func(cid, eid int64) *DeckOverlayBundle {
		key := ColEntryKey{CollectionID: cid, EntryID: eid}
		b, ok := bundles[key]
		if !ok {
			b = &DeckOverlayBundle{
				Translations: make(map[string]sqlcgen.ListCollectionItemOverlayTranslationsByCollectionIDsRow),
				Synonyms:     make(map[string][]sqlcgen.ListCollectionItemOverlaySynonymsByCollectionIDsRow),
				MeaningRules: make(map[string][]string),
			}
			bundles[key] = b
		}
		return b
	}

	for colChunk := range slices.Chunk(colIDs, SQLBatchChunkSize) {
		for entryChunk := range slices.Chunk(entryIDs, SQLBatchChunkSize) {
			trs, err := q.ListCollectionItemOverlayTranslationsByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlayTranslationsByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("studycard: list overlay translations: %w", err)
			}
			for _, row := range trs {
				if _, ok := enabledSet[row.Locale]; !ok {
					continue
				}
				get(row.CollectionID, row.EntryID).Translations[row.Locale] = row
			}

			syns, err := q.ListCollectionItemOverlaySynonymsByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlaySynonymsByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("studycard: list overlay synonyms: %w", err)
			}
			for _, row := range syns {
				if _, ok := enabledSet[row.Locale]; !ok {
					continue
				}
				b := get(row.CollectionID, row.EntryID)
				b.Synonyms[row.Locale] = append(b.Synonyms[row.Locale], row)
			}

			rrs, err := q.ListCollectionItemOverlayReadingRulesByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlayReadingRulesByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("studycard: list overlay reading rules: %w", err)
			}
			for _, row := range rrs {
				b := get(row.CollectionID, row.EntryID)
				b.ReadingRules = append(b.ReadingRules, row)
			}

			crs, err := q.ListCollectionItemOverlayCustomReadingsByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlayCustomReadingsByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("studycard: list overlay custom readings: %w", err)
			}
			for _, row := range crs {
				b := get(row.CollectionID, row.EntryID)
				b.CustomReadings = append(b.CustomReadings, row)
			}

			mrs, err := q.ListCollectionItemOverlayMeaningRulesByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlayMeaningRulesByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("studycard: list overlay meaning rules: %w", err)
			}
			for _, row := range mrs {
				if _, ok := enabledSet[row.Locale]; !ok {
					continue
				}
				b := get(row.CollectionID, row.EntryID)
				b.MeaningRules[row.Locale] = append(b.MeaningRules[row.Locale], row.MeaningNorm)
			}
		}
	}

	return bundles, nil
}

func BuildDeckOverlayForItem(
	item sqlcgen.ListCollectionItemsByCollectionIDsRow,
	ov *DeckOverlayBundle,
	enabledLocales []string,
) (*entryoverlay.DeckOverlay, error) {
	noteDoc, err := richtext.ParseStored(item.Note)
	if err != nil {
		return nil, fmt.Errorf("studycard: parse item note: %w", err)
	}
	if ov == nil && noteDoc == nil && item.ReadingSelectionMode == string(entryoverlay.SelectionAllExceptHidden) {
		return nil, nil
	}
	out := &entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionMode(item.ReadingSelectionMode),
		Note:                 noteDoc,
		Translations:         make(map[string]entryoverlay.DeckLocaleOverlay, len(enabledLocales)),
	}
	if ov == nil {
		return out, nil
	}

	for _, r := range ov.ReadingRules {
		out.ReadingRules = append(out.ReadingRules, entryoverlay.ReadingKey{
			ReadingType: entryoverlay.ReadingType(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
		})
	}
	for _, cr := range ov.CustomReadings {
		out.CustomReadings = append(out.CustomReadings, entryoverlay.CustomReading{
			ReadingType: entryoverlay.ReadingType(cr.ReadingType),
			Reading:     cr.Reading,
			Okurigana:   cr.Okurigana,
			IsPrimary:   cr.IsPrimary != 0,
			SortOrder:   int(cr.SortOrder),
		})
	}
	for _, loc := range enabledLocales {
		trRow, hasTr := ov.Translations[loc]
		synRows := ov.Synonyms[loc]
		mRules := ov.MeaningRules[loc]
		if !hasTr && len(synRows) == 0 && len(mRules) == 0 {
			continue
		}
		locOv := entryoverlay.DeckLocaleOverlay{
			MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
			MeaningRules:         mRules,
		}
		if hasTr {
			mm, err := richtext.ParseStored(trRow.MeaningMnemonic)
			if err != nil {
				return nil, fmt.Errorf("studycard: parse overlay meaning mnemonic: %w", err)
			}
			rm, err := richtext.ParseStored(trRow.ReadingMnemonic)
			if err != nil {
				return nil, fmt.Errorf("studycard: parse overlay reading mnemonic: %w", err)
			}
			locOv.MeaningSelectionMode = entryoverlay.SelectionMode(trRow.MeaningSelectionMode)
			locOv.MeaningMnemonic = mm
			locOv.ReadingMnemonic = rm
		}
		if len(synRows) > 0 {
			locOv.Synonyms = make([]string, 0, len(synRows))
			for _, s := range synRows {
				locOv.Synonyms = append(locOv.Synonyms, s.Synonym)
			}
		}
		out.Translations[loc] = locOv
	}
	return out, nil
}

func ResolveChipDisplayMeanings(
	ctx context.Context,
	q *sqlcgen.Queries,
	colCtx ResolvedCollectionContext,
	activeLocale string,
	rawItems []sqlcgen.ListCollectionItemsByCollectionIDsRow,
	radicalBundles map[int64]*RadicalBundle,
	kanjiBundles map[int64]*KanjiBundle,
	vocabBundles map[int64]*VocabBundle,
	loadedCols map[int64]struct{},
	loadedEntries map[int64]struct{},
	existingOverlays map[ColEntryKey]*DeckOverlayBundle,
) (map[int64]string, error) {
	chipKinds := collectChipKinds(radicalBundles, kanjiBundles, vocabBundles)
	if len(chipKinds) == 0 {
		return nil, nil
	}

	// First DFS encounter in rawItems (before MaxEntries truncation) wins.
	winColByEntry := make(map[int64]int64, len(chipKinds))
	for _, item := range rawItems {
		if _, needed := chipKinds[item.EntryID]; !needed {
			continue
		}
		if _, already := winColByEntry[item.EntryID]; !already {
			winColByEntry[item.EntryID] = item.CollectionID
		}
	}

	// For chip entries absent from rawItems, inherit the earliest DFS encounter in earlier tree collections.
	missingEntryIDs := make([]int64, 0, len(chipKinds)-len(winColByEntry))
	for entryID := range chipKinds {
		if _, ok := winColByEntry[entryID]; !ok {
			missingEntryIDs = append(missingEntryIDs, entryID)
		}
	}
	if len(missingEntryIDs) > 0 {
		slices.Sort(missingEntryIDs)
		earlierCols, err := q.ListEarlierTreeCollections(ctx, colCtx.TargetID)
		if err != nil {
			return nil, fmt.Errorf("studycard: list earlier tree collections: %w", err)
		}
		if len(earlierCols) > 0 {
			earlierColIDs := make([]int64, len(earlierCols))
			earlierDFS := make(map[int64]int, len(earlierCols))
			for i, c := range earlierCols {
				earlierColIDs[i] = c.ID
				earlierDFS[c.ID] = i
			}
			bestDFS := make(map[int64]int, len(missingEntryIDs))
			for colChunk := range slices.Chunk(earlierColIDs, SQLBatchChunkSize) {
				for entryChunk := range slices.Chunk(missingEntryIDs, SQLBatchChunkSize) {
					rows, err := q.ListCoveredEntriesInEarlierCollections(ctx, sqlcgen.ListCoveredEntriesInEarlierCollectionsParams{
						EarlierCollectionIds: colChunk,
						EntryIds:             entryChunk,
					})
					if err != nil {
						return nil, fmt.Errorf("studycard: list covered entries in earlier collections: %w", err)
					}
					for _, row := range rows {
						dfsIdx, ok := earlierDFS[row.CollectionID]
						if !ok {
							continue
						}
						if prev, seen := bestDFS[row.EntryID]; !seen || dfsIdx < prev {
							bestDFS[row.EntryID] = dfsIdx
							winColByEntry[row.EntryID] = row.CollectionID
						}
					}
				}
			}
		}
	}

	extraColSet := make(map[int64]struct{})
	extraEntrySet := make(map[int64]struct{})
	for entryID, winColID := range winColByEntry {
		_, colLoaded := loadedCols[winColID]
		_, entryLoaded := loadedEntries[entryID]
		if colLoaded && entryLoaded {
			continue
		}
		extraColSet[winColID] = struct{}{}
		extraEntrySet[entryID] = struct{}{}
	}
	var extraOverlays map[ColEntryKey]*DeckOverlayBundle
	if len(extraColSet) > 0 && len(extraEntrySet) > 0 {
		extraColIDs := make([]int64, 0, len(extraColSet))
		for cid := range extraColSet {
			extraColIDs = append(extraColIDs, cid)
		}
		extraEntryIDs := make([]int64, 0, len(extraEntrySet))
		for eid := range extraEntrySet {
			extraEntryIDs = append(extraEntryIDs, eid)
		}
		slices.Sort(extraColIDs)
		slices.Sort(extraEntryIDs)
		var err error
		extraOverlays, err = LoadDeckOverlaysByCollectionIDs(ctx, q, extraColIDs, extraEntryIDs, colCtx.EnabledLocales)
		if err != nil {
			return nil, err
		}
	}

	extraKanjiMeanings, extraRadicalTranslations, err := loadMissingChipCanonicalMeanings(ctx, q, chipKinds, radicalBundles, kanjiBundles)
	if err != nil {
		return nil, err
	}

	chipMeanings := make(map[int64]string, len(chipKinds))
	for entryID, kind := range chipKinds {
		canonical := entryoverlay.CanonicalEntry{Kind: kind}
		switch kind {
		case entryoverlay.EntryKindKanji:
			if kb, ok := kanjiBundles[entryID]; ok {
				canonical.Meanings = BuildCanonicalKanjiMeanings(kb.Meanings)
			} else {
				canonical.Meanings = BuildCanonicalKanjiMeanings(extraKanjiMeanings[entryID])
			}
		case entryoverlay.EntryKindRadical:
			if rb, ok := radicalBundles[entryID]; ok {
				canonical.Meanings = BuildCanonicalRadicalMeanings(rb.Translations)
			} else {
				canonical.Meanings = BuildCanonicalRadicalMeanings(extraRadicalTranslations[entryID])
			}
		}
		var deckOv *entryoverlay.DeckOverlay
		if winColID, hasCol := winColByEntry[entryID]; hasCol {
			key := ColEntryKey{CollectionID: winColID, EntryID: entryID}
			bundle := existingOverlays[key]
			if bundle == nil && extraOverlays != nil {
				bundle = extraOverlays[key]
			}
			deckOv = buildDeckOverlayForChipMeanings(bundle, colCtx.EnabledLocales)
		}
		resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.PrimaryLocale, colCtx.EnabledLocales)
		if primary := entryoverlay.PrimaryDisplayMeaning(resolved.Meanings); primary != "" {
			chipMeanings[entryID] = primary
		}
	}
	return chipMeanings, nil
}

// ResolveCanonicalSubjects resolves entries strictly from canonical lexicon tables
// (no deck overlay) for fallback rendering when no source deck is accessible or contains the entry.
func ResolveCanonicalSubjects(
	ctx context.Context,
	q *sqlcgen.Queries,
	entryIDs []int64,
	activeLocale string,
	includeKanjiStrokes bool,
) (map[int64]SubjectContext, error) {
	seen := make(map[int64]struct{}, len(entryIDs))
	cleanIDs := make([]int64, 0, len(entryIDs))
	for _, id := range entryIDs {
		if id <= 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		cleanIDs = append(cleanIDs, id)
	}
	if len(cleanIDs) == 0 {
		return make(map[int64]SubjectContext), nil
	}
	slices.Sort(cleanIDs)

	enabledLocales := slices.Clone(entryoverlay.SupportedLocales)
	resolvedLocale := entryoverlay.ResolveActiveDeckLocale(activeLocale, enabledLocales, "en")

	var radicalIDs, kanjiIDs, vocabIDs []int64
	for chunk := range slices.Chunk(cleanIDs, SQLBatchChunkSize) {
		rows, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("studycard: list lexicon entries: %w", err)
		}
		for _, row := range rows {
			switch entryoverlay.EntryKind(row.Kind) {
			case entryoverlay.EntryKindRadical:
				radicalIDs = append(radicalIDs, row.ID)
			case entryoverlay.EntryKindKanji:
				kanjiIDs = append(kanjiIDs, row.ID)
			case entryoverlay.EntryKindVocab:
				vocabIDs = append(vocabIDs, row.ID)
			}
		}
	}

	var (
		radicalBundles map[int64]*RadicalBundle
		kanjiBundles   map[int64]*KanjiBundle
		vocabBundles   map[int64]*VocabBundle
		err            error
	)
	if len(radicalIDs) > 0 {
		radicalBundles, err = LoadRadicalBundles(ctx, q, radicalIDs, resolvedLocale)
		if err != nil {
			return nil, err
		}
	}
	if len(kanjiIDs) > 0 {
		kanjiBundles, err = LoadKanjiBundles(ctx, q, kanjiIDs, includeKanjiStrokes)
		if err != nil {
			return nil, err
		}
	}
	if len(vocabIDs) > 0 {
		vocabBundles, err = LoadVocabBundles(ctx, q, vocabIDs, resolvedLocale)
		if err != nil {
			return nil, err
		}
	}

	chipKinds := collectChipKinds(radicalBundles, kanjiBundles, vocabBundles)
	chipMeanings := make(map[int64]string, len(chipKinds))
	if len(chipKinds) > 0 {
		extraKanjiMeanings, extraRadicalTranslations, err := loadMissingChipCanonicalMeanings(ctx, q, chipKinds, radicalBundles, kanjiBundles)
		if err != nil {
			return nil, err
		}
		for entryID, kind := range chipKinds {
			canonical := entryoverlay.CanonicalEntry{Kind: kind}
			switch kind {
			case entryoverlay.EntryKindKanji:
				if kb, ok := kanjiBundles[entryID]; ok {
					canonical.Meanings = BuildCanonicalKanjiMeanings(kb.Meanings)
				} else {
					canonical.Meanings = BuildCanonicalKanjiMeanings(extraKanjiMeanings[entryID])
				}
			case entryoverlay.EntryKindRadical:
				if rb, ok := radicalBundles[entryID]; ok {
					canonical.Meanings = BuildCanonicalRadicalMeanings(rb.Translations)
				} else {
					canonical.Meanings = BuildCanonicalRadicalMeanings(extraRadicalTranslations[entryID])
				}
			}
			resolved := entryoverlay.ResolveDeck(canonical, nil, resolvedLocale, "en", enabledLocales)
			if primary := entryoverlay.PrimaryDisplayMeaning(resolved.Meanings); primary != "" {
				chipMeanings[entryID] = primary
			}
		}
	}

	out := make(map[int64]SubjectContext, len(radicalBundles)+len(kanjiBundles)+len(vocabBundles))
	for _, rb := range radicalBundles {
		canonical, err := BuildCanonicalRadicalEntry(rb)
		if err != nil {
			return nil, err
		}
		resolved := entryoverlay.ResolveDeck(canonical, nil, resolvedLocale, "en", enabledLocales)
		positions := make([]string, 0, len(rb.Positions))
		for _, pos := range rb.Positions {
			positions = append(positions, pos.Position)
		}
		var originKanji *RadicalOriginKanjiRef
		if rb.OriginKanji != nil {
			primaryMeaning := rb.OriginKanji.PrimaryMeaning
			if resolvedMeaning, ok := chipMeanings[rb.OriginKanji.KanjiID]; ok && resolvedMeaning != "" {
				primaryMeaning = resolvedMeaning
			}
			originKanji = &RadicalOriginKanjiRef{
				EntryID:        rb.OriginKanji.KanjiPublicID,
				Character:      rb.OriginKanji.Character,
				PrimaryMeaning: primaryMeaning,
			}
		}
		out[rb.Row.ID] = SubjectContext{
			EntryID:       rb.Row.ID,
			EntryPublicID: rb.Row.PublicID,
			EntryKind:     entryoverlay.EntryKindRadical,
			Character:     rb.Row.Character.String,
			Slug:          rb.Row.Slug,
			JapaneseName:  rb.Row.JapaneseName,
			StrokeCount:   int(rb.Row.StrokeCount),
			KangxiNumber:  NullInt64ToPtr(rb.Row.KangxiNumber),
			Positions:     positions,
			OriginKanji:   originKanji,
			Effective:     resolved,
		}
	}
	for _, kb := range kanjiBundles {
		canonical, err := BuildCanonicalKanjiEntry(kb)
		if err != nil {
			return nil, err
		}
		resolved := entryoverlay.ResolveDeck(canonical, nil, resolvedLocale, "en", enabledLocales)
		out[kb.Row.ID] = SubjectContext{
			EntryID:       kb.Row.ID,
			EntryPublicID: kb.Row.PublicID,
			EntryKind:     entryoverlay.EntryKindKanji,
			Character:     kb.Row.Character,
			StrokeCount:   int(kb.Row.StrokeCount),
			StrokePaths:   kb.Strokes,
			JLPTLevel:     NullInt64ToPtr(kb.Row.JlptLevel),
			JoyoGrade:     NullInt64ToPtr(kb.Row.JoyoGrade),
			Effective:     resolved,
			Components:    MapCardComponents(kb.Components, resolvedLocale, "en", chipMeanings),
		}
	}
	for _, vb := range vocabBundles {
		canonical, err := BuildCanonicalVocabEntry(vb)
		if err != nil {
			return nil, err
		}
		resolved := entryoverlay.ResolveDeck(canonical, nil, resolvedLocale, "en", enabledLocales)
		resolved.Readings = SelectVocabAnchorReading(vb, resolved.Readings)
		out[vb.Row.ID] = SubjectContext{
			EntryID:          vb.Row.ID,
			EntryPublicID:    vb.Row.PublicID,
			EntryKind:        entryoverlay.EntryKindVocab,
			DisplayForm:      vb.Row.DisplayForm,
			PrimaryReading:   vb.Row.PrimaryReading,
			UsuallyKana:      vb.Row.UsuallyKana != 0,
			FuriganaSegments: PickVocabFuriganaSegments(vb),
			VocabSenses:      MapVocabSenseRefs(vb, resolved),
			VocabKanji:       MapVocabKanjiChipRefs(vb.Kanji, chipMeanings),
			Effective:        resolved,
		}
	}
	return out, nil
}

// HydrateCardUserOverlays attaches live personal synonyms and personal mnemonics from
// user_overlays onto payloads without mutating persisted snapshots or deck author content.
// entryIDs and payloads must have the same length; entry IDs <= 0 are skipped.
func HydrateCardUserOverlays(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entryIDs []int64,
	payloads []any,
) ([]any, error) {
	if len(entryIDs) != len(payloads) {
		return nil, fmt.Errorf("studycard: hydrate overlay length mismatch: %d payloads vs %d entryIDs", len(payloads), len(entryIDs))
	}
	if len(payloads) == 0 {
		return make([]any, 0), nil
	}

	seen := make(map[int64]struct{}, len(entryIDs))
	uniqueEntryIDs := make([]int64, 0, len(entryIDs))
	for _, id := range entryIDs {
		if id <= 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		uniqueEntryIDs = append(uniqueEntryIDs, id)
	}

	meaningMnemonicByEntry := make(map[int64]*richtext.Document, len(uniqueEntryIDs))
	readingMnemonicByEntry := make(map[int64]*richtext.Document, len(uniqueEntryIDs))
	synonymsByEntry := make(map[int64][]string, len(uniqueEntryIDs))

	for chunk := range slices.Chunk(uniqueEntryIDs, SQLBatchChunkSize) {
		overlays, err := q.ListOwnOverlaysByEntryIDs(ctx, sqlcgen.ListOwnOverlaysByEntryIDsParams{
			UserID:   userID,
			EntryIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("studycard: list own overlays: %w", err)
		}
		for _, ov := range overlays {
			mm, err := richtext.ParseStored(ov.MeaningMnemonic)
			if err != nil {
				return nil, fmt.Errorf("studycard: parse own overlay meaning mnemonic: %w", err)
			}
			rm, err := richtext.ParseStored(ov.ReadingMnemonic)
			if err != nil {
				return nil, fmt.Errorf("studycard: parse own overlay reading mnemonic: %w", err)
			}
			meaningMnemonicByEntry[ov.EntryID] = mm
			readingMnemonicByEntry[ov.EntryID] = rm
		}

		// user_overlay_synonyms cascades from user_overlays, so skip the query when no rows exist in this chunk.
		if len(overlays) > 0 {
			synonyms, err := q.ListOwnOverlaySynonymsByEntryIDs(ctx, sqlcgen.ListOwnOverlaySynonymsByEntryIDsParams{
				UserID:   userID,
				EntryIds: chunk,
			})
			if err != nil {
				return nil, fmt.Errorf("studycard: list own overlay synonyms: %w", err)
			}
			for _, syn := range synonyms {
				synonymsByEntry[syn.EntryID] = append(synonymsByEntry[syn.EntryID], syn.Synonym)
			}
		}
	}

	out := make([]any, len(payloads))
	for i, rawPayload := range payloads {
		entryID := entryIDs[i]
		if entryID <= 0 {
			out[i] = rawPayload
			continue
		}
		switch p := rawPayload.(type) {
		case RadicalNamingPayload:
			p.UserSynonyms = NonNilStrings(synonymsByEntry[entryID])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[entryID]
			out[i] = p
		case KanjiMeaningPayload:
			p.UserSynonyms = NonNilStrings(synonymsByEntry[entryID])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[entryID]
			out[i] = p
		case KanjiReadingPayload:
			p.UserReadingMnemonic = readingMnemonicByEntry[entryID]
			out[i] = p
		case KanjiWritingPayload:
			p.UserMeaningMnemonic = meaningMnemonicByEntry[entryID]
			out[i] = p
		case VocabMeaningPayload:
			p.UserSynonyms = NonNilStrings(synonymsByEntry[entryID])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[entryID]
			out[i] = p
		case VocabReadingPayload:
			p.UserReadingMnemonic = readingMnemonicByEntry[entryID]
			out[i] = p
		default:
			out[i] = rawPayload
		}
	}
	return out, nil
}

func collectChipKinds(
	radicalBundles map[int64]*RadicalBundle,
	kanjiBundles map[int64]*KanjiBundle,
	vocabBundles map[int64]*VocabBundle,
) map[int64]entryoverlay.EntryKind {
	chipKinds := make(map[int64]entryoverlay.EntryKind)
	for _, kb := range kanjiBundles {
		for _, comp := range kb.Components {
			switch entryoverlay.EntryKind(comp.ComponentKind) {
			case entryoverlay.EntryKindRadical:
				chipKinds[comp.ComponentID] = entryoverlay.EntryKindRadical
			case entryoverlay.EntryKindKanji:
				chipKinds[comp.ComponentID] = entryoverlay.EntryKindKanji
			}
		}
	}
	for _, rb := range radicalBundles {
		if rb.OriginKanji != nil {
			chipKinds[rb.OriginKanji.KanjiID] = entryoverlay.EntryKindKanji
		}
	}
	for _, vb := range vocabBundles {
		for _, kr := range vb.Kanji {
			if kr.InPrimaryForm == 1 {
				chipKinds[kr.KanjiID] = entryoverlay.EntryKindKanji
			}
		}
	}
	return chipKinds
}

func loadMissingChipCanonicalMeanings(
	ctx context.Context,
	q *sqlcgen.Queries,
	chipKinds map[int64]entryoverlay.EntryKind,
	radicalBundles map[int64]*RadicalBundle,
	kanjiBundles map[int64]*KanjiBundle,
) (map[int64][]sqlcgen.KanjiMeaning, map[int64][]sqlcgen.RadicalTranslation, error) {
	var missingKanjiIDs []int64
	var missingRadicalIDs []int64
	for entryID, kind := range chipKinds {
		switch kind {
		case entryoverlay.EntryKindKanji:
			if _, ok := kanjiBundles[entryID]; !ok {
				missingKanjiIDs = append(missingKanjiIDs, entryID)
			}
		case entryoverlay.EntryKindRadical:
			if _, ok := radicalBundles[entryID]; !ok {
				missingRadicalIDs = append(missingRadicalIDs, entryID)
			}
		}
	}
	slices.Sort(missingKanjiIDs)
	slices.Sort(missingRadicalIDs)

	extraKanjiMeanings := make(map[int64][]sqlcgen.KanjiMeaning, len(missingKanjiIDs))
	for chunk := range slices.Chunk(missingKanjiIDs, SQLBatchChunkSize) {
		rows, err := q.ListKanjiMeaningsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("studycard: list chip kanji meanings: %w", err)
		}
		for _, m := range rows {
			extraKanjiMeanings[m.KanjiID] = append(extraKanjiMeanings[m.KanjiID], m)
		}
	}

	extraRadicalTranslations := make(map[int64][]sqlcgen.RadicalTranslation, len(missingRadicalIDs))
	for chunk := range slices.Chunk(missingRadicalIDs, SQLBatchChunkSize) {
		rows, err := q.ListRadicalTranslationsByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("studycard: list chip radical translations: %w", err)
		}
		for _, tr := range rows {
			extraRadicalTranslations[tr.RadicalID] = append(extraRadicalTranslations[tr.RadicalID], tr)
		}
	}
	return extraKanjiMeanings, extraRadicalTranslations, nil
}

func buildDeckOverlayForChipMeanings(ov *DeckOverlayBundle, enabledLocales []string) *entryoverlay.DeckOverlay {
	if ov == nil {
		return nil
	}
	translations := make(map[string]entryoverlay.DeckLocaleOverlay, len(enabledLocales))
	for _, loc := range enabledLocales {
		trRow, hasTr := ov.Translations[loc]
		synRows := ov.Synonyms[loc]
		mRules := ov.MeaningRules[loc]
		if !hasTr && len(synRows) == 0 && len(mRules) == 0 {
			continue
		}
		locOv := entryoverlay.DeckLocaleOverlay{
			MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
			MeaningRules:         mRules,
		}
		if hasTr {
			locOv.MeaningSelectionMode = entryoverlay.SelectionMode(trRow.MeaningSelectionMode)
		}
		if len(synRows) > 0 {
			locOv.Synonyms = make([]string, 0, len(synRows))
			for _, s := range synRows {
				locOv.Synonyms = append(locOv.Synonyms, s.Synonym)
			}
		}
		translations[loc] = locOv
	}
	if len(translations) == 0 {
		return nil
	}
	return &entryoverlay.DeckOverlay{
		Translations: translations,
	}
}

func MapCardComponents(rows []sqlcgen.ListKanjiComponentsResolvedByKanjiIDsRow, activeLocale, primaryLocale string, chipMeanings map[int64]string) []CardComponentRef {
	if len(rows) == 0 {
		return make([]CardComponentRef, 0)
	}
	out := make([]CardComponentRef, 0, len(rows))
	for _, r := range rows {
		ref := CardComponentRef{
			ComponentID: r.ComponentPublicID,
			Kind:        entryoverlay.EntryKind(r.ComponentKind),
			Role:        r.Role,
			Position:    NullStringToPtr(r.Position),
			SortOrder:   int(r.SortOrder),
		}
		if r.ComponentKind == string(entryoverlay.EntryKindRadical) {
			ref.Character = NullStringToPtr(r.RadicalCharacter)
			ref.Slug = NullStringToPtr(r.RadicalSlug)
			ref.DisplayName = pickLocalizedPair(activeLocale, primaryLocale, r.RadicalNameEn.String, r.RadicalNameDe.String)
		} else {
			ref.Character = NullStringToPtr(r.KanjiCharacter)
			ref.DisplayName = pickLocalizedPair(activeLocale, primaryLocale, r.KanjiPrimaryMeaningEn, r.KanjiPrimaryMeaningDe)
		}
		if resolvedMeaning, ok := chipMeanings[r.ComponentID]; ok && resolvedMeaning != "" {
			ref.DisplayName = resolvedMeaning
		}
		out = append(out, ref)
	}
	return out
}

func pickLocalizedPair(activeLocale, primaryLocale, en, de string) string {
	byLoc := func(loc string) string {
		if loc == "de" {
			return de
		}
		if loc == "en" {
			return en
		}
		return ""
	}
	for _, loc := range []string{activeLocale, primaryLocale, "en", "de"} {
		if val := byLoc(loc); val != "" {
			return val
		}
	}
	return ""
}

type vocabFuriganaWireSegment struct {
	Ruby string `json:"ruby"`
	Rt   string `json:"rt,omitempty"`
}

func DecodeVocabFuriganaSegments(raw, fallbackDisplayForm string) []FuriganaSegment {
	if raw != "" {
		var wire []vocabFuriganaWireSegment
		if err := json.Unmarshal([]byte(raw), &wire); err == nil && len(wire) > 0 {
			out := make([]FuriganaSegment, 0, len(wire))
			for _, w := range wire {
				if w.Ruby == "" && w.Rt == "" {
					continue
				}
				out = append(out, FuriganaSegment{Text: w.Ruby, Ruby: w.Rt})
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	if fallbackDisplayForm == "" {
		return make([]FuriganaSegment, 0)
	}
	return []FuriganaSegment{{Text: fallbackDisplayForm}}
}

func PickVocabFuriganaSegments(vb *VocabBundle) []FuriganaSegment {
	if len(vb.Furigana) > 0 {
		return DecodeVocabFuriganaSegments(vb.Furigana[0].SegmentsJson, vb.Row.DisplayForm)
	}
	return DecodeVocabFuriganaSegments("", vb.Row.DisplayForm)
}

func HasExplicitVocabReadingOverlay(ov *entryoverlay.DeckOverlay) bool {
	if ov == nil {
		return false
	}
	if ov.ReadingSelectionMode == entryoverlay.SelectionSelectedOnly {
		return true
	}
	return len(ov.ReadingRules) > 0 || len(ov.CustomReadings) > 0
}

func SelectVocabAnchorReading(vb *VocabBundle, resolved []entryoverlay.EffectiveReading) []entryoverlay.EffectiveReading {
	if len(resolved) <= 1 {
		return resolved
	}

	if primary := entryoverlay.NormalizeKey(vb.Row.PrimaryReading); primary != "" {
		for _, r := range resolved {
			if entryoverlay.NormalizeKey(r.Reading) == primary {
				return []entryoverlay.EffectiveReading{r}
			}
		}
	}

	usuallyKana := vb.Row.UsuallyKana != 0
	commonByReading := make(map[string]bool, len(vb.Readings))
	for _, vr := range vb.Readings {
		if vr.IsSearchOnly != 0 || (!usuallyKana && vr.NoKanji != 0) {
			continue
		}
		if vr.IsCommon != 0 {
			commonByReading[entryoverlay.NormalizeKey(vr.Reading)] = true
		}
	}

	best := resolved[0]
	bestRank := vocabReadingAnchorRank(best, commonByReading)
	for _, r := range resolved[1:] {
		rank := vocabReadingAnchorRank(r, commonByReading)
		if rank < bestRank ||
			(rank == bestRank && (r.SortOrder < best.SortOrder ||
				(r.SortOrder == best.SortOrder && r.Reading < best.Reading))) {
			best = r
			bestRank = rank
		}
	}
	return []entryoverlay.EffectiveReading{best}
}

func vocabReadingAnchorRank(r entryoverlay.EffectiveReading, commonByReading map[string]bool) int {
	if r.IsPrimary {
		return 0
	}
	if commonByReading[entryoverlay.NormalizeKey(r.Reading)] {
		return 1
	}
	return 2
}

func MapVocabSenseRefs(vb *VocabBundle, resolved entryoverlay.EffectiveDeckResult) []VocabSenseRef {
	if len(vb.Senses) == 0 {
		return make([]VocabSenseRef, 0)
	}
	activeBaseNorms := make(map[string]struct{}, len(resolved.Meanings))
	for _, m := range resolved.Meanings {
		if m.Source != entryoverlay.SourceBase {
			continue
		}
		if key := entryoverlay.NormalizeKey(m.Meaning); key != "" {
			activeBaseNorms[key] = struct{}{}
		}
	}
	if len(activeBaseNorms) == 0 {
		return make([]VocabSenseRef, 0)
	}

	chosenLocale := resolved.ResolvedMeaningLocale
	if chosenLocale == "" {
		chosenLocale = resolved.ActiveLocale
	}

	posBySense := make(map[int64][]string, len(vb.Senses))
	for _, tr := range vb.Tags {
		if tr.TagKind == "pos" {
			posBySense[tr.SenseID] = append(posBySense[tr.SenseID], tr.Code)
		}
	}
	glossBySense := make(map[int64][]string, len(vb.Senses))
	seenPerSense := make(map[int64]map[string]struct{}, len(vb.Senses))
	for _, gr := range vb.Glosses {
		if strings.TrimSpace(gr.Locale) != chosenLocale {
			continue
		}
		gloss := strings.TrimSpace(gr.Gloss)
		if gloss == "" {
			continue
		}
		normKey := entryoverlay.NormalizeKey(gloss)
		if _, active := activeBaseNorms[normKey]; !active {
			continue
		}
		seen := seenPerSense[gr.SenseID]
		if seen == nil {
			seen = make(map[string]struct{})
			seenPerSense[gr.SenseID] = seen
		}
		if _, dup := seen[normKey]; dup {
			continue
		}
		seen[normKey] = struct{}{}
		glossBySense[gr.SenseID] = append(glossBySense[gr.SenseID], gloss)
	}

	out := make([]VocabSenseRef, 0, len(vb.Senses))
	for _, s := range vb.Senses {
		glosses := glossBySense[s.ID]
		if len(glosses) == 0 {
			continue
		}
		pos := posBySense[s.ID]
		if pos == nil {
			pos = make([]string, 0)
		}
		out = append(out, VocabSenseRef{
			SortOrder: int(s.SortOrder),
			POS:       pos,
			Glosses:   glosses,
		})
	}
	return out
}

func MapVocabKanjiChipRefs(rows []sqlcgen.ListVocabKanjiResolvedByVocabIDsRow, chipMeanings map[int64]string) []VocabKanjiChipRef {
	if len(rows) == 0 {
		return make([]VocabKanjiChipRef, 0)
	}
	out := make([]VocabKanjiChipRef, 0, len(rows))
	for _, r := range rows {
		if r.InPrimaryForm != 1 {
			continue
		}
		primaryMeaning := r.PrimaryMeaning
		if resolvedMeaning, ok := chipMeanings[r.KanjiID]; ok && resolvedMeaning != "" {
			primaryMeaning = resolvedMeaning
		}
		out = append(out, VocabKanjiChipRef{
			EntryID:        r.KanjiPublicID,
			Character:      r.Character,
			PrimaryMeaning: primaryMeaning,
		})
	}
	return out
}

func NonNilStrings(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func NullInt64ToPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

func NullStringToPtr(s sql.NullString) *string {
	if !s.Valid || s.String == "" {
		return nil
	}
	v := s.String
	return &v
}
