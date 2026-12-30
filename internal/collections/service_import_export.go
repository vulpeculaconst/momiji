package collections

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	exportSQLChunkSize           = 400
	maxImportSourcesPerEntry     = 16
	maxImportDistinctSourceKeys  = 64
	maxImportSourceKeyBytes      = 64
	maxImportSourceValueBytes    = 256
	maxImportLocaleKeyBytes      = 16
	maxImportValidationIssues    = 100
	maxImportUnresolvedTextRunes = 160
	maxImportWarningDetailRunes  = 256
)

func appendCappedIssues(dst *[]ValidationIssue, src ...ValidationIssue) {
	for _, iss := range src {
		if len(*dst) >= maxImportValidationIssues {
			return
		}
		*dst = append(*dst, iss)
	}
}

// ImportRouteMaxBodyBytes returns the exact route body-size override map for
// server.Options.RouteMaxBodyBytes so POST /api/v1/collections/import permits
// up to MaxImportBodyBytes (5 MiB) while all other routes keep the global limit.
func ImportRouteMaxBodyBytes() map[string]int64 {
	return map[string]int64{
		"POST /api/v1/collections/import": MaxImportBodyBytes,
	}
}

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

// --- Direct Import ---

type validatedImportAttachedItem struct {
	role        ParentRole
	entry       DeckExportEntryRef
	refKey      string
	overlay     *entryoverlay.DeckOverlay
	fieldPrefix string
}

type validatedImportItem struct {
	entry         DeckExportEntryRef
	refKey        string
	overlay       *entryoverlay.DeckOverlay
	attachedItems []validatedImportAttachedItem
	fieldPrefix   string
}

type validatedImportNode struct {
	title       string
	description *richtext.Document
	settings    sqlSettingsValues
	deckPath    string
	fieldPrefix string
	items       []validatedImportItem
	children    []validatedImportNode
}

type validatedImport struct {
	hasParentID     bool
	parentPubID     string
	visibility      authz.CollectionVisibility
	includeNotes    bool
	policy          UnresolvedEntryPolicy
	deckCount       int
	maxSubtreeDepth int
	root            validatedImportNode
	uniqueRefs      map[string]DeckExportEntryRef
	uniqueRefOrder  []string
	overlayRefKeys  map[string]struct{}
}

type resolvedEntryMatch struct {
	found   bool
	entryID int64
	kind    EntryKind
	reason  UnresolvedEntryReason
}

type plannedImportItem struct {
	entryID       int64
	parentEntryID sql.NullInt64
	parentRole    sql.NullString
	sortOrder     int64
	overlay       entryoverlay.DeckOverlay
	hasOverlay    bool
}

type plannedImportNode struct {
	title       string
	description *richtext.Document
	settings    sqlSettingsValues
	items       []plannedImportItem
	children    []plannedImportNode
}

type importPlan struct {
	visibility            authz.CollectionVisibility
	targetEnabledLocales  []string
	root                  plannedImportNode
	deckCount             int
	importedItemCount     int
	skippedDuplicateCount int
	unresolvedItems       []DeckImportUnresolvedItem
	warnings              []DeckImportWarning
}

// Import validates, resolves, and atomically creates a collection subtree from a portable
// momiji.deck.v1 payload, either as a new root collection or as a child of input.ParentID.
// Bulk lexicon resolution, attachment invariant checks, and overlay normalization run inside
// a preceding ReadTx so the SQLite WriteTx holds the write lock only for final authorization,
// mutable limit checks, and inserts.
func (s *Service) Import(ctx context.Context, actor authz.Principal, input DeckImportInput) (DeckImportResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return DeckImportResult{}, err
	}

	validated, err := validateImportStructure(input)
	if err != nil {
		return DeckImportResult{}, err
	}

	if !validated.hasParentID {
		if err := authz.CanCreateCollection(actor, validated.visibility); err != nil {
			return DeckImportResult{}, err
		}
	}

	// Phase 1 (ReadTx): bulk entry resolution, attachment invariant checks, and overlay normalization.
	var plan importPlan
	if err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		var planErr error
		plan, planErr = s.planImport(ctx, q, actor, validated)
		return planErr
	}); err != nil {
		return DeckImportResult{}, err
	}

	// Phase 2 (WriteTx): re-verify authz & mutable caps, then perform inserts only.
	var result DeckImportResult
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		var (
			parentRes   *resolvedCollection
			ownerUserID int64
		)

		if !validated.hasParentID {
			if err := authz.CanCreateCollection(actor, validated.visibility); err != nil {
				return err
			}
			ownedCount, err := q.CountOwnedRootCollections(ctx, actor.UserID.Int64())
			if err != nil {
				return fmt.Errorf("collections: count owned root collections for import: %w", err)
			}
			if ownedCount >= MaxOwnedRootCollectionsPerUser {
				return ErrCollectionLimitReached
			}
			ownerUserID = actor.UserID.Int64()
		} else {
			pRes, err := resolveCollectionAccess(ctx, q, actor, validated.parentPubID)
			if err != nil {
				return err
			}
			if err := authz.CanEditCollection(actor, pRes.access); err != nil {
				return err
			}
			if pRes.depth+1+validated.maxSubtreeDepth > MaxCollectionDepth {
				return ErrMaxDepthExceeded
			}
			childCount, err := q.CountChildCollections(ctx, pRes.target.ID)
			if err != nil {
				return fmt.Errorf("collections: count child collections for import: %w", err)
			}
			if childCount >= MaxChildrenPerCollection {
				return ErrChildrenLimitReached
			}
			if !slices.Equal(pRes.effective.EnabledLocales, plan.targetEnabledLocales) {
				// Rare concurrent parent locale edit between ReadTx and WriteTx: re-plan cleanly.
				var planErr error
				plan, planErr = s.planImport(ctx, q, actor, validated)
				if planErr != nil {
					return planErr
				}
			}
			parentRes = &pRes
			ownerUserID = pRes.target.OwnerUserID
		}

		nowUnix := s.nowFn().UTC().Unix()
		var addedBy sql.NullInt64
		if actor.UserID.Valid() {
			addedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
		}

		var rootPubID string
		var rootInternalID int64

		if parentRes == nil {
			pubID, err := publicid.New()
			if err != nil {
				return fmt.Errorf("collections: generate imported root public id: %w", err)
			}
			var publishedAt sql.NullInt64
			if plan.visibility == authz.VisibilityPublished {
				publishedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
			}
			created, err := q.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
				PublicID:                 pubID,
				OwnerUserID:              ownerUserID,
				Title:                    plan.root.title,
				Description:              plan.root.description.MarshalCanonical(),
				Visibility:               sql.NullString{String: string(plan.visibility), Valid: true},
				PublishedAt:              publishedAt,
				DefaultIncludeComponents: plan.root.settings.defaultIncludeComponents,
				DefaultSkipEarlierItems:  plan.root.settings.defaultSkipEarlierItems,
				PrimaryLocale:            plan.root.settings.primaryLocale,
				CreatedAt:                nowUnix,
				UpdatedAt:                nowUnix,
			})
			if err != nil {
				return fmt.Errorf("collections: insert imported root: %w", err)
			}
			for _, loc := range plan.root.settings.enabledLocales {
				if err := q.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
					CollectionID: created.ID,
					Locale:       loc,
					CreatedAt:    nowUnix,
				}); err != nil {
					return fmt.Errorf("collections: insert imported root locale: %w", err)
				}
			}
			rootPubID = created.PublicID
			rootInternalID = created.ID
		} else {
			maxSort, err := q.GetMaxChildCollectionSortOrder(ctx, parentRes.target.ID)
			if err != nil {
				return fmt.Errorf("collections: get max child sort_order for import: %w", err)
			}
			pubID, err := publicid.New()
			if err != nil {
				return fmt.Errorf("collections: generate imported child public id: %w", err)
			}
			created, err := q.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
				PublicID:                 pubID,
				OwnerUserID:              ownerUserID,
				ParentCollectionID:       parentRes.target.ID,
				SortOrder:                maxSort + 1,
				Title:                    plan.root.title,
				Description:              plan.root.description.MarshalCanonical(),
				DefaultIncludeComponents: plan.root.settings.defaultIncludeComponents,
				DefaultSkipEarlierItems:  plan.root.settings.defaultSkipEarlierItems,
				CreatedAt:                nowUnix,
				UpdatedAt:                nowUnix,
			})
			if err != nil {
				return fmt.Errorf("collections: insert imported child root: %w", err)
			}
			rootPubID = created.PublicID
			rootInternalID = created.ID
		}

		if err := insertPlannedCollectionItems(ctx, q, rootInternalID, plan.root.items, addedBy, nowUnix); err != nil {
			return err
		}

		var insertChildren func(parentID int64, children []plannedImportNode) error
		insertChildren = func(parentID int64, children []plannedImportNode) error {
			for idx, ch := range children {
				pubID, err := publicid.New()
				if err != nil {
					return fmt.Errorf("collections: generate imported descendant public id: %w", err)
				}
				created, err := q.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
					PublicID:                 pubID,
					OwnerUserID:              ownerUserID,
					ParentCollectionID:       parentID,
					SortOrder:                int64(idx),
					Title:                    ch.title,
					Description:              ch.description.MarshalCanonical(),
					DefaultIncludeComponents: ch.settings.defaultIncludeComponents,
					DefaultSkipEarlierItems:  ch.settings.defaultSkipEarlierItems,
					CreatedAt:                nowUnix,
					UpdatedAt:                nowUnix,
				})
				if err != nil {
					return fmt.Errorf("collections: insert imported descendant: %w", err)
				}
				if err := insertPlannedCollectionItems(ctx, q, created.ID, ch.items, addedBy, nowUnix); err != nil {
					return err
				}
				if err := insertChildren(created.ID, ch.children); err != nil {
					return err
				}
			}
			return nil
		}

		if err := insertChildren(rootInternalID, plan.root.children); err != nil {
			return err
		}

		if parentRes != nil {
			if err := touchAncestorsUpdatedAt(ctx, q, parentRes.chain, nowUnix); err != nil {
				return err
			}
		}

		importedRes, err := resolveCollectionAccess(ctx, q, actor, rootPubID)
		if err != nil {
			return err
		}
		detail, err := s.hydrateDetail(ctx, q, actor, importedRes)
		if err != nil {
			return err
		}

		result = DeckImportResult{
			Collection:            detail,
			DeckCount:             plan.deckCount,
			ImportedItemCount:     plan.importedItemCount,
			SkippedDuplicateCount: plan.skippedDuplicateCount,
			UnresolvedItems:       plan.unresolvedItems,
			Warnings:              plan.warnings,
		}
		return nil
	})
	if err != nil {
		return DeckImportResult{}, err
	}

	s.logger.InfoContext(ctx, "collection imported",
		slog.String("collection_id", result.Collection.ID),
		slog.String("parent_id", validated.parentPubID),
		slog.String("visibility", string(result.Collection.Visibility)),
		slog.Int("deck_count", result.DeckCount),
		slog.Int("imported_items", result.ImportedItemCount),
		slog.Int("unresolved_items", len(result.UnresolvedItems)),
		slog.Int("skipped_duplicates", result.SkippedDuplicateCount),
	)
	return result, nil
}

func validateImportStructure(input DeckImportInput) (validatedImport, error) {
	var issues []ValidationIssue

	if input.Payload.Format != DeckExportFormatV1 {
		issues = append(issues, ValidationIssue{
			Field: "payload.format",
			Code:  "collection.import.unsupported_format",
		})
	}

	policy := input.UnresolvedEntryPolicy
	if policy == "" {
		policy = UnresolvedEntryPolicySkip
	}
	if !policy.Valid() {
		issues = append(issues, ValidationIssue{
			Field: "unresolvedEntryPolicy",
			Code:  "collection.import.invalid_policy",
		})
	}

	hasParentID := input.ParentID != nil
	var parentPubID string
	var vis authz.CollectionVisibility
	if hasParentID {
		parentPubID = strings.TrimSpace(*input.ParentID)
		if !publicid.IsValid(parentPubID) {
			issues = append(issues, ValidationIssue{
				Field: "parentId",
				Code:  "collection.invalid_id",
			})
		}
		if input.Visibility != "" {
			issues = append(issues, ValidationIssue{
				Field: "visibility",
				Code:  "collection.visibility.root_only",
			})
		}
	} else {
		vis = input.Visibility
		if vis == "" {
			vis = authz.VisibilityPrivate
		}
		if !vis.Valid() {
			issues = append(issues, ValidationIssue{
				Field: "visibility",
				Code:  "collection.visibility.invalid",
			})
		}
	}

	var cleanTitleOverride string
	hasValidTitleOverride := false
	if input.TitleOverride != nil {
		tClean, tIssues := validateTitle(*input.TitleOverride)
		if len(tIssues) > 0 {
			for _, iss := range tIssues {
				iss.Field = "titleOverride"
				issues = append(issues, iss)
			}
		} else {
			cleanTitleOverride = tClean
			hasValidTitleOverride = true
		}
	}

	uniqueRefs := make(map[string]DeckExportEntryRef)
	uniqueRefOrder := make([]string, 0)
	overlayRefKeys := make(map[string]struct{})
	registerRef := func(ref DeckExportEntryRef, hasOverlay bool) string {
		key := canonicalEntryRefKey(ref)
		if _, exists := uniqueRefs[key]; !exists {
			uniqueRefs[key] = ref
			uniqueRefOrder = append(uniqueRefOrder, key)
		}
		if hasOverlay {
			overlayRefKeys[key] = struct{}{}
		}
		return key
	}

	distinctSourceKeys := make(map[string]struct{})
	validateEntryRef := func(ref DeckExportEntryRef, fieldPrefix string) error {
		for _, fieldVal := range []string{string(ref.Kind), ref.Slug, ref.Character, ref.DisplayForm, ref.PrimaryReading} {
			if !utf8.ValidString(fieldVal) || hasUnsafeTextRunes(fieldVal) {
				appendCappedIssues(&issues, ValidationIssue{
					Field: fieldPrefix + ".entry",
					Code:  "collection.text.invalid",
				})
				break
			}
		}
		if len(ref.Sources) == 0 {
			return nil
		}
		if len(ref.Sources) > maxImportSourcesPerEntry {
			appendCappedIssues(&issues, ValidationIssue{
				Field: fieldPrefix + ".entry.sources",
				Code:  "collection.text.invalid",
			})
		}
		keys := make([]string, 0, len(ref.Sources))
		for k := range ref.Sources {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			v := ref.Sources[k]
			cleanK := normalizeImportLookupText(k)
			if !utf8.ValidString(k) || hasUnsafeTextRunes(k) || cleanK == "" || len(cleanK) > maxImportSourceKeyBytes {
				appendCappedIssues(&issues, ValidationIssue{
					Field: fieldPrefix + ".entry.sources",
					Code:  "collection.text.invalid",
				})
				continue
			}
			distinctSourceKeys[cleanK] = struct{}{}
			if len(distinctSourceKeys) > maxImportDistinctSourceKeys {
				return ErrImportLimitExceeded
			}
			cleanV := normalizeImportLookupText(v)
			if !utf8.ValidString(v) || hasUnsafeTextRunes(v) || cleanV == "" || len(cleanV) > maxImportSourceValueBytes {
				appendCappedIssues(&issues, ValidationIssue{
					Field: fieldPrefix + ".entry.sources." + clampRunes(cleanK, maxImportSourceKeyBytes),
					Code:  "collection.text.invalid",
				})
			}
		}
		return nil
	}

	validateOverlayTranslationKeys := func(ov *entryoverlay.DeckOverlay, fieldPrefix string) {
		if ov == nil || len(ov.Translations) == 0 {
			return
		}
		locs := make([]string, 0, len(ov.Translations))
		for loc := range ov.Translations {
			locs = append(locs, loc)
		}
		slices.Sort(locs)
		for _, loc := range locs {
			cleanLoc := strings.TrimSpace(loc)
			if !utf8.ValidString(loc) || hasUnsafeTextRunes(loc) || cleanLoc == "" || len(loc) > maxImportLocaleKeyBytes {
				appendCappedIssues(&issues, ValidationIssue{
					Field: fieldPrefix + ".overlay.translations",
					Code:  "collection.text.invalid",
				})
			}
		}
	}

	var (
		totalNodes      int
		totalItems      int
		maxSubtreeDepth int
	)

	var walkNode func(n DeckExportNode, depth int, parentPath, fieldPrefix string) (validatedImportNode, error)
	walkNode = func(n DeckExportNode, depth int, parentPath, fieldPrefix string) (validatedImportNode, error) {
		totalNodes++
		if totalNodes > MaxImportCollections {
			return validatedImportNode{}, ErrImportLimitExceeded
		}
		if depth > MaxCollectionDepth {
			return validatedImportNode{}, ErrMaxDepthExceeded
		}
		if depth > maxSubtreeDepth {
			maxSubtreeDepth = depth
		}

		var title string
		if depth == 0 && input.TitleOverride != nil {
			if hasValidTitleOverride {
				title = cleanTitleOverride
			}
		} else {
			var tIssues []ValidationIssue
			title, tIssues = validateTitle(n.Title)
			for _, iss := range tIssues {
				iss.Field = fieldPrefix + ".title"
				appendCappedIssues(&issues, iss)
			}
		}

		deckPath := title
		if deckPath == "" {
			deckPath = strings.TrimSpace(n.Title)
		}
		if parentPath != "" {
			deckPath = parentPath + " / " + deckPath
		}

		desc, dIssues := validateRichDoc(fieldPrefix+".description", n.Description, richtext.LimitsDescription)
		appendCappedIssues(&issues, dIssues...)

		if len(n.Children) > MaxChildrenPerCollection {
			return validatedImportNode{}, ErrChildrenLimitReached
		}

		nodeItemCount := len(n.Items)
		for _, it := range n.Items {
			nodeItemCount += len(it.AttachedItems)
		}
		if nodeItemCount > MaxCollectionItems {
			return validatedImportNode{}, ErrItemsLimitReached
		}
		totalItems += nodeItemCount
		if totalItems > MaxImportTotalItems {
			return validatedImportNode{}, ErrImportLimitExceeded
		}

		var settingsVal sqlSettingsValues
		var settingsIssues []ValidationIssue
		switch {
		case depth == 0 && !hasParentID:
			settingsVal, settingsIssues = resolveRootCreateSettings(settingsToCreateInput(n.Settings, false))
		case depth == 0 && hasParentID:
			// Importing a standalone export under a parent sub-deck inherits the parent tree's
			// locales; ignore root-only locale fields on node 0 while preserving child overrides.
			settingsVal, settingsIssues = resolveChildCreateSettings(settingsToCreateInput(n.Settings, true))
		default:
			settingsVal, settingsIssues = resolveChildCreateSettings(settingsToCreateInput(n.Settings, false))
		}
		for _, iss := range settingsIssues {
			iss.Field = fieldPrefix + "." + iss.Field
			appendCappedIssues(&issues, iss)
		}

		items := make([]validatedImportItem, 0, len(n.Items))
		for idx, it := range n.Items {
			itemPrefix := fmt.Sprintf("%s.items[%d]", fieldPrefix, idx)
			if err := validateEntryRef(it.Entry, itemPrefix); err != nil {
				return validatedImportNode{}, err
			}
			validateOverlayTranslationKeys(it.Overlay, itemPrefix)
			refKey := registerRef(it.Entry, it.Overlay != nil)

			if len(it.AttachedItems) > 0 && it.Entry.Kind != EntryKindKanji {
				appendCappedIssues(&issues, ValidationIssue{
					Field: itemPrefix + ".attachedItems",
					Code:  "collection.item.parent_must_be_kanji",
				})
			}

			attached := make([]validatedImportAttachedItem, 0, len(it.AttachedItems))
			for aIdx, att := range it.AttachedItems {
				attPrefix := fmt.Sprintf("%s.attachedItems[%d]", itemPrefix, aIdx)
				if err := validateEntryRef(att.Entry, attPrefix); err != nil {
					return validatedImportNode{}, err
				}
				validateOverlayTranslationKeys(att.Overlay, attPrefix)
				attRefKey := registerRef(att.Entry, att.Overlay != nil)

				role := att.Role
				switch att.Entry.Kind {
				case EntryKindVocab:
					if role == "" {
						role = ParentRoleVocab
					} else if role != ParentRoleVocab {
						appendCappedIssues(&issues, ValidationIssue{
							Field: attPrefix + ".role",
							Code:  "collection.item.parent_role_invalid",
						})
					}
				case EntryKindRadical, EntryKindKanji:
					switch {
					case role == "":
						role = ParentRoleComponent
					case role == ParentRoleVocab:
						appendCappedIssues(&issues, ValidationIssue{
							Field: attPrefix + ".role",
							Code:  "collection.item.parent_vocab_only",
						})
					case role != ParentRoleComponent:
						appendCappedIssues(&issues, ValidationIssue{
							Field: attPrefix + ".role",
							Code:  "collection.item.parent_role_invalid",
						})
					}
				default:
					if role != "" && !role.Valid() {
						appendCappedIssues(&issues, ValidationIssue{
							Field: attPrefix + ".role",
							Code:  "collection.item.parent_role_invalid",
						})
					}
				}

				attached = append(attached, validatedImportAttachedItem{
					role:        role,
					entry:       att.Entry,
					refKey:      attRefKey,
					overlay:     att.Overlay,
					fieldPrefix: attPrefix,
				})
			}

			items = append(items, validatedImportItem{
				entry:         it.Entry,
				refKey:        refKey,
				overlay:       it.Overlay,
				attachedItems: attached,
				fieldPrefix:   itemPrefix,
			})
		}

		children := make([]validatedImportNode, 0, len(n.Children))
		for cIdx, ch := range n.Children {
			childPrefix := fmt.Sprintf("%s.children[%d]", fieldPrefix, cIdx)
			vChild, err := walkNode(ch, depth+1, deckPath, childPrefix)
			if err != nil {
				return validatedImportNode{}, err
			}
			children = append(children, vChild)
		}

		return validatedImportNode{
			title:       title,
			description: desc,
			settings:    settingsVal,
			deckPath:    deckPath,
			fieldPrefix: fieldPrefix,
			items:       items,
			children:    children,
		}, nil
	}

	root, err := walkNode(input.Payload.Deck, 0, "", "payload.deck")
	if err != nil {
		return validatedImport{}, err
	}

	if len(issues) > 0 {
		return validatedImport{}, &ValidationError{Issues: issues}
	}

	return validatedImport{
		hasParentID:     hasParentID,
		parentPubID:     parentPubID,
		visibility:      vis,
		includeNotes:    input.IncludeNotes,
		policy:          policy,
		deckCount:       totalNodes,
		maxSubtreeDepth: maxSubtreeDepth,
		root:            root,
		uniqueRefs:      uniqueRefs,
		uniqueRefOrder:  uniqueRefOrder,
		overlayRefKeys:  overlayRefKeys,
	}, nil
}

func settingsToCreateInput(s *CollectionSettings, stripRootLocales bool) *CreateSettingsInput {
	if s == nil {
		return nil
	}
	in := &CreateSettingsInput{
		DefaultIncludeComponents: s.DefaultIncludeComponents,
		DefaultSkipEarlierItems:  s.DefaultSkipEarlierItems,
	}
	if !stripRootLocales {
		in.EnabledLocales = s.EnabledLocales
		in.PrimaryLocale = s.PrimaryLocale
	}
	return in
}

func normalizeImportLookupText(s string) string {
	return norm.NFC.String(strings.TrimSpace(s))
}

func clampRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	var b strings.Builder
	b.Grow(min(len(s), maxRunes*4))
	count := 0
	for _, r := range s {
		if count >= maxRunes {
			break
		}
		b.WriteRune(r)
		count++
	}
	return b.String()
}

func canonicalEntryRefKey(ref DeckExportEntryRef) string {
	var b strings.Builder
	b.WriteString(strconv.Quote(string(ref.Kind)))
	b.WriteByte('|')
	b.WriteString(strconv.Quote(normalizeImportLookupText(ref.Slug)))
	b.WriteByte('|')
	b.WriteString(strconv.Quote(normalizeImportLookupText(ref.Character)))
	b.WriteByte('|')
	b.WriteString(strconv.Quote(normalizeImportLookupText(ref.DisplayForm)))
	b.WriteByte('|')
	b.WriteString(strconv.Quote(normalizeImportLookupText(ref.PrimaryReading)))
	if len(ref.Sources) > 0 {
		pairs := make([][2]string, 0, len(ref.Sources))
		for k, v := range ref.Sources {
			pairs = append(pairs, [2]string{normalizeImportLookupText(k), normalizeImportLookupText(v)})
		}
		slices.SortFunc(pairs, func(a, b [2]string) int {
			if c := cmp.Compare(a[0], b[0]); c != 0 {
				return c
			}
			return cmp.Compare(a[1], b[1])
		})
		for _, p := range pairs {
			b.WriteByte('|')
			b.WriteString(strconv.Quote(p[0]))
			b.WriteByte('=')
			b.WriteString(strconv.Quote(p[1]))
		}
	}
	return b.String()
}

func sanitizeImportDisplayText(s string, maxRunes int) string {
	var b strings.Builder
	b.Grow(min(len(s), maxRunes*4))
	count := 0
	for _, r := range s {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			continue
		}
		if count >= maxRunes {
			break
		}
		b.WriteRune(r)
		count++
	}
	return strings.TrimSpace(b.String())
}

func importEntryRefKeyAndLabel(ref DeckExportEntryRef) (string, string) {
	firstSource := func() string {
		if len(ref.Sources) == 0 {
			return ""
		}
		keys := make([]string, 0, len(ref.Sources))
		for k := range ref.Sources {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			sk := normalizeImportLookupText(k)
			val := normalizeImportLookupText(ref.Sources[k])
			if sk != "" && val != "" {
				return sk + ":" + val
			}
		}
		return ""
	}

	slug := normalizeImportLookupText(ref.Slug)
	char := normalizeImportLookupText(ref.Character)
	form := normalizeImportLookupText(ref.DisplayForm)
	reading := normalizeImportLookupText(ref.PrimaryReading)

	switch ref.Kind {
	case EntryKindRadical:
		key := slug
		if key == "" {
			key = char
		}
		if key == "" {
			key = firstSource()
		}
		label := char
		if label == "" {
			label = slug
		}
		if label == "" {
			label = key
		}
		return sanitizeImportDisplayText(key, maxImportUnresolvedTextRunes), sanitizeImportDisplayText(label, maxImportUnresolvedTextRunes)
	case EntryKindKanji:
		key := char
		if key == "" {
			key = firstSource()
		}
		clamped := sanitizeImportDisplayText(key, maxImportUnresolvedTextRunes)
		return clamped, clamped
	case EntryKindVocab:
		label := form
		if label != "" && reading != "" {
			label = form + " (" + reading + ")"
		} else if label == "" {
			label = reading
		}
		key := firstSource()
		if key == "" {
			key = label
		}
		if label == "" {
			label = key
		}
		return sanitizeImportDisplayText(key, maxImportUnresolvedTextRunes), sanitizeImportDisplayText(label, maxImportUnresolvedTextRunes)
	default:
		key := firstSource()
		for _, candidate := range []string{char, slug, form, string(ref.Kind)} {
			if key == "" && candidate != "" {
				key = candidate
			}
		}
		clamped := sanitizeImportDisplayText(key, maxImportUnresolvedTextRunes)
		return clamped, clamped
	}
}

// resolveImportEntries batch-resolves portable entry refs against the local lexicon using
// dictionary-agnostic source identifiers first, then kind-specific natural keys.
func resolveImportEntries(
	ctx context.Context,
	q *sqlcgen.Queries,
	refs map[string]DeckExportEntryRef,
	refOrder []string,
) (map[string]resolvedEntryMatch, error) {
	results := make(map[string]resolvedEntryMatch, len(refs))
	if len(refOrder) == 0 {
		return results, nil
	}

	// 1. Collect all (source_key, external_id) pairs grouped by source_key.
	extIDsBySource := make(map[string]map[string]struct{})
	for _, refKey := range refOrder {
		ref := refs[refKey]
		if !ref.Kind.Valid() {
			results[refKey] = resolvedEntryMatch{reason: UnresolvedReasonUnsupportedKind}
			continue
		}
		for sk, extID := range ref.Sources {
			sk = normalizeImportLookupText(sk)
			extID = normalizeImportLookupText(extID)
			if sk == "" || extID == "" {
				continue
			}
			if extIDsBySource[sk] == nil {
				extIDsBySource[sk] = make(map[string]struct{})
			}
			extIDsBySource[sk][extID] = struct{}{}
		}
	}

	type sourceLookupKey struct {
		sourceKey  string
		externalID string
	}
	entryIDBySource := make(map[sourceLookupKey]int64)
	candidateEntryIDs := make([]int64, 0)
	seenCandidateIDs := make(map[int64]struct{})

	sourceKeys := make([]string, 0, len(extIDsBySource))
	for sk := range extIDsBySource {
		sourceKeys = append(sourceKeys, sk)
	}
	slices.Sort(sourceKeys)

	for _, sk := range sourceKeys {
		extIDs := make([]string, 0, len(extIDsBySource[sk]))
		for extID := range extIDsBySource[sk] {
			extIDs = append(extIDs, extID)
		}
		slices.Sort(extIDs)

		for chunk := range slices.Chunk(extIDs, exportSQLChunkSize) {
			rows, err := q.ListEntrySourcesByExternalIDs(ctx, sqlcgen.ListEntrySourcesByExternalIDsParams{
				SourceKey:   sk,
				ExternalIds: chunk,
			})
			if err != nil {
				return nil, fmt.Errorf("collections: lookup entry sources (%s): %w", sk, err)
			}
			for _, row := range rows {
				entryIDBySource[sourceLookupKey{sourceKey: sk, externalID: row.ExternalID}] = row.EntryID
				if _, exists := seenCandidateIDs[row.EntryID]; !exists {
					seenCandidateIDs[row.EntryID] = struct{}{}
					candidateEntryIDs = append(candidateEntryIDs, row.EntryID)
				}
			}
		}
	}

	// Verify entry kinds for all source-matched candidates.
	kindByCandidateID := make(map[int64]EntryKind, len(candidateEntryIDs))
	for chunk := range slices.Chunk(candidateEntryIDs, exportSQLChunkSize) {
		rows, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: verify source entry kinds: %w", err)
		}
		for _, row := range rows {
			kindByCandidateID[row.ID] = EntryKind(row.Kind)
		}
	}

	// Apply source resolution and collect refs needing kind-specific fallback.
	fallbackRadicalSlugs := make(map[string]struct{})
	fallbackRadicalChars := make(map[string]struct{})
	fallbackKanjiChars := make(map[string]struct{})
	fallbackVocabForms := make(map[string]struct{})
	needsFallback := make([]string, 0)

	for _, refKey := range refOrder {
		if _, done := results[refKey]; done {
			continue
		}
		ref := refs[refKey]

		if len(ref.Sources) > 0 {
			matched := make(map[int64]struct{})
			refSourceKeys := make([]string, 0, len(ref.Sources))
			for sk := range ref.Sources {
				refSourceKeys = append(refSourceKeys, sk)
			}
			slices.Sort(refSourceKeys)
			for _, sk := range refSourceKeys {
				cleanSK := normalizeImportLookupText(sk)
				cleanExt := normalizeImportLookupText(ref.Sources[sk])
				if cleanSK == "" || cleanExt == "" {
					continue
				}
				if eid, ok := entryIDBySource[sourceLookupKey{sourceKey: cleanSK, externalID: cleanExt}]; ok {
					if kindByCandidateID[eid] == ref.Kind {
						matched[eid] = struct{}{}
					}
				}
			}
			if len(matched) > 1 {
				results[refKey] = resolvedEntryMatch{reason: UnresolvedReasonAmbiguous}
				continue
			}
			if len(matched) == 1 {
				for eid := range matched {
					results[refKey] = resolvedEntryMatch{
						found:   true,
						entryID: eid,
						kind:    ref.Kind,
					}
				}
				continue
			}
		}

		needsFallback = append(needsFallback, refKey)
		switch ref.Kind {
		case EntryKindRadical:
			if slug := normalizeImportLookupText(ref.Slug); slug != "" {
				fallbackRadicalSlugs[slug] = struct{}{}
			}
			if ch := normalizeImportLookupText(ref.Character); ch != "" {
				fallbackRadicalChars[ch] = struct{}{}
			}
		case EntryKindKanji:
			if ch := normalizeImportLookupText(ref.Character); ch != "" {
				fallbackKanjiChars[ch] = struct{}{}
			}
		case EntryKindVocab:
			if form := normalizeImportLookupText(ref.DisplayForm); form != "" {
				fallbackVocabForms[form] = struct{}{}
			}
		}
	}

	// 2. Kind-specific batch fallback lookups.
	radicalBySlug := make(map[string]int64, len(fallbackRadicalSlugs))
	if len(fallbackRadicalSlugs) > 0 {
		slugs := make([]string, 0, len(fallbackRadicalSlugs))
		for s := range fallbackRadicalSlugs {
			slugs = append(slugs, s)
		}
		slices.Sort(slugs)
		for chunk := range slices.Chunk(slugs, exportSQLChunkSize) {
			rows, err := q.ListRadicalsBySlugs(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: lookup radicals by slug: %w", err)
			}
			for _, row := range rows {
				radicalBySlug[row.Slug] = row.ID
			}
		}
	}

	radicalsByChar := make(map[string][]int64, len(fallbackRadicalChars))
	if len(fallbackRadicalChars) > 0 {
		chars := make([]sql.NullString, 0, len(fallbackRadicalChars))
		charStrings := make([]string, 0, len(fallbackRadicalChars))
		for c := range fallbackRadicalChars {
			charStrings = append(charStrings, c)
		}
		slices.Sort(charStrings)
		for _, c := range charStrings {
			chars = append(chars, sql.NullString{String: c, Valid: true})
		}
		for chunk := range slices.Chunk(chars, exportSQLChunkSize) {
			rows, err := q.ListRadicalsByCharacters(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: lookup radicals by character: %w", err)
			}
			for _, row := range rows {
				if row.Character.Valid {
					radicalsByChar[row.Character.String] = append(radicalsByChar[row.Character.String], row.ID)
				}
			}
		}
	}

	kanjiByChar := make(map[string]int64, len(fallbackKanjiChars))
	if len(fallbackKanjiChars) > 0 {
		chars := make([]string, 0, len(fallbackKanjiChars))
		for c := range fallbackKanjiChars {
			chars = append(chars, c)
		}
		slices.Sort(chars)
		for chunk := range slices.Chunk(chars, exportSQLChunkSize) {
			rows, err := q.ListKanjiByCharacters(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: lookup kanji by character: %w", err)
			}
			for _, row := range rows {
				kanjiByChar[row.Character] = row.ID
			}
		}
	}

	vocabByForm := make(map[string][]sqlcgen.ListVocabByDisplayFormsRow, len(fallbackVocabForms))
	if len(fallbackVocabForms) > 0 {
		forms := make([]string, 0, len(fallbackVocabForms))
		for f := range fallbackVocabForms {
			forms = append(forms, f)
		}
		slices.Sort(forms)
		for chunk := range slices.Chunk(forms, exportSQLChunkSize) {
			rows, err := q.ListVocabByDisplayForms(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: lookup vocab by display form: %w", err)
			}
			for _, row := range rows {
				vocabByForm[row.DisplayForm] = append(vocabByForm[row.DisplayForm], row)
			}
		}
	}

	for _, refKey := range needsFallback {
		ref := refs[refKey]
		switch ref.Kind {
		case EntryKindRadical:
			if slug := normalizeImportLookupText(ref.Slug); slug != "" {
				if eid, ok := radicalBySlug[slug]; ok {
					results[refKey] = resolvedEntryMatch{found: true, entryID: eid, kind: EntryKindRadical}
					continue
				}
			}
			if ch := normalizeImportLookupText(ref.Character); ch != "" {
				matches := radicalsByChar[ch]
				switch len(matches) {
				case 1:
					results[refKey] = resolvedEntryMatch{found: true, entryID: matches[0], kind: EntryKindRadical}
					continue
				case 0:
					// fall through to not_found
				default:
					results[refKey] = resolvedEntryMatch{reason: UnresolvedReasonAmbiguous}
					continue
				}
			}
			results[refKey] = resolvedEntryMatch{reason: UnresolvedReasonNotFound}

		case EntryKindKanji:
			if ch := normalizeImportLookupText(ref.Character); ch != "" {
				if eid, ok := kanjiByChar[ch]; ok {
					results[refKey] = resolvedEntryMatch{found: true, entryID: eid, kind: EntryKindKanji}
					continue
				}
			}
			results[refKey] = resolvedEntryMatch{reason: UnresolvedReasonNotFound}

		case EntryKindVocab:
			form := normalizeImportLookupText(ref.DisplayForm)
			if form == "" {
				results[refKey] = resolvedEntryMatch{reason: UnresolvedReasonNotFound}
				continue
			}
			candidates := vocabByForm[form]
			reading := normalizeImportLookupText(ref.PrimaryReading)
			matched := make([]int64, 0, len(candidates))
			for _, cand := range candidates {
				if reading == "" || cand.PrimaryReading == reading {
					matched = append(matched, cand.ID)
				}
			}
			switch len(matched) {
			case 1:
				results[refKey] = resolvedEntryMatch{found: true, entryID: matched[0], kind: EntryKindVocab}
			case 0:
				results[refKey] = resolvedEntryMatch{reason: UnresolvedReasonNotFound}
			default:
				results[refKey] = resolvedEntryMatch{reason: UnresolvedReasonAmbiguous}
			}
		}
	}

	return results, nil
}

// loadCanonicalEntriesForImport batch-loads canonical readings and meanings for all
// resolved entries carrying non-nil overlays using chunked queries (no per-entry N+1).
func loadCanonicalEntriesForImport(
	ctx context.Context,
	q *sqlcgen.Queries,
	resolvedByRef map[string]resolvedEntryMatch,
	overlayRefKeys map[string]struct{},
) (map[int64]entryoverlay.CanonicalEntry, error) {
	out := make(map[int64]entryoverlay.CanonicalEntry, len(overlayRefKeys))
	if len(overlayRefKeys) == 0 {
		return out, nil
	}

	seen := make(map[int64]struct{}, len(overlayRefKeys))
	var radicalIDs, kanjiIDs, vocabIDs []int64
	for refKey := range overlayRefKeys {
		match, ok := resolvedByRef[refKey]
		if !ok || !match.found {
			continue
		}
		if _, dup := seen[match.entryID]; dup {
			continue
		}
		seen[match.entryID] = struct{}{}
		switch match.kind {
		case EntryKindRadical:
			radicalIDs = append(radicalIDs, match.entryID)
			out[match.entryID] = entryoverlay.CanonicalEntry{Kind: entryoverlay.EntryKindRadical}
		case EntryKindKanji:
			kanjiIDs = append(kanjiIDs, match.entryID)
			out[match.entryID] = entryoverlay.CanonicalEntry{Kind: entryoverlay.EntryKindKanji}
		case EntryKindVocab:
			vocabIDs = append(vocabIDs, match.entryID)
			out[match.entryID] = entryoverlay.CanonicalEntry{Kind: entryoverlay.EntryKindVocab}
		}
	}

	slices.Sort(radicalIDs)
	for chunk := range slices.Chunk(radicalIDs, exportSQLChunkSize) {
		rows, err := q.ListRadicalTranslationsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: batch list radical translations for import: %w", err)
		}
		for _, tr := range rows {
			if tr.Name == "" {
				continue
			}
			c := out[tr.RadicalID]
			c.Meanings = append(c.Meanings, entryoverlay.CanonicalMeaning{
				Locale:    tr.Locale,
				Meaning:   tr.Name,
				IsPrimary: true,
				SortOrder: len(c.Meanings),
			})
			out[tr.RadicalID] = c
		}
	}

	slices.Sort(kanjiIDs)
	for chunk := range slices.Chunk(kanjiIDs, exportSQLChunkSize) {
		rRows, err := q.ListKanjiReadingsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: batch list kanji readings for import: %w", err)
		}
		for _, r := range rRows {
			c := out[r.KanjiID]
			c.Readings = append(c.Readings, entryoverlay.CanonicalReading{
				ReadingType: entryoverlay.ReadingType(r.ReadingType),
				Reading:     r.Reading,
				Okurigana:   r.Okurigana,
				IsPrimary:   r.IsPrimary != 0,
				IsJoyo:      r.IsJoyo != 0,
				SortOrder:   int(r.SortOrder),
			})
			out[r.KanjiID] = c
		}

		mRows, err := q.ListKanjiMeaningsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: batch list kanji meanings for import: %w", err)
		}
		for _, m := range mRows {
			c := out[m.KanjiID]
			c.Meanings = append(c.Meanings, entryoverlay.CanonicalMeaning{
				Locale:    m.Locale,
				Meaning:   m.Meaning,
				IsPrimary: m.IsPrimary != 0,
				SortOrder: int(m.SortOrder),
			})
			out[m.KanjiID] = c
		}
	}

	slices.Sort(vocabIDs)
	for chunk := range slices.Chunk(vocabIDs, exportSQLChunkSize) {
		vRows, err := q.ListVocabByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: batch list vocab for import: %w", err)
		}
		usuallyKanaByID := make(map[int64]bool, len(vRows))
		for _, v := range vRows {
			usuallyKanaByID[v.ID] = v.UsuallyKana != 0
		}

		rRows, err := q.ListVocabReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: batch list vocab readings for import: %w", err)
		}
		for _, r := range rRows {
			if r.IsSearchOnly != 0 {
				continue
			}
			if !usuallyKanaByID[r.VocabID] && r.NoKanji != 0 {
				continue
			}
			c := out[r.VocabID]
			c.Readings = append(c.Readings, entryoverlay.CanonicalReading{
				ReadingType: entryoverlay.ReadingTypeVocab,
				Reading:     r.Reading,
				Okurigana:   "",
				IsPrimary:   r.IsPrimary != 0,
				SortOrder:   int(r.SortOrder),
			})
			out[r.VocabID] = c
		}

		gRows, err := q.ListVocabSenseGlossesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: batch list vocab glosses for import: %w", err)
		}
		type vocabLocKey struct {
			vocabID int64
			locale  string
		}
		minSenseByVocabLoc := make(map[vocabLocKey]int64, len(chunk)*2)
		for _, g := range gRows {
			k := vocabLocKey{vocabID: g.VocabID, locale: g.Locale}
			if cur, ok := minSenseByVocabLoc[k]; !ok || g.SenseSortOrder < cur {
				minSenseByVocabLoc[k] = g.SenseSortOrder
			}
		}
		type vocabGlossKey struct {
			vocabID int64
			rule    entryoverlay.MeaningRule
		}
		seenGloss := make(map[vocabGlossKey]struct{}, len(gRows))
		for _, g := range gRows {
			normGloss := entryoverlay.NormalizeKey(g.Gloss)
			if normGloss == "" {
				continue
			}
			gk := vocabGlossKey{
				vocabID: g.VocabID,
				rule:    entryoverlay.MeaningRule{Locale: g.Locale, MeaningNorm: normGloss},
			}
			if _, dup := seenGloss[gk]; dup {
				continue
			}
			seenGloss[gk] = struct{}{}
			c := out[g.VocabID]
			c.Meanings = append(c.Meanings, entryoverlay.CanonicalMeaning{
				Locale:    g.Locale,
				Meaning:   g.Gloss,
				IsPrimary: g.SenseSortOrder == minSenseByVocabLoc[vocabLocKey{vocabID: g.VocabID, locale: g.Locale}] && g.IsExpl == 0,
				SortOrder: len(c.Meanings),
			})
			out[g.VocabID] = c
		}
	}

	return out, nil
}

func (s *Service) planImport(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	validated validatedImport,
) (importPlan, error) {
	var targetEnabledLocales []string

	if !validated.hasParentID {
		if err := authz.CanCreateCollection(actor, validated.visibility); err != nil {
			return importPlan{}, err
		}
		ownedCount, err := q.CountOwnedRootCollections(ctx, actor.UserID.Int64())
		if err != nil {
			return importPlan{}, fmt.Errorf("collections: count owned root collections for import: %w", err)
		}
		if ownedCount >= MaxOwnedRootCollectionsPerUser {
			return importPlan{}, ErrCollectionLimitReached
		}
		targetEnabledLocales = slices.Clone(validated.root.settings.enabledLocales)
	} else {
		pRes, err := resolveCollectionAccess(ctx, q, actor, validated.parentPubID)
		if err != nil {
			return importPlan{}, err
		}
		if err := authz.CanEditCollection(actor, pRes.access); err != nil {
			return importPlan{}, err
		}
		if pRes.depth+1+validated.maxSubtreeDepth > MaxCollectionDepth {
			return importPlan{}, ErrMaxDepthExceeded
		}
		childCount, err := q.CountChildCollections(ctx, pRes.target.ID)
		if err != nil {
			return importPlan{}, fmt.Errorf("collections: count child collections for import: %w", err)
		}
		if childCount >= MaxChildrenPerCollection {
			return importPlan{}, ErrChildrenLimitReached
		}
		targetEnabledLocales = slices.Clone(pRes.effective.EnabledLocales)
	}

	resolvedByRef, err := resolveImportEntries(ctx, q, validated.uniqueRefs, validated.uniqueRefOrder)
	if err != nil {
		return importPlan{}, err
	}

	canonicalByEntryID, err := loadCanonicalEntriesForImport(ctx, q, resolvedByRef, validated.overlayRefKeys)
	if err != nil {
		return importPlan{}, err
	}

	// Batch-load parent-child lexicon link sets for attachment invariant verification.
	var (
		attachedVocabIDs   []int64
		compParentKanjiIDs []int64
		compRadicalIDs     []int64
	)
	seenAttVocab := make(map[int64]struct{})
	seenCompParent := make(map[int64]struct{})
	seenCompRad := make(map[int64]struct{})
	var collectAttachmentChecks func(vNode validatedImportNode)
	collectAttachmentChecks = func(vNode validatedImportNode) {
		for _, it := range vNode.items {
			pMatch := resolvedByRef[it.refKey]
			if !pMatch.found || pMatch.kind != EntryKindKanji {
				continue
			}
			for _, att := range it.attachedItems {
				aMatch := resolvedByRef[att.refKey]
				if !aMatch.found {
					continue
				}
				switch att.role {
				case ParentRoleVocab:
					if aMatch.kind == EntryKindVocab {
						if _, dup := seenAttVocab[aMatch.entryID]; !dup {
							seenAttVocab[aMatch.entryID] = struct{}{}
							attachedVocabIDs = append(attachedVocabIDs, aMatch.entryID)
						}
					}
				case ParentRoleComponent:
					if _, dup := seenCompParent[pMatch.entryID]; !dup {
						seenCompParent[pMatch.entryID] = struct{}{}
						compParentKanjiIDs = append(compParentKanjiIDs, pMatch.entryID)
					}
					if aMatch.kind == EntryKindRadical {
						if _, dup := seenCompRad[aMatch.entryID]; !dup {
							seenCompRad[aMatch.entryID] = struct{}{}
							compRadicalIDs = append(compRadicalIDs, aMatch.entryID)
						}
					}
				}
			}
		}
		for _, ch := range vNode.children {
			collectAttachmentChecks(ch)
		}
	}
	collectAttachmentChecks(validated.root)

	vkSetByVocab, err := loadVocabKanjiIDSet(ctx, q, attachedVocabIDs)
	if err != nil {
		return importPlan{}, err
	}
	validCompsByParent, eqKanjiByRad, err := loadKanjiValidComponentIDSet(ctx, q, compParentKanjiIDs, compRadicalIDs)
	if err != nil {
		return importPlan{}, err
	}

	unresolvedItems := make([]DeckImportUnresolvedItem, 0)
	warnings := make([]DeckImportWarning, 0)
	var validationIssues []ValidationIssue
	var importedItemCount int
	var skippedDuplicateCount int

	type droppedLocaleKey struct {
		nodeKey string
		locale  string
	}
	warnedDroppedLocales := make(map[droppedLocaleKey]bool)

	normalizeOverlay := func(
		ovPtr *entryoverlay.DeckOverlay,
		entryID int64,
		nodeKey string,
		deckPath string,
		itemLabel string,
		itemFieldPrefix string,
	) (entryoverlay.DeckOverlay, bool, error) {
		if ovPtr == nil {
			return entryoverlay.DeckOverlay{
				ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
			}, false, nil
		}

		ov := *ovPtr
		if !validated.includeNotes {
			ov.Note = nil
		}

		if len(ov.Translations) > 0 {
			filtered := make(map[string]entryoverlay.DeckLocaleOverlay, len(ov.Translations))
			locs := make([]string, 0, len(ov.Translations))
			for loc := range ov.Translations {
				locs = append(locs, loc)
			}
			slices.Sort(locs)
			for _, loc := range locs {
				tr := ov.Translations[loc]
				if !slices.Contains(targetEnabledLocales, loc) {
					if !tr.IsEmpty() || !entryoverlay.SupportedLocale(strings.ToLower(strings.TrimSpace(loc))) {
						wk := droppedLocaleKey{nodeKey: nodeKey, locale: loc}
						if !warnedDroppedLocales[wk] {
							warnedDroppedLocales[wk] = true
							warnings = append(warnings, DeckImportWarning{
								Code:     ImportWarningOverlayLocaleDropped,
								DeckPath: deckPath,
								Detail:   sanitizeImportDisplayText(loc, maxImportWarningDetailRunes),
							})
						}
					}
					continue
				}
				filtered[loc] = tr
			}
			ov.Translations = filtered
		}

		canonical := canonicalByEntryID[entryID]

		if validated.policy == UnresolvedEntryPolicySkip {
			var pruned bool
			ov, pruned = pruneStaleOverlayRules(ov, canonical)
			if pruned {
				warnings = append(warnings, DeckImportWarning{
					Code:     ImportWarningOverlayRulePruned,
					DeckPath: deckPath,
					Detail:   sanitizeImportDisplayText(itemLabel, maxImportWarningDetailRunes),
				})
			}
		}

		if ov.IsEmpty(targetEnabledLocales...) {
			return entryoverlay.DeckOverlay{
				ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
			}, false, nil
		}

		normalized, valErr := entryoverlay.NormalizeAndValidateDeck(ov, canonical, targetEnabledLocales)
		if valErr != nil {
			if ve, ok := errors.AsType[*entryoverlay.ValidationError](valErr); ok {
				for _, iss := range ve.Issues {
					field := itemFieldPrefix + ".overlay"
					if iss.Field != "" {
						field += "." + iss.Field
					}
					appendCappedIssues(&validationIssues, ValidationIssue{
						Field:  field,
						Code:   iss.Code,
						Params: iss.Params,
					})
				}
				return entryoverlay.DeckOverlay{}, false, nil
			}
			return entryoverlay.DeckOverlay{}, false, valErr
		}

		if normalized.IsEmpty(targetEnabledLocales...) {
			return entryoverlay.DeckOverlay{
				ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
			}, false, nil
		}
		return normalized, true, nil
	}

	var planNode func(vNode validatedImportNode) (plannedImportNode, error)
	planNode = func(vNode validatedImportNode) (plannedImportNode, error) {
		topOrder := make([]int64, 0, len(vNode.items))
		topItemByID := make(map[int64]plannedImportItem, len(vNode.items))
		attachedByParent := make(map[int64][]plannedImportItem)
		seenInNode := make(map[int64]bool, len(vNode.items))
		topLevelInNode := make(map[int64]bool, len(vNode.items))

		addTopLevel := func(item plannedImportItem) {
			topOrder = append(topOrder, item.entryID)
			topItemByID[item.entryID] = item
			topLevelInNode[item.entryID] = true
		}

		recordUnresolved := func(ref DeckExportEntryRef, reason UnresolvedEntryReason, field string) {
			key, label := importEntryRefKeyAndLabel(ref)
			unresolvedItems = append(unresolvedItems, DeckImportUnresolvedItem{
				DeckPath: vNode.deckPath,
				Kind:     ref.Kind,
				Key:      key,
				Label:    label,
				Reason:   reason,
			})
			if validated.policy == UnresolvedEntryPolicyFail {
				appendCappedIssues(&validationIssues, ValidationIssue{
					Field: field,
					Code:  "collection.import.entry_unresolved",
					Params: map[string]any{
						"kind":   string(ref.Kind),
						"key":    key,
						"reason": string(reason),
					},
				})
			}
		}

		for _, it := range vNode.items {
			match := resolvedByRef[it.refKey]
			if !match.found {
				recordUnresolved(it.entry, match.reason, it.fieldPrefix+".entry")

				promoted := 0
				for _, att := range it.attachedItems {
					attMatch := resolvedByRef[att.refKey]
					if !attMatch.found {
						recordUnresolved(att.entry, attMatch.reason, att.fieldPrefix+".entry")
						continue
					}
					if seenInNode[attMatch.entryID] {
						skippedDuplicateCount++
						continue
					}
					seenInNode[attMatch.entryID] = true

					_, attLabel := importEntryRefKeyAndLabel(att.entry)
					ov, hasOv, err := normalizeOverlay(att.overlay, attMatch.entryID, vNode.fieldPrefix, vNode.deckPath, attLabel, att.fieldPrefix)
					if err != nil {
						return plannedImportNode{}, err
					}
					addTopLevel(plannedImportItem{
						entryID:    attMatch.entryID,
						overlay:    ov,
						hasOverlay: hasOv,
					})
					importedItemCount++
					promoted++
				}

				if promoted > 0 && validated.policy == UnresolvedEntryPolicySkip {
					_, parentLabel := importEntryRefKeyAndLabel(it.entry)
					warnings = append(warnings, DeckImportWarning{
						Code:     ImportWarningDetachedChildrenPromoted,
						DeckPath: vNode.deckPath,
						Detail:   sanitizeImportDisplayText(parentLabel, maxImportWarningDetailRunes),
					})
				}
				continue
			}

			parentEntryID := match.entryID
			if seenInNode[parentEntryID] {
				skippedDuplicateCount++
			} else {
				seenInNode[parentEntryID] = true

				_, label := importEntryRefKeyAndLabel(it.entry)
				ov, hasOv, err := normalizeOverlay(it.overlay, parentEntryID, vNode.fieldPrefix, vNode.deckPath, label, it.fieldPrefix)
				if err != nil {
					return plannedImportNode{}, err
				}
				addTopLevel(plannedImportItem{
					entryID:    parentEntryID,
					overlay:    ov,
					hasOverlay: hasOv,
				})
				importedItemCount++
			}

			promotedChildren := 0
			for _, att := range it.attachedItems {
				attMatch := resolvedByRef[att.refKey]
				if !attMatch.found {
					recordUnresolved(att.entry, attMatch.reason, att.fieldPrefix+".entry")
					continue
				}
				if seenInNode[attMatch.entryID] {
					skippedDuplicateCount++
					continue
				}
				seenInNode[attMatch.entryID] = true

				_, attLabel := importEntryRefKeyAndLabel(att.entry)
				ov, hasOv, err := normalizeOverlay(att.overlay, attMatch.entryID, vNode.fieldPrefix, vNode.deckPath, attLabel, att.fieldPrefix)
				if err != nil {
					return plannedImportNode{}, err
				}

				if topLevelInNode[parentEntryID] {
					linkOK := true
					mismatchCode := ""
					switch att.role {
					case ParentRoleVocab:
						if !vkSetByVocab[attMatch.entryID][parentEntryID] {
							linkOK = false
							mismatchCode = "collection.item.parent_kanji_not_in_vocab"
						}
					case ParentRoleComponent:
						if !isValidComponentOfKanji(attMatch.entryID, attMatch.kind, parentEntryID, validCompsByParent, eqKanjiByRad) {
							linkOK = false
							mismatchCode = "collection.item.parent_component_mismatch"
						}
					}
					if !linkOK {
						if validated.policy == UnresolvedEntryPolicyFail {
							appendCappedIssues(&validationIssues, ValidationIssue{
								Field: att.fieldPrefix + ".entry",
								Code:  mismatchCode,
							})
							continue
						}
						addTopLevel(plannedImportItem{
							entryID:    attMatch.entryID,
							overlay:    ov,
							hasOverlay: hasOv,
						})
						promotedChildren++
						importedItemCount++
						continue
					}

					attachedByParent[parentEntryID] = append(attachedByParent[parentEntryID], plannedImportItem{
						entryID:       attMatch.entryID,
						parentEntryID: sql.NullInt64{Int64: parentEntryID, Valid: true},
						parentRole:    sql.NullString{String: string(att.role), Valid: true},
						overlay:       ov,
						hasOverlay:    hasOv,
					})
				} else {
					addTopLevel(plannedImportItem{
						entryID:    attMatch.entryID,
						overlay:    ov,
						hasOverlay: hasOv,
					})
					promotedChildren++
				}
				importedItemCount++
			}

			if promotedChildren > 0 && validated.policy == UnresolvedEntryPolicySkip {
				_, parentLabel := importEntryRefKeyAndLabel(it.entry)
				warnings = append(warnings, DeckImportWarning{
					Code:     ImportWarningDetachedChildrenPromoted,
					DeckPath: vNode.deckPath,
					Detail:   clampRunes(parentLabel, maxImportWarningDetailRunes),
				})
			}
		}

		// Flatten top-level items with their attached children strictly contiguous,
		// assigning dense sort_order = 0..N-1.
		plannedItems := make([]plannedImportItem, 0, len(seenInNode))
		for _, topID := range topOrder {
			top := topItemByID[topID]
			top.sortOrder = int64(len(plannedItems))
			plannedItems = append(plannedItems, top)
			for _, att := range attachedByParent[topID] {
				att.sortOrder = int64(len(plannedItems))
				plannedItems = append(plannedItems, att)
			}
		}

		plannedChildren := make([]plannedImportNode, 0, len(vNode.children))
		for _, ch := range vNode.children {
			pChild, err := planNode(ch)
			if err != nil {
				return plannedImportNode{}, err
			}
			plannedChildren = append(plannedChildren, pChild)
		}

		return plannedImportNode{
			title:       vNode.title,
			description: vNode.description,
			settings:    vNode.settings,
			items:       plannedItems,
			children:    plannedChildren,
		}, nil
	}

	plannedRoot, err := planNode(validated.root)
	if err != nil {
		return importPlan{}, err
	}

	if len(validationIssues) > 0 {
		return importPlan{}, &ValidationError{Issues: validationIssues}
	}

	return importPlan{
		visibility:            validated.visibility,
		targetEnabledLocales:  targetEnabledLocales,
		root:                  plannedRoot,
		deckCount:             validated.deckCount,
		importedItemCount:     importedItemCount,
		skippedDuplicateCount: skippedDuplicateCount,
		unresolvedItems:       unresolvedItems,
		warnings:              warnings,
	}, nil
}

func pruneStaleOverlayRules(ov entryoverlay.DeckOverlay, canonical entryoverlay.CanonicalEntry) (entryoverlay.DeckOverlay, bool) {
	pruned := false

	if canonical.Kind == entryoverlay.EntryKindRadical {
		if ov.ReadingSelectionMode != "" && ov.ReadingSelectionMode != entryoverlay.SelectionAllExceptHidden {
			ov.ReadingSelectionMode = entryoverlay.SelectionAllExceptHidden
			pruned = true
		}
		if len(ov.ReadingRules) > 0 {
			ov.ReadingRules = nil
			pruned = true
		}
		if len(ov.CustomReadings) > 0 {
			ov.CustomReadings = nil
			pruned = true
		}
	} else if len(ov.ReadingRules) > 0 {
		hadReadingRules := true
		knownReadings := make(map[entryoverlay.ReadingKey]struct{}, len(canonical.Readings))
		for _, r := range canonical.Readings {
			knownReadings[entryoverlay.ReadingKey{
				ReadingType: r.ReadingType,
				Reading:     norm.NFC.String(strings.TrimSpace(r.Reading)),
				Okurigana:   norm.NFC.String(strings.TrimSpace(r.Okurigana)),
			}] = struct{}{}
		}
		kept := make([]entryoverlay.ReadingKey, 0, len(ov.ReadingRules))
		for _, rr := range ov.ReadingRules {
			key := entryoverlay.ReadingKey{
				ReadingType: rr.ReadingType,
				Reading:     norm.NFC.String(strings.TrimSpace(rr.Reading)),
				Okurigana:   norm.NFC.String(strings.TrimSpace(rr.Okurigana)),
			}
			if _, ok := knownReadings[key]; !ok {
				pruned = true
				continue
			}
			kept = append(kept, rr)
		}
		ov.ReadingRules = kept
		if ov.ReadingSelectionMode == entryoverlay.SelectionSelectedOnly && hadReadingRules && len(ov.ReadingRules) == 0 && len(ov.CustomReadings) == 0 {
			ov.ReadingSelectionMode = entryoverlay.SelectionAllExceptHidden
		}
	}

	if len(ov.Translations) > 0 {
		knownMeaningsByLocale := make(map[string]map[string]struct{})
		for _, m := range canonical.Meanings {
			loc := strings.TrimSpace(m.Locale)
			if knownMeaningsByLocale[loc] == nil {
				knownMeaningsByLocale[loc] = make(map[string]struct{})
			}
			knownMeaningsByLocale[loc][entryoverlay.NormalizeKey(m.Meaning)] = struct{}{}
		}

		nextTranslations := make(map[string]entryoverlay.DeckLocaleOverlay, len(ov.Translations))
		for loc, tr := range ov.Translations {
			if len(tr.MeaningRules) > 0 {
				hadMeaningRules := true
				known := knownMeaningsByLocale[loc]
				kept := make([]string, 0, len(tr.MeaningRules))
				for _, mr := range tr.MeaningRules {
					if _, ok := known[entryoverlay.NormalizeKey(mr)]; !ok {
						pruned = true
						continue
					}
					kept = append(kept, mr)
				}
				tr.MeaningRules = kept
				if tr.MeaningSelectionMode == entryoverlay.SelectionSelectedOnly && hadMeaningRules && len(tr.MeaningRules) == 0 && len(tr.Synonyms) == 0 {
					tr.MeaningSelectionMode = entryoverlay.SelectionAllExceptHidden
				}
			}
			nextTranslations[loc] = tr
		}
		ov.Translations = nextTranslations
	}

	return ov, pruned
}

func insertPlannedCollectionItems(
	ctx context.Context,
	q *sqlcgen.Queries,
	collectionID int64,
	items []plannedImportItem,
	addedBy sql.NullInt64,
	nowUnix int64,
) error {
	if len(items) == 0 {
		return nil
	}

	// Insert top-level items before attached children so the composite self-FK
	// (collection_id, parent_entry_id) is satisfied on every row while keeping dense sort_order.
	for _, attachPass := range []bool{false, true} {
		for _, it := range items {
			if it.parentEntryID.Valid != attachPass {
				continue
			}
			rMode := it.overlay.ReadingSelectionMode
			if rMode == "" {
				rMode = entryoverlay.SelectionAllExceptHidden
			}
			if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
				CollectionID:         collectionID,
				EntryID:              it.entryID,
				ParentEntryID:        it.parentEntryID,
				ParentRole:           it.parentRole,
				SortOrder:            it.sortOrder,
				Note:                 it.overlay.Note.MarshalCanonical(),
				ReadingSelectionMode: string(rMode),
				AddedByUserID:        addedBy,
				CreatedAt:            nowUnix,
				UpdatedAt:            nowUnix,
			}); err != nil {
				return fmt.Errorf("collections: insert imported item: %w", err)
			}
		}
	}

	for _, it := range items {
		if !it.hasOverlay {
			continue
		}
		for _, rr := range it.overlay.ReadingRules {
			if err := q.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
				CollectionID: collectionID,
				EntryID:      it.entryID,
				ReadingType:  string(rr.ReadingType),
				Reading:      rr.Reading,
				Okurigana:    rr.Okurigana,
				CreatedAt:    nowUnix,
			}); err != nil {
				return fmt.Errorf("collections: insert imported item reading rule: %w", err)
			}
		}
		for _, cr := range it.overlay.CustomReadings {
			if err := q.InsertCollectionItemOverlayCustomReading(ctx, sqlcgen.InsertCollectionItemOverlayCustomReadingParams{
				CollectionID: collectionID,
				EntryID:      it.entryID,
				ReadingType:  string(cr.ReadingType),
				Reading:      cr.Reading,
				Okurigana:    cr.Okurigana,
				IsPrimary:    boolToInt64(cr.IsPrimary),
				SortOrder:    int64(cr.SortOrder),
				CreatedAt:    nowUnix,
			}); err != nil {
				return fmt.Errorf("collections: insert imported item custom reading: %w", err)
			}
		}

		locs := make([]string, 0, len(it.overlay.Translations))
		for loc := range it.overlay.Translations {
			locs = append(locs, loc)
		}
		slices.Sort(locs)

		for _, loc := range locs {
			tr := it.overlay.Translations[loc]
			if tr.IsEmpty() {
				continue
			}
			mMode := tr.MeaningSelectionMode
			if mMode == "" {
				mMode = entryoverlay.SelectionAllExceptHidden
			}
			if mMode != entryoverlay.SelectionAllExceptHidden || tr.MeaningMnemonic != nil || tr.ReadingMnemonic != nil {
				if err := q.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
					CollectionID:         collectionID,
					EntryID:              it.entryID,
					Locale:               loc,
					MeaningSelectionMode: string(mMode),
					MeaningMnemonic:      tr.MeaningMnemonic.MarshalCanonical(),
					ReadingMnemonic:      tr.ReadingMnemonic.MarshalCanonical(),
					CreatedAt:            nowUnix,
					UpdatedAt:            nowUnix,
				}); err != nil {
					return fmt.Errorf("collections: insert imported item overlay translation: %w", err)
				}
			}
			for i, syn := range tr.Synonyms {
				if err := q.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
					CollectionID: collectionID,
					EntryID:      it.entryID,
					Locale:       loc,
					SynonymNorm:  entryoverlay.NormalizeKey(syn),
					Synonym:      syn,
					SortOrder:    int64(i),
					CreatedAt:    nowUnix,
				}); err != nil {
					return fmt.Errorf("collections: insert imported item overlay synonym: %w", err)
				}
			}
			for _, normKey := range tr.MeaningRules {
				if err := q.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
					CollectionID: collectionID,
					EntryID:      it.entryID,
					Locale:       loc,
					MeaningNorm:  normKey,
					CreatedAt:    nowUnix,
				}); err != nil {
					return fmt.Errorf("collections: insert imported item overlay meaning rule: %w", err)
				}
			}
		}
	}

	return nil
}
