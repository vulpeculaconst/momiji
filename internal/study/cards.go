package study

import (
	"slices"
	"strings"
	"unicode"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
)

// SubjectContext carries everything a CardBuilder needs for a resolved entry.
type SubjectContext struct {
	EntryID                  int64
	EntryPublicID            string
	EntryKind                entryoverlay.EntryKind
	Character                string
	StrokeCount              int
	StrokePaths              []string
	JLPTLevel                *int
	JoyoGrade                *int
	Slug                     string
	JapaneseName             string
	KangxiNumber             *int
	Positions                []string
	OriginKanji              *RadicalOriginKanjiRef
	DisplayForm              string
	PrimaryReading           string
	UsuallyKana              bool
	FuriganaSegments         []FuriganaSegment
	VocabSenses              []VocabSenseRef
	VocabKanji               []VocabKanjiChipRef
	ParentKanjiID            *string
	SourceCollectionID       *int64
	SourceCollectionPublicID string
	SourceCollectionTitle    string
	Effective                entryoverlay.EffectiveDeckResult
	Components               []CardComponentRef
}

// CardBuilder expands a resolved subject into zero or more study cards of one CardType.
type CardBuilder interface {
	CardType() CardType
	Build(subject SubjectContext) []GeneratedCard
}

// BuilderRegistry holds registered CardBuilders keyed by CardType in deterministic registration order.
type BuilderRegistry struct {
	builders map[CardType]CardBuilder
	order    []CardType
}

func NewBuilderRegistry(builders ...CardBuilder) *BuilderRegistry {
	reg := &BuilderRegistry{
		builders: make(map[CardType]CardBuilder, len(builders)),
		order:    make([]CardType, 0, len(builders)),
	}
	for _, b := range builders {
		reg.Register(b)
	}
	return reg
}

func DefaultBuilderRegistry() *BuilderRegistry {
	return NewBuilderRegistry(
		RadicalNamingBuilder{},
		KanjiMeaningBuilder{},
		KanjiReadingBuilder{},
		KanjiWritingBuilder{},
		VocabMeaningBuilder{},
		VocabReadingBuilder{},
	)
}

func (r *BuilderRegistry) Register(b CardBuilder) {
	if b == nil {
		return
	}
	ct := b.CardType()
	if _, exists := r.builders[ct]; !exists {
		r.order = append(r.order, ct)
	}
	r.builders[ct] = b
}

func (r *BuilderRegistry) BuildForSubject(subject SubjectContext, enabled []CardType) []GeneratedCard {
	if r == nil {
		return nil
	}
	types := enabled
	if len(types) == 0 {
		types = r.order
	}
	var out []GeneratedCard
	for _, ct := range types {
		b, ok := r.builders[ct]
		if !ok {
			continue
		}
		out = append(out, b.Build(subject)...)
	}
	return out
}

// RadicalNamingBuilder emits one Naming card per glyph-bearing radical with at least one active name.
type RadicalNamingBuilder struct{}

func (RadicalNamingBuilder) CardType() CardType {
	return CardRadicalNaming
}

func (RadicalNamingBuilder) Build(subject SubjectContext) []GeneratedCard {
	if subject.EntryKind != entryoverlay.EntryKindRadical ||
		strings.TrimSpace(subject.Character) == "" ||
		len(subject.Effective.Meanings) == 0 {
		return nil
	}
	meanings := buildUniqueMeaningItems(subject.Effective.Meanings)
	if len(meanings) == 0 {
		return nil
	}
	positions := slices.Clone(subject.Positions)
	if positions == nil {
		positions = make([]string, 0)
	}
	var originKanji *RadicalOriginKanjiRef
	if subject.OriginKanji != nil {
		okCopy := *subject.OriginKanji
		originKanji = &okCopy
	}
	payload := RadicalNamingPayload{
		Character:             subject.Character,
		Slug:                  subject.Slug,
		JapaneseName:          subject.JapaneseName,
		StrokeCount:           subject.StrokeCount,
		KangxiNumber:          cloneIntPtr(subject.KangxiNumber),
		Positions:             positions,
		OriginKanji:           originKanji,
		ActiveLocale:          subject.Effective.ActiveLocale,
		ResolvedMeaningLocale: subject.Effective.ResolvedMeaningLocale,
		Meanings:              meanings,
		MeaningMnemonic:       subject.Effective.MeaningMnemonic,
		MeaningMnemonicLocale: subject.Effective.MeaningMnemonicLocale,
		MeaningMnemonicSource: subject.Effective.MeaningMnemonicSource,
		DeckNote:              subject.Effective.DeckNote,
		SourceCollectionID:    subject.SourceCollectionPublicID,
		SourceCollectionTitle: subject.SourceCollectionTitle,
	}
	return []GeneratedCard{
		{
			CardType:                 CardRadicalNaming,
			FacetKey:                 "name",
			EntryID:                  subject.EntryID,
			EntryPublicID:            subject.EntryPublicID,
			EntryKind:                subject.EntryKind,
			SourceCollectionID:       cloneInt64Ptr(subject.SourceCollectionID),
			SourceCollectionPublicID: subject.SourceCollectionPublicID,
			PayloadVersion:           PayloadVersionV1,
			Payload:                  payload,
		},
	}
}

// KanjiWritingBuilder emits one Writing card per kanji with KanjiVG stroke paths.
// Strokeless kanji are skipped (no freehand fallback).
type KanjiWritingBuilder struct{}

func (KanjiWritingBuilder) CardType() CardType {
	return CardKanjiWriting
}

func (KanjiWritingBuilder) Build(subject SubjectContext) []GeneratedCard {
	if subject.EntryKind != entryoverlay.EntryKindKanji || len(subject.StrokePaths) == 0 {
		return nil
	}
	strokePaths := slices.Clone(subject.StrokePaths)
	strokeCount := subject.StrokeCount
	if strokeCount <= 0 {
		strokeCount = len(strokePaths)
	}
	meanings := buildUniqueMeaningTexts(subject.Effective.Meanings)
	readings := make([]WritingReadingCue, 0, len(subject.Effective.Readings))
	for _, r := range subject.Effective.Readings {
		readings = append(readings, WritingReadingCue{
			ReadingType: r.ReadingType,
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
		})
	}
	components := slices.Clone(subject.Components)
	if components == nil {
		components = make([]CardComponentRef, 0)
	}
	payload := KanjiWritingPayload{
		Character:             subject.Character,
		StrokeCount:           strokeCount,
		StrokePaths:           strokePaths,
		ActiveLocale:          subject.Effective.ActiveLocale,
		ResolvedMeaningLocale: subject.Effective.ResolvedMeaningLocale,
		Meanings:              meanings,
		Readings:              readings,
		MeaningMnemonic:       subject.Effective.MeaningMnemonic,
		MeaningMnemonicLocale: subject.Effective.MeaningMnemonicLocale,
		MeaningMnemonicSource: subject.Effective.MeaningMnemonicSource,
		DeckNote:              subject.Effective.DeckNote,
		Components:            components,
		JLPTLevel:             cloneIntPtr(subject.JLPTLevel),
		JoyoGrade:             cloneIntPtr(subject.JoyoGrade),
		SourceCollectionID:    subject.SourceCollectionPublicID,
		SourceCollectionTitle: subject.SourceCollectionTitle,
	}
	return []GeneratedCard{
		{
			CardType:                 CardKanjiWriting,
			FacetKey:                 "writing",
			EntryID:                  subject.EntryID,
			EntryPublicID:            subject.EntryPublicID,
			EntryKind:                subject.EntryKind,
			SourceCollectionID:       cloneInt64Ptr(subject.SourceCollectionID),
			SourceCollectionPublicID: subject.SourceCollectionPublicID,
			PayloadVersion:           PayloadVersionV1,
			Payload:                  payload,
		},
	}
}

// KanjiMeaningBuilder emits one Meaning card per kanji with at least one active meaning.
type KanjiMeaningBuilder struct{}

func (KanjiMeaningBuilder) CardType() CardType {
	return CardKanjiMeaning
}

func (KanjiMeaningBuilder) Build(subject SubjectContext) []GeneratedCard {
	if subject.EntryKind != entryoverlay.EntryKindKanji || len(subject.Effective.Meanings) == 0 {
		return nil
	}
	meanings := buildUniqueMeaningItems(subject.Effective.Meanings)
	if len(meanings) == 0 {
		return nil
	}
	components := slices.Clone(subject.Components)
	if components == nil {
		components = make([]CardComponentRef, 0)
	}
	payload := KanjiMeaningPayload{
		Character:             subject.Character,
		ActiveLocale:          subject.Effective.ActiveLocale,
		ResolvedMeaningLocale: subject.Effective.ResolvedMeaningLocale,
		Meanings:              meanings,
		MeaningMnemonic:       subject.Effective.MeaningMnemonic,
		MeaningMnemonicLocale: subject.Effective.MeaningMnemonicLocale,
		MeaningMnemonicSource: subject.Effective.MeaningMnemonicSource,
		DeckNote:              subject.Effective.DeckNote,
		Components:            components,
		StrokeCount:           subject.StrokeCount,
		JLPTLevel:             cloneIntPtr(subject.JLPTLevel),
		JoyoGrade:             cloneIntPtr(subject.JoyoGrade),
		SourceCollectionID:    subject.SourceCollectionPublicID,
		SourceCollectionTitle: subject.SourceCollectionTitle,
	}
	return []GeneratedCard{
		{
			CardType:                 CardKanjiMeaning,
			FacetKey:                 "meaning",
			EntryID:                  subject.EntryID,
			EntryPublicID:            subject.EntryPublicID,
			EntryKind:                subject.EntryKind,
			SourceCollectionID:       cloneInt64Ptr(subject.SourceCollectionID),
			SourceCollectionPublicID: subject.SourceCollectionPublicID,
			PayloadVersion:           PayloadVersionV1,
			Payload:                  payload,
		},
	}
}

var canonicalReadingTypeOrder = []entryoverlay.ReadingType{
	entryoverlay.ReadingTypeOn,
	entryoverlay.ReadingTypeKun,
	entryoverlay.ReadingTypeNanori,
}

// KanjiReadingBuilder emits one Reading card per active reading type (on, kun, nanori).
type KanjiReadingBuilder struct{}

func (KanjiReadingBuilder) CardType() CardType {
	return CardKanjiReading
}

func (KanjiReadingBuilder) Build(subject SubjectContext) []GeneratedCard {
	if subject.EntryKind != entryoverlay.EntryKindKanji || len(subject.Effective.Readings) == 0 {
		return nil
	}
	grouped := make(map[entryoverlay.ReadingType][]ReadingItem, len(canonicalReadingTypeOrder))
	for _, r := range subject.Effective.Readings {
		grouped[r.ReadingType] = append(grouped[r.ReadingType], ReadingItem{
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
			IsPrimary: r.IsPrimary,
			IsJoyo:    r.IsJoyo,
			Source:    r.Source,
		})
	}
	meanings := buildUniqueMeaningTexts(subject.Effective.Meanings)
	components := slices.Clone(subject.Components)
	if components == nil {
		components = make([]CardComponentRef, 0)
	}

	out := make([]GeneratedCard, 0, len(grouped))
	for _, rt := range canonicalReadingTypeOrder {
		items := grouped[rt]
		if len(items) == 0 {
			continue
		}
		payload := KanjiReadingPayload{
			Character:             subject.Character,
			ReadingType:           rt,
			ActiveLocale:          subject.Effective.ActiveLocale,
			Readings:              items,
			ReadingMnemonic:       subject.Effective.ReadingMnemonic,
			ReadingMnemonicLocale: subject.Effective.ReadingMnemonicLocale,
			ReadingMnemonicSource: subject.Effective.ReadingMnemonicSource,
			Meanings:              slices.Clone(meanings),
			DeckNote:              subject.Effective.DeckNote,
			Components:            slices.Clone(components),
			SourceCollectionID:    subject.SourceCollectionPublicID,
			SourceCollectionTitle: subject.SourceCollectionTitle,
		}
		out = append(out, GeneratedCard{
			CardType:                 CardKanjiReading,
			FacetKey:                 "reading:" + string(rt),
			EntryID:                  subject.EntryID,
			EntryPublicID:            subject.EntryPublicID,
			EntryKind:                subject.EntryKind,
			SourceCollectionID:       cloneInt64Ptr(subject.SourceCollectionID),
			SourceCollectionPublicID: subject.SourceCollectionPublicID,
			PayloadVersion:           PayloadVersionV1,
			Payload:                  payload,
		})
	}
	return out
}

func cloneIntPtr(v *int) *int {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func cloneInt64Ptr(v *int64) *int64 {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func cloneStringPtr(v *string) *string {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func containsKanji(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func cloneFuriganaSegments(in []FuriganaSegment) []FuriganaSegment {
	if len(in) == 0 {
		return make([]FuriganaSegment, 0)
	}
	return slices.Clone(in)
}

func cloneVocabSenses(in []VocabSenseRef) []VocabSenseRef {
	if len(in) == 0 {
		return make([]VocabSenseRef, 0)
	}
	out := make([]VocabSenseRef, len(in))
	for i, s := range in {
		pos := slices.Clone(s.POS)
		if pos == nil {
			pos = make([]string, 0)
		}
		gl := slices.Clone(s.Glosses)
		if gl == nil {
			gl = make([]string, 0)
		}
		out[i] = VocabSenseRef{
			SortOrder: s.SortOrder,
			POS:       pos,
			Glosses:   gl,
		}
	}
	return out
}

func cloneVocabKanji(in []VocabKanjiChipRef) []VocabKanjiChipRef {
	if len(in) == 0 {
		return make([]VocabKanjiChipRef, 0)
	}
	return slices.Clone(in)
}

func normalizeMeaningKey(s string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	return entryoverlay.NormalizeKey(strings.Join(fields, " "))
}

func buildUniqueMeaningItems(in []entryoverlay.EffectiveMeaning) []MeaningItem {
	seen := make(map[string]struct{}, len(in))
	out := make([]MeaningItem, 0, len(in))
	for _, m := range in {
		text := strings.TrimSpace(m.Meaning)
		key := normalizeMeaningKey(text)
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, MeaningItem{
			Text:      text,
			IsPrimary: m.IsPrimary,
			Source:    m.Source,
		})
	}
	return out
}

func buildUniqueMeaningTexts(in []entryoverlay.EffectiveMeaning) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, m := range in {
		text := strings.TrimSpace(m.Meaning)
		key := normalizeMeaningKey(text)
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, text)
	}
	return out
}

// VocabMeaningBuilder emits one Meaning card per vocab item with at least one active meaning.
type VocabMeaningBuilder struct{}

func (VocabMeaningBuilder) CardType() CardType {
	return CardVocabMeaning
}

func (VocabMeaningBuilder) Build(subject SubjectContext) []GeneratedCard {
	if subject.EntryKind != entryoverlay.EntryKindVocab || len(subject.Effective.Meanings) == 0 {
		return nil
	}
	meanings := buildUniqueMeaningItems(subject.Effective.Meanings)
	if len(meanings) == 0 {
		return nil
	}
	payload := VocabMeaningPayload{
		DisplayForm:           subject.DisplayForm,
		PrimaryReading:        subject.PrimaryReading,
		FuriganaSegments:      cloneFuriganaSegments(subject.FuriganaSegments),
		UsuallyKana:           subject.UsuallyKana,
		ActiveLocale:          subject.Effective.ActiveLocale,
		ResolvedMeaningLocale: subject.Effective.ResolvedMeaningLocale,
		Meanings:              meanings,
		Senses:                cloneVocabSenses(subject.VocabSenses),
		MeaningMnemonic:       subject.Effective.MeaningMnemonic,
		MeaningMnemonicLocale: subject.Effective.MeaningMnemonicLocale,
		MeaningMnemonicSource: subject.Effective.MeaningMnemonicSource,
		DeckNote:              subject.Effective.DeckNote,
		Kanji:                 cloneVocabKanji(subject.VocabKanji),
		ParentKanjiID:         cloneStringPtr(subject.ParentKanjiID),
		SourceCollectionID:    subject.SourceCollectionPublicID,
		SourceCollectionTitle: subject.SourceCollectionTitle,
	}
	return []GeneratedCard{
		{
			CardType:                 CardVocabMeaning,
			FacetKey:                 "meaning",
			EntryID:                  subject.EntryID,
			EntryPublicID:            subject.EntryPublicID,
			EntryKind:                subject.EntryKind,
			SourceCollectionID:       cloneInt64Ptr(subject.SourceCollectionID),
			SourceCollectionPublicID: subject.SourceCollectionPublicID,
			PayloadVersion:           PayloadVersionV1,
			Payload:                  payload,
		},
	}
}

// VocabReadingBuilder emits one Reading card for kanji-containing non-usually-kana vocab
// with at least one active reading; pure-kana and usually_kana words are auto-skipped.
type VocabReadingBuilder struct{}

func (VocabReadingBuilder) CardType() CardType {
	return CardVocabReading
}

func (VocabReadingBuilder) Build(subject SubjectContext) []GeneratedCard {
	if subject.EntryKind != entryoverlay.EntryKindVocab {
		return nil
	}
	if subject.UsuallyKana || !containsKanji(subject.DisplayForm) || len(subject.Effective.Readings) == 0 {
		return nil
	}
	readings := make([]ReadingItem, 0, len(subject.Effective.Readings))
	for _, r := range subject.Effective.Readings {
		readings = append(readings, ReadingItem{
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
			IsPrimary: r.IsPrimary,
			IsJoyo:    r.IsJoyo,
			Source:    r.Source,
		})
	}
	meanings := buildUniqueMeaningTexts(subject.Effective.Meanings)
	payload := VocabReadingPayload{
		DisplayForm:           subject.DisplayForm,
		PrimaryReading:        subject.PrimaryReading,
		FuriganaSegments:      cloneFuriganaSegments(subject.FuriganaSegments),
		ActiveLocale:          subject.Effective.ActiveLocale,
		Readings:              readings,
		ReadingMnemonic:       subject.Effective.ReadingMnemonic,
		ReadingMnemonicLocale: subject.Effective.ReadingMnemonicLocale,
		ReadingMnemonicSource: subject.Effective.ReadingMnemonicSource,
		Meanings:              meanings,
		Senses:                cloneVocabSenses(subject.VocabSenses),
		DeckNote:              subject.Effective.DeckNote,
		Kanji:                 cloneVocabKanji(subject.VocabKanji),
		ParentKanjiID:         cloneStringPtr(subject.ParentKanjiID),
		SourceCollectionID:    subject.SourceCollectionPublicID,
		SourceCollectionTitle: subject.SourceCollectionTitle,
	}
	return []GeneratedCard{
		{
			CardType:                 CardVocabReading,
			FacetKey:                 "reading:vocab",
			EntryID:                  subject.EntryID,
			EntryPublicID:            subject.EntryPublicID,
			EntryKind:                subject.EntryKind,
			SourceCollectionID:       cloneInt64Ptr(subject.SourceCollectionID),
			SourceCollectionPublicID: subject.SourceCollectionPublicID,
			PayloadVersion:           PayloadVersionV1,
			Payload:                  payload,
		},
	}
}
