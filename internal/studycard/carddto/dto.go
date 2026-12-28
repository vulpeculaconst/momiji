package carddto

import (
	"fmt"

	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

// MeaningItemDTO represents one active meaning on a study card snapshot.
type MeaningItemDTO struct {
	Text      string `json:"text" doc:"Active meaning text."`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary canonical meaning."`
	Source    string `json:"source" enum:"base,collection" doc:"Origin of this meaning."`
}

// ReadingItemDTO represents one active reading (stem + okurigana split) on a reading card snapshot.
type ReadingItemDTO struct {
	Reading   string `json:"reading" doc:"Reading stem (kana)."`
	Okurigana string `json:"okurigana" doc:"Trailing okurigana (empty when none)."`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary reading."`
	IsJoyo    bool   `json:"isJoyo" doc:"Whether this is a Joyo reading."`
	Source    string `json:"source" enum:"base,collection" doc:"Origin of this reading."`
}

// CardComponentRefDTO represents a component chip shown on a study card back.
type CardComponentRefDTO struct {
	ComponentID string  `json:"componentId" doc:"Opaque component entry public ID."`
	Kind        string  `json:"kind" enum:"radical,kanji" doc:"Component entity kind."`
	Character   *string `json:"character,omitempty" nullable:"true" doc:"Glyph character if available."`
	Slug        *string `json:"slug,omitempty" nullable:"true" doc:"Radical slug if component is a radical."`
	DisplayName string  `json:"displayName" doc:"Localized display name or primary meaning."`
	Role        string  `json:"role" doc:"Component role (e.g. semantic, phonetic, component)."`
	Position    *string `json:"position,omitempty" nullable:"true" doc:"Structural position inside the kanji."`
	SortOrder   int     `json:"sortOrder" doc:"Display order."`
}

// StudyRadicalOriginKanjiRefDTO links the origin kanji shown on a radical naming card back.
// Prefixed with Study to avoid colliding with radicals.RadicalOriginKanjiRefDTO in OpenAPI schemas.
type StudyRadicalOriginKanjiRefDTO struct {
	EntryID        string `json:"entryId" doc:"Opaque kanji entry public ID."`
	Character      string `json:"character" doc:"Origin kanji character glyph."`
	PrimaryMeaning string `json:"primaryMeaning" doc:"Locale-resolved primary meaning."`
}

// WritingReadingCueDTO represents a reading cue displayed on a kanji writing card prompt or back.
type WritingReadingCueDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori" doc:"Reading classification."`
	Reading     string `json:"reading" doc:"Reading stem (kana)."`
	Okurigana   string `json:"okurigana" doc:"Trailing okurigana (empty when none)."`
}

// StudyFuriganaSegmentDTO represents a surface text run and optional ruby reading.
type StudyFuriganaSegmentDTO struct {
	Text string `json:"text" doc:"Surface text segment."`
	Ruby string `json:"ruby,omitempty" doc:"Optional kana ruby reading."`
}

// VocabSenseRefDTO holds an ordered vocab sense preview on a draft vocab study card.
type VocabSenseRefDTO struct {
	SortOrder int      `json:"sortOrder" doc:"Ordered sense index."`
	POS       []string `json:"pos" nullable:"false" doc:"Canonical part-of-speech codes."`
	Glosses   []string `json:"glosses" nullable:"false" doc:"Locale-resolved glosses."`
}

// VocabKanjiChipRefDTO links a constituent kanji shown on a draft vocab study card back.
type VocabKanjiChipRefDTO struct {
	EntryID        string `json:"entryId" doc:"Opaque kanji entry public ID."`
	Character      string `json:"character" doc:"Kanji character glyph."`
	PrimaryMeaning string `json:"primaryMeaning" doc:"Locale-resolved primary meaning."`
}

// RadicalNamingPayloadDTO contains the resolved prompt/back data for a radical naming card.
type RadicalNamingPayloadDTO struct {
	Character             string                         `json:"character" doc:"Radical character glyph."`
	Slug                  string                         `json:"slug" doc:"Canonical radical slug identifier."`
	JapaneseName          string                         `json:"japaneseName,omitempty" doc:"Traditional Japanese radical name (if available)."`
	StrokeCount           int                            `json:"strokeCount" doc:"Canonical stroke count."`
	KangxiNumber          *int                           `json:"kangxiNumber,omitempty" nullable:"true" doc:"Kangxi radical number (1..214) if applicable."`
	Positions             []string                       `json:"positions" nullable:"false" doc:"Typical structural positions inside kanji."`
	OriginKanji           *StudyRadicalOriginKanjiRefDTO `json:"originKanji,omitempty" doc:"Origin kanji from which this radical derives, if any."`
	ActiveLocale          string                         `json:"activeLocale" doc:"Active session locale."`
	ResolvedMeaningLocale string                         `json:"resolvedMeaningLocale" doc:"Locale that provided the active radical names (may differ when falling back)."`
	Meanings              []MeaningItemDTO               `json:"meanings" nullable:"false" doc:"Active radical names and deck synonyms."`
	UserSynonyms          []string                       `json:"userSynonyms" nullable:"false" doc:"Learner's additive personal synonyms for this radical."`
	MeaningMnemonic       humarichtext.NullableDocDTO    `json:"meaningMnemonic" doc:"Resolved meaning mnemonic rich-text document (or null when unset)."`
	MeaningMnemonicLocale string                         `json:"meaningMnemonicLocale" doc:"Locale that provided the meaning mnemonic."`
	MeaningMnemonicSource string                         `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO    `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic rich-text document (or null when unset)."`
	DeckNote              humarichtext.NullableDocDTO    `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	SourceCollectionID    string                         `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                         `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// KanjiWritingPayloadDTO contains the resolved prompt/back data for a kanji writing card.
type KanjiWritingPayloadDTO struct {
	Character             string                      `json:"character" doc:"Target kanji character glyph."`
	StrokeCount           int                         `json:"strokeCount" doc:"Canonical stroke count (falls back to stroke path count)."`
	StrokePaths           []string                    `json:"strokePaths" nullable:"false" doc:"Ordered KanjiVG SVG path data strings."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	ResolvedMeaningLocale string                      `json:"resolvedMeaningLocale" doc:"Locale that provided the active meanings (may differ when falling back)."`
	Meanings              []string                    `json:"meanings" nullable:"false" doc:"Active meaning cue texts."`
	Readings              []WritingReadingCueDTO      `json:"readings" nullable:"false" doc:"Active reading cues with readingType and okurigana split."`
	MeaningMnemonic       humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Resolved meaning mnemonic rich-text document (or null when unset)."`
	MeaningMnemonicLocale string                      `json:"meaningMnemonicLocale" doc:"Locale that provided the meaning mnemonic."`
	MeaningMnemonicSource string                      `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic rich-text document (or null when unset)."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Components            []CardComponentRefDTO       `json:"components" nullable:"false" doc:"Component chips for card back reference."`
	JLPTLevel             *int                        `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (5..1) if assigned."`
	JoyoGrade             *int                        `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo grade (1..8) if assigned."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// KanjiMeaningPayloadDTO contains the resolved prompt/back data for a kanji meaning card.
type KanjiMeaningPayloadDTO struct {
	Character             string                      `json:"character" doc:"Kanji character glyph."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	ResolvedMeaningLocale string                      `json:"resolvedMeaningLocale" doc:"Locale that provided the active meanings (may differ when falling back)."`
	Meanings              []MeaningItemDTO            `json:"meanings" nullable:"false" doc:"Active meanings and deck synonyms."`
	UserSynonyms          []string                    `json:"userSynonyms" nullable:"false" doc:"Learner's additive personal synonyms for this entry."`
	MeaningMnemonic       humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Resolved meaning mnemonic rich-text document (or null when unset)."`
	MeaningMnemonicLocale string                      `json:"meaningMnemonicLocale" doc:"Locale that provided the meaning mnemonic."`
	MeaningMnemonicSource string                      `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic rich-text document (or null when unset)."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Components            []CardComponentRefDTO       `json:"components" nullable:"false" doc:"Component chips for card back reference."`
	StrokeCount           int                         `json:"strokeCount" doc:"Canonical stroke count."`
	JLPTLevel             *int                        `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (5..1) if assigned."`
	JoyoGrade             *int                        `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo grade (1..8) if assigned."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// KanjiReadingPayloadDTO contains the resolved prompt/back data for a kanji reading card.
type KanjiReadingPayloadDTO struct {
	Character             string                      `json:"character" doc:"Kanji character glyph."`
	ReadingType           string                      `json:"readingType" enum:"on,kun,nanori" doc:"Reading type tested by this card."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	Readings              []ReadingItemDTO            `json:"readings" nullable:"false" doc:"Active readings of this readingType only."`
	ReadingMnemonic       humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Resolved reading mnemonic rich-text document (or null when unset)."`
	ReadingMnemonicLocale string                      `json:"readingMnemonicLocale" doc:"Locale that provided the reading mnemonic."`
	ReadingMnemonicSource string                      `json:"readingMnemonicSource" enum:"base,collection" doc:"Origin of the reading mnemonic."`
	UserReadingMnemonic   humarichtext.NullableDocDTO `json:"userReadingMnemonic" doc:"Learner's personal reading mnemonic rich-text document (or null when unset)."`
	Meanings              []string                    `json:"meanings" nullable:"false" doc:"Brief active meaning texts for back reference."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Components            []CardComponentRefDTO       `json:"components" nullable:"false" doc:"Component chips (phonetic highlighted on On'yomi back)."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// VocabMeaningPayloadDTO contains the draft prompt/back data for a vocab meaning card.
type VocabMeaningPayloadDTO struct {
	DisplayForm           string                      `json:"displayForm" doc:"Primary vocabulary headword."`
	PrimaryReading        string                      `json:"primaryReading" doc:"Primary kana reading."`
	FuriganaSegments      []StudyFuriganaSegmentDTO   `json:"furiganaSegments" nullable:"false" doc:"Furigana ruby segments for the headword."`
	UsuallyKana           bool                        `json:"usuallyKana" doc:"Whether the word is usually written in kana."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	ResolvedMeaningLocale string                      `json:"resolvedMeaningLocale" doc:"Locale that supplied active meanings."`
	Meanings              []MeaningItemDTO            `json:"meanings" nullable:"false" doc:"Active meanings and deck synonyms."`
	UserSynonyms          []string                    `json:"userSynonyms" nullable:"false" doc:"Learner's additive personal synonyms for this entry."`
	Senses                []VocabSenseRefDTO          `json:"senses" nullable:"false" doc:"Ordered sense previews for back reference."`
	MeaningMnemonic       humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Resolved meaning mnemonic rich-text document (or null when unset)."`
	MeaningMnemonicLocale string                      `json:"meaningMnemonicLocale" doc:"Locale that supplied the meaning mnemonic."`
	MeaningMnemonicSource string                      `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic rich-text document (or null when unset)."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Kanji                 []VocabKanjiChipRefDTO      `json:"kanji" nullable:"false" doc:"Primary-form constituent kanji chips."`
	ParentKanjiID         *string                     `json:"parentKanjiId,omitempty" nullable:"true" doc:"Parent kanji public ID when attached in the source deck."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// VocabReadingPayloadDTO contains the draft prompt/back data for a vocab reading card.
type VocabReadingPayloadDTO struct {
	DisplayForm           string                      `json:"displayForm" doc:"Primary vocabulary headword."`
	PrimaryReading        string                      `json:"primaryReading" doc:"Primary kana reading."`
	FuriganaSegments      []StudyFuriganaSegmentDTO   `json:"furiganaSegments" nullable:"false" doc:"Furigana ruby segments for the headword."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	Readings              []ReadingItemDTO            `json:"readings" nullable:"false" doc:"Active vocabulary readings."`
	ReadingMnemonic       humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Resolved reading mnemonic rich-text document (or null when unset)."`
	ReadingMnemonicLocale string                      `json:"readingMnemonicLocale" doc:"Locale that supplied the reading mnemonic."`
	ReadingMnemonicSource string                      `json:"readingMnemonicSource" enum:"base,collection" doc:"Origin of the reading mnemonic."`
	UserReadingMnemonic   humarichtext.NullableDocDTO `json:"userReadingMnemonic" doc:"Learner's personal reading mnemonic rich-text document (or null when unset)."`
	Meanings              []string                    `json:"meanings" nullable:"false" doc:"Brief active meaning texts for back reference."`
	Senses                []VocabSenseRefDTO          `json:"senses" nullable:"false" doc:"Ordered sense previews for back reference."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Kanji                 []VocabKanjiChipRefDTO      `json:"kanji" nullable:"false" doc:"Primary-form constituent kanji chips."`
	ParentKanjiID         *string                     `json:"parentKanjiId,omitempty" nullable:"true" doc:"Parent kanji public ID when attached in the source deck."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

func ToRadicalNamingPayloadDTO(raw any) (RadicalNamingPayloadDTO, error) {
	p, ok := raw.(studycard.RadicalNamingPayload)
	if !ok {
		return RadicalNamingPayloadDTO{}, fmt.Errorf("%w: invalid radical_naming payload type %T", studycard.ErrIncompatibleCardPayload, raw)
	}
	var origin *StudyRadicalOriginKanjiRefDTO
	if p.OriginKanji != nil {
		o := StudyRadicalOriginKanjiRefDTO(*p.OriginKanji)
		origin = &o
	}
	return RadicalNamingPayloadDTO{
		Character:             p.Character,
		Slug:                  p.Slug,
		JapaneseName:          p.JapaneseName,
		StrokeCount:           p.StrokeCount,
		KangxiNumber:          p.KangxiNumber,
		Positions:             studycard.NonNilStrings(p.Positions),
		OriginKanji:           origin,
		ActiveLocale:          p.ActiveLocale,
		ResolvedMeaningLocale: p.ResolvedMeaningLocale,
		Meanings:              ToMeaningItemDTOs(p.Meanings),
		UserSynonyms:          studycard.NonNilStrings(p.UserSynonyms),
		MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
		MeaningMnemonicLocale: p.MeaningMnemonicLocale,
		MeaningMnemonicSource: string(p.MeaningMnemonicSource),
		UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
		DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
		SourceCollectionID:    p.SourceCollectionID,
		SourceCollectionTitle: p.SourceCollectionTitle,
	}, nil
}

func ToKanjiWritingPayloadDTO(raw any) (KanjiWritingPayloadDTO, error) {
	p, ok := raw.(studycard.KanjiWritingPayload)
	if !ok {
		return KanjiWritingPayloadDTO{}, fmt.Errorf("%w: invalid kanji_writing payload type %T", studycard.ErrIncompatibleCardPayload, raw)
	}
	readings := make([]WritingReadingCueDTO, 0, len(p.Readings))
	for _, r := range p.Readings {
		readings = append(readings, WritingReadingCueDTO{
			ReadingType: string(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
		})
	}
	return KanjiWritingPayloadDTO{
		Character:             p.Character,
		StrokeCount:           p.StrokeCount,
		StrokePaths:           studycard.NonNilStrings(p.StrokePaths),
		ActiveLocale:          p.ActiveLocale,
		ResolvedMeaningLocale: p.ResolvedMeaningLocale,
		Meanings:              studycard.NonNilStrings(p.Meanings),
		Readings:              readings,
		MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
		MeaningMnemonicLocale: p.MeaningMnemonicLocale,
		MeaningMnemonicSource: string(p.MeaningMnemonicSource),
		UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
		DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
		Components:            ToComponentRefDTOs(p.Components),
		JLPTLevel:             p.JLPTLevel,
		JoyoGrade:             p.JoyoGrade,
		SourceCollectionID:    p.SourceCollectionID,
		SourceCollectionTitle: p.SourceCollectionTitle,
	}, nil
}

func ToKanjiMeaningPayloadDTO(raw any) (KanjiMeaningPayloadDTO, error) {
	p, ok := raw.(studycard.KanjiMeaningPayload)
	if !ok {
		return KanjiMeaningPayloadDTO{}, fmt.Errorf("%w: invalid kanji_meaning payload type %T", studycard.ErrIncompatibleCardPayload, raw)
	}
	return KanjiMeaningPayloadDTO{
		Character:             p.Character,
		ActiveLocale:          p.ActiveLocale,
		ResolvedMeaningLocale: p.ResolvedMeaningLocale,
		Meanings:              ToMeaningItemDTOs(p.Meanings),
		UserSynonyms:          studycard.NonNilStrings(p.UserSynonyms),
		MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
		MeaningMnemonicLocale: p.MeaningMnemonicLocale,
		MeaningMnemonicSource: string(p.MeaningMnemonicSource),
		UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
		DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
		Components:            ToComponentRefDTOs(p.Components),
		StrokeCount:           p.StrokeCount,
		JLPTLevel:             p.JLPTLevel,
		JoyoGrade:             p.JoyoGrade,
		SourceCollectionID:    p.SourceCollectionID,
		SourceCollectionTitle: p.SourceCollectionTitle,
	}, nil
}

func ToKanjiReadingPayloadDTO(raw any) (KanjiReadingPayloadDTO, error) {
	p, ok := raw.(studycard.KanjiReadingPayload)
	if !ok {
		return KanjiReadingPayloadDTO{}, fmt.Errorf("%w: invalid kanji_reading payload type %T", studycard.ErrIncompatibleCardPayload, raw)
	}
	return KanjiReadingPayloadDTO{
		Character:             p.Character,
		ReadingType:           string(p.ReadingType),
		ActiveLocale:          p.ActiveLocale,
		Readings:              ToReadingItemDTOs(p.Readings),
		ReadingMnemonic:       humarichtext.NewNullableDocDTO(p.ReadingMnemonic),
		ReadingMnemonicLocale: p.ReadingMnemonicLocale,
		ReadingMnemonicSource: string(p.ReadingMnemonicSource),
		UserReadingMnemonic:   humarichtext.NewNullableDocDTO(p.UserReadingMnemonic),
		Meanings:              studycard.NonNilStrings(p.Meanings),
		DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
		Components:            ToComponentRefDTOs(p.Components),
		SourceCollectionID:    p.SourceCollectionID,
		SourceCollectionTitle: p.SourceCollectionTitle,
	}, nil
}

func ToVocabMeaningPayloadDTO(raw any) (VocabMeaningPayloadDTO, error) {
	p, ok := raw.(studycard.VocabMeaningPayload)
	if !ok {
		return VocabMeaningPayloadDTO{}, fmt.Errorf("%w: invalid vocab_meaning payload type %T", studycard.ErrIncompatibleCardPayload, raw)
	}
	return VocabMeaningPayloadDTO{
		DisplayForm:           p.DisplayForm,
		PrimaryReading:        p.PrimaryReading,
		FuriganaSegments:      ToFuriganaSegmentDTOs(p.FuriganaSegments),
		UsuallyKana:           p.UsuallyKana,
		ActiveLocale:          p.ActiveLocale,
		ResolvedMeaningLocale: p.ResolvedMeaningLocale,
		Meanings:              ToMeaningItemDTOs(p.Meanings),
		UserSynonyms:          studycard.NonNilStrings(p.UserSynonyms),
		Senses:                ToVocabSenseRefDTOs(p.Senses),
		MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
		MeaningMnemonicLocale: p.MeaningMnemonicLocale,
		MeaningMnemonicSource: string(p.MeaningMnemonicSource),
		UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
		DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
		Kanji:                 ToVocabKanjiChipRefDTOs(p.Kanji),
		ParentKanjiID:         p.ParentKanjiID,
		SourceCollectionID:    p.SourceCollectionID,
		SourceCollectionTitle: p.SourceCollectionTitle,
	}, nil
}

func ToVocabReadingPayloadDTO(raw any) (VocabReadingPayloadDTO, error) {
	p, ok := raw.(studycard.VocabReadingPayload)
	if !ok {
		return VocabReadingPayloadDTO{}, fmt.Errorf("%w: invalid vocab_reading payload type %T", studycard.ErrIncompatibleCardPayload, raw)
	}
	return VocabReadingPayloadDTO{
		DisplayForm:           p.DisplayForm,
		PrimaryReading:        p.PrimaryReading,
		FuriganaSegments:      ToFuriganaSegmentDTOs(p.FuriganaSegments),
		ActiveLocale:          p.ActiveLocale,
		Readings:              ToReadingItemDTOs(p.Readings),
		ReadingMnemonic:       humarichtext.NewNullableDocDTO(p.ReadingMnemonic),
		ReadingMnemonicLocale: p.ReadingMnemonicLocale,
		ReadingMnemonicSource: string(p.ReadingMnemonicSource),
		UserReadingMnemonic:   humarichtext.NewNullableDocDTO(p.UserReadingMnemonic),
		Meanings:              studycard.NonNilStrings(p.Meanings),
		Senses:                ToVocabSenseRefDTOs(p.Senses),
		DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
		Kanji:                 ToVocabKanjiChipRefDTOs(p.Kanji),
		ParentKanjiID:         p.ParentKanjiID,
		SourceCollectionID:    p.SourceCollectionID,
		SourceCollectionTitle: p.SourceCollectionTitle,
	}, nil
}

func ToMeaningItemDTOs(in []studycard.MeaningItem) []MeaningItemDTO {
	out := make([]MeaningItemDTO, 0, len(in))
	for _, m := range in {
		out = append(out, MeaningItemDTO{
			Text:      m.Text,
			IsPrimary: m.IsPrimary,
			Source:    string(m.Source),
		})
	}
	return out
}

func ToReadingItemDTOs(in []studycard.ReadingItem) []ReadingItemDTO {
	out := make([]ReadingItemDTO, 0, len(in))
	for _, r := range in {
		out = append(out, ReadingItemDTO{
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
			IsPrimary: r.IsPrimary,
			IsJoyo:    r.IsJoyo,
			Source:    string(r.Source),
		})
	}
	return out
}

func ToComponentRefDTOs(refs []studycard.CardComponentRef) []CardComponentRefDTO {
	out := make([]CardComponentRefDTO, 0, len(refs))
	for _, r := range refs {
		out = append(out, CardComponentRefDTO{
			ComponentID: r.ComponentID,
			Kind:        string(r.Kind),
			Character:   r.Character,
			Slug:        r.Slug,
			DisplayName: r.DisplayName,
			Role:        r.Role,
			Position:    r.Position,
			SortOrder:   r.SortOrder,
		})
	}
	return out
}

func ToFuriganaSegmentDTOs(in []studycard.FuriganaSegment) []StudyFuriganaSegmentDTO {
	out := make([]StudyFuriganaSegmentDTO, 0, len(in))
	for _, s := range in {
		out = append(out, StudyFuriganaSegmentDTO(s))
	}
	return out
}

func ToVocabSenseRefDTOs(in []studycard.VocabSenseRef) []VocabSenseRefDTO {
	out := make([]VocabSenseRefDTO, 0, len(in))
	for _, s := range in {
		out = append(out, VocabSenseRefDTO{
			SortOrder: s.SortOrder,
			POS:       studycard.NonNilStrings(s.POS),
			Glosses:   studycard.NonNilStrings(s.Glosses),
		})
	}
	return out
}

func ToVocabKanjiChipRefDTOs(in []studycard.VocabKanjiChipRef) []VocabKanjiChipRefDTO {
	out := make([]VocabKanjiChipRefDTO, 0, len(in))
	for _, k := range in {
		out = append(out, VocabKanjiChipRefDTO(k))
	}
	return out
}
