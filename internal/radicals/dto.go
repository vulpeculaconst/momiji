package radicals

import (
	"errors"
	"time"

	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

// RadicalTagDTO is the public HTTP JSON representation of a radical metadata tag.
type RadicalTagDTO struct {
	Key   string `json:"key" doc:"Tag key"`
	Value string `json:"value" doc:"Tag value (empty string for flag-style tags)"`
}

// RadicalTagInputDTO is the HTTP JSON input representation of a radical metadata tag.
type RadicalTagInputDTO struct {
	Key   string `json:"key" doc:"Tag key (1-64 characters after trimming)"`
	Value string `json:"value,omitempty" doc:"Optional tag value (0-128 characters after trimming)"`
}

// RadicalTranslationDTO is the public HTTP JSON representation of localized radical text.
type RadicalTranslationDTO struct {
	Name     string                      `json:"name" doc:"Localized radical name"`
	Mnemonic humarichtext.NullableDocDTO `json:"mnemonic" doc:"Localized mnemonic (RichDoc v1 or null)"`
}

// RadicalTranslationInputDTO is the HTTP JSON input representation of localized radical text.
type RadicalTranslationInputDTO struct {
	Name     string                     `json:"name" doc:"Localized radical name (required, non-empty)"`
	Mnemonic humarichtext.OptionalInput `json:"mnemonic,omitzero" doc:"Optional localized mnemonic (RichDoc v1, plain string, or null)"`
}

// RadicalOriginKanjiRefDTO summarizes the standalone kanji from which a radical derives.
type RadicalOriginKanjiRefDTO struct {
	ID          string `json:"id" doc:"Origin kanji public identifier"`
	Character   string `json:"character" doc:"Origin kanji character"`
	StrokeCount int    `json:"strokeCount" doc:"Origin kanji stroke count"`
}

// RadicalVariantDTO summarizes a variant radical pointing to a canonical radical.
type RadicalVariantDTO struct {
	ID             string   `json:"id" doc:"Variant radical public identifier"`
	Slug           string   `json:"slug" doc:"Variant radical slug"`
	Character      *string  `json:"character" nullable:"true" doc:"Variant radical character, if any"`
	StrokeCount    int      `json:"strokeCount" doc:"Variant radical stroke count"`
	JapaneseName   string   `json:"japaneseName" doc:"Variant Japanese name"`
	ResolvedLocale string   `json:"resolvedLocale" doc:"Locale resolved for the variant name"`
	Name           string   `json:"name" doc:"Localized variant name"`
	Positions      []string `json:"positions" nullable:"false" doc:"Applicable structural positions for this variant"`
}

// RadicalListItemDTO is the public HTTP JSON representation of a radical in list responses.
type RadicalListItemDTO struct {
	ID                 string                      `json:"id" doc:"Radical public identifier"`
	Slug               string                      `json:"slug" doc:"Unique ASCII kebab-case slug"`
	Character          *string                     `json:"character" nullable:"true" doc:"Radical character, if any"`
	KangxiNumber       *int                        `json:"kangxiNumber" nullable:"true" doc:"Kangxi dictionary radical number (1-214), if applicable"`
	CanonicalRadicalID *string                     `json:"canonicalRadicalId" nullable:"true" doc:"Canonical radical public identifier for variants"`
	StrokeCount        int                         `json:"strokeCount" doc:"Stroke count (1-32)"`
	JapaneseName       string                      `json:"japaneseName" doc:"Japanese name"`
	Positions          []string                    `json:"positions" nullable:"false" doc:"Applicable structural positions"`
	ResolvedLocale     string                      `json:"resolvedLocale" doc:"Locale resolved for name and mnemonic"`
	Name               string                      `json:"name" doc:"Localized radical name"`
	Mnemonic           humarichtext.NullableDocDTO `json:"mnemonic" doc:"Localized mnemonic (RichDoc v1 or null)"`
	Tags               []RadicalTagDTO             `json:"tags" nullable:"false" doc:"Metadata tags"`
	CreatedAt          time.Time                   `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt          time.Time                   `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// RadicalDetailDTO is the full HTTP JSON representation of a single radical.
type RadicalDetailDTO struct {
	ID                 string                           `json:"id" doc:"Radical public identifier"`
	Slug               string                           `json:"slug" doc:"Unique ASCII kebab-case slug"`
	Character          *string                          `json:"character" nullable:"true" doc:"Radical character, if any"`
	KangxiNumber       *int                             `json:"kangxiNumber" nullable:"true" doc:"Kangxi dictionary radical number (1-214), if applicable"`
	CanonicalRadicalID *string                          `json:"canonicalRadicalId" nullable:"true" doc:"Canonical radical public identifier for variants"`
	StrokeCount        int                              `json:"strokeCount" doc:"Stroke count (1-32)"`
	JapaneseName       string                           `json:"japaneseName" doc:"Japanese name"`
	Positions          []string                         `json:"positions" nullable:"false" doc:"Applicable structural positions"`
	ResolvedLocale     string                           `json:"resolvedLocale" doc:"Locale resolved for name and mnemonic"`
	Name               string                           `json:"name" doc:"Localized radical name"`
	Mnemonic           humarichtext.NullableDocDTO      `json:"mnemonic" doc:"Localized mnemonic (RichDoc v1 or null)"`
	Translations       map[string]RadicalTranslationDTO `json:"translations" nullable:"false" doc:"All localized translations keyed by locale"`
	OriginKanji        *RadicalOriginKanjiRefDTO        `json:"originKanji,omitempty" doc:"Origin kanji summary if this radical derives from a kanji"`
	Variants           []RadicalVariantDTO              `json:"variants" nullable:"false" doc:"Variant radicals referencing this radical as canonical"`
	Tags               []RadicalTagDTO                  `json:"tags" nullable:"false" doc:"Metadata tags"`
	UsedInKanjiCount   int                              `json:"usedInKanjiCount" doc:"Number of kanji referencing this radical"`
	CreatedAt          time.Time                        `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt          time.Time                        `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// RadicalListDTO wraps a cursor-paginated collection of radicals in a stable envelope.
type RadicalListDTO struct {
	Items      []RadicalListItemDTO `json:"items" nullable:"false" doc:"Radicals matching the filter"`
	Total      int                  `json:"total" doc:"Total number of matching radicals across all pages"`
	NextCursor string               `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// ListRadicalsInput is the Huma request wrapper for GET /api/v1/radicals.
type ListRadicalsInput struct {
	Locale             string `query:"locale" default:"en" enum:"en,de" doc:"Preferred content locale (falls back to en when de is unavailable)"`
	Q                  string `query:"q" doc:"Search query matching slug, character, Japanese name, or localized name"`
	KangxiNumber       int    `query:"kangxiNumber" minimum:"1" maximum:"214" doc:"Filter by exact Kangxi radical number (1-214)"`
	KangxiOnly         bool   `query:"kangxiOnly" doc:"When true, return only Kangxi radicals"`
	Strokes            int    `query:"strokes" minimum:"1" maximum:"32" doc:"Filter by exact stroke count (1-32)"`
	Position           string `query:"position" enum:"hen,tsukuri,kanmuri,ashi,tare,nyou,kamae,standalone" doc:"Filter by structural position"`
	CanonicalRadicalID string `query:"canonicalRadicalId" doc:"Filter variants belonging to this canonical radical public ID"`
	TagKey             string `query:"tagKey" doc:"Filter by metadata tag key"`
	TagValue           string `query:"tagValue" doc:"Filter by metadata tag value"`
	Sort               string `query:"sort" enum:"relevance,kangxi,strokes,id" doc:"Sort order"`
	Order              string `query:"order" enum:"asc,desc" doc:"Sort direction (asc or desc; defaults to each sort's natural direction; ignored for relevance)"`
	Limit              int    `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum items per page (1-100)"`
	Cursor             string `query:"cursor" doc:"Opaque pagination cursor from a previous list response"`
}

// ListRadicalsOutput is the Huma 200 OK response for GET /api/v1/radicals.
type ListRadicalsOutput struct {
	Body RadicalListDTO
}

// GetRadicalInput is the Huma request wrapper for GET /api/v1/radicals/{radicalId}.
type GetRadicalInput struct {
	RadicalID string `path:"radicalId" doc:"Radical public identifier"`
	Locale    string `query:"locale" default:"en" enum:"en,de" doc:"Preferred content locale (falls back to en when de is unavailable)"`
}

// GetRadicalOutput is the Huma 200 OK response for GET /api/v1/radicals/{radicalId}.
type GetRadicalOutput struct {
	Body RadicalDetailDTO
}

// CreateRadicalBody is the JSON request payload for POST /api/v1/radicals.
type CreateRadicalBody struct {
	Slug               string                                `json:"slug" doc:"Unique ASCII kebab-case slug (1-64 characters)"`
	Character          *string                               `json:"character,omitempty" nullable:"true" doc:"Optional single Unicode character"`
	KangxiNumber       *int                                  `json:"kangxiNumber,omitempty" nullable:"true" doc:"Optional Kangxi dictionary radical number (1-214)"`
	CanonicalRadicalID *string                               `json:"canonicalRadicalId,omitempty" nullable:"true" doc:"Optional canonical radical public identifier"`
	OriginKanjiID      *string                               `json:"originKanjiId,omitempty" nullable:"true" doc:"Optional origin kanji public identifier"`
	StrokeCount        int                                   `json:"strokeCount" doc:"Stroke count (1-32)"`
	JapaneseName       string                                `json:"japaneseName,omitempty" doc:"Optional Japanese name"`
	Positions          []string                              `json:"positions,omitempty" nullable:"false" doc:"Applicable structural positions"`
	Translations       map[string]RadicalTranslationInputDTO `json:"translations" nullable:"false" doc:"Localized names and mnemonics keyed by locale (en, de)"`
	Tags               []RadicalTagInputDTO                  `json:"tags,omitempty" nullable:"false" doc:"Optional metadata tags"`
}

// CreateRadicalInput is the Huma request wrapper for POST /api/v1/radicals.
type CreateRadicalInput struct {
	Body CreateRadicalBody
}

// CreateRadicalOutput is the Huma 201 Created response for POST /api/v1/radicals.
type CreateRadicalOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the created radical"`
	Body     RadicalDetailDTO
}

// PatchRadicalBody is the JSON request payload for PATCH /api/v1/radicals/{radicalId}.
type PatchRadicalBody struct {
	Slug               server.PatchValue[string]                                `json:"slug,omitzero" doc:"Unique ASCII kebab-case slug (1-64 characters)"`
	Character          server.Optional[string]                                  `json:"character,omitzero" doc:"Single Unicode character, or null to clear"`
	KangxiNumber       server.Optional[int]                                     `json:"kangxiNumber,omitzero" doc:"Kangxi dictionary radical number (1-214), or null to clear"`
	CanonicalRadicalID server.Optional[string]                                  `json:"canonicalRadicalId,omitzero" doc:"Canonical radical public identifier, or null to clear"`
	OriginKanjiID      server.Optional[string]                                  `json:"originKanjiId,omitzero" doc:"Origin kanji public identifier, or null to clear"`
	StrokeCount        server.PatchValue[int]                                   `json:"strokeCount,omitzero" doc:"Stroke count (1-32)"`
	JapaneseName       server.PatchValue[string]                                `json:"japaneseName,omitzero" doc:"Japanese name (empty string clears)"`
	Positions          server.PatchValue[[]string]                              `json:"positions,omitzero" doc:"Replaces all structural positions when provided"`
	Translations       server.PatchValue[map[string]RadicalTranslationInputDTO] `json:"translations,omitzero" doc:"Replaces all localized translations when provided"`
	Tags               server.PatchValue[[]RadicalTagInputDTO]                  `json:"tags,omitzero" doc:"Replaces all metadata tags when provided"`
}

// PatchRadicalInput is the Huma request wrapper for PATCH /api/v1/radicals/{radicalId}.
type PatchRadicalInput struct {
	RadicalID string `path:"radicalId" doc:"Radical public identifier"`
	Body      PatchRadicalBody
}

// PatchRadicalOutput is the Huma 200 OK response for PATCH /api/v1/radicals/{radicalId}.
type PatchRadicalOutput struct {
	Body RadicalDetailDTO
}

// DeleteRadicalInput is the Huma request wrapper for DELETE /api/v1/radicals/{radicalId}.
type DeleteRadicalInput struct {
	RadicalID string `path:"radicalId" doc:"Radical public identifier"`
}

// DeleteRadicalOutput is the Huma 204 No Content response for DELETE /api/v1/radicals/{radicalId}.
type DeleteRadicalOutput struct{}

func toListFilter(in *ListRadicalsInput) ListFilter {
	f := ListFilter{
		Locale:     in.Locale,
		Q:          in.Q,
		KangxiOnly: in.KangxiOnly,
		Sort:       SortBy(in.Sort),
		Order:      SortOrder(in.Order),
		Limit:      in.Limit,
		Cursor:     in.Cursor,
	}
	if in.KangxiNumber > 0 {
		v := in.KangxiNumber
		f.KangxiNumber = &v
	}
	if in.Strokes > 0 {
		v := in.Strokes
		f.Strokes = &v
	}
	if in.Position != "" {
		p := Position(in.Position)
		f.Position = &p
	}
	if in.CanonicalRadicalID != "" {
		v := in.CanonicalRadicalID
		f.CanonicalRadicalID = &v
	}
	if in.TagKey != "" {
		v := in.TagKey
		f.TagKey = &v
	}
	if in.TagValue != "" {
		v := in.TagValue
		f.TagValue = &v
	}
	return f
}

func toCreateInput(body CreateRadicalBody) (CreateInput, []ValidationIssue) {
	translations, issues := dtoMapToTranslations(body.Translations)
	if len(issues) > 0 {
		return CreateInput{}, issues
	}
	return CreateInput{
		Slug:               body.Slug,
		Character:          body.Character,
		KangxiNumber:       body.KangxiNumber,
		CanonicalRadicalID: body.CanonicalRadicalID,
		OriginKanjiID:      body.OriginKanjiID,
		StrokeCount:        body.StrokeCount,
		JapaneseName:       body.JapaneseName,
		Positions:          stringsToPositions(body.Positions),
		Translations:       translations,
		Tags:               dtoSliceToTags(body.Tags),
	}, nil
}

func toPatchInput(body PatchRadicalBody) (PatchInput, []ValidationIssue) {
	in := PatchInput{
		Slug:               PatchField[string]{Set: body.Slug.Set, Null: body.Slug.Null, Value: body.Slug.Value},
		Character:          PatchField[string]{Set: body.Character.Set, Null: body.Character.Null, Value: body.Character.Value},
		KangxiNumber:       PatchField[int]{Set: body.KangxiNumber.Set, Null: body.KangxiNumber.Null, Value: body.KangxiNumber.Value},
		CanonicalRadicalID: PatchField[string]{Set: body.CanonicalRadicalID.Set, Null: body.CanonicalRadicalID.Null, Value: body.CanonicalRadicalID.Value},
		OriginKanjiID:      PatchField[string]{Set: body.OriginKanjiID.Set, Null: body.OriginKanjiID.Null, Value: body.OriginKanjiID.Value},
		StrokeCount:        PatchField[int]{Set: body.StrokeCount.Set, Null: body.StrokeCount.Null, Value: body.StrokeCount.Value},
		JapaneseName:       PatchField[string]{Set: body.JapaneseName.Set, Null: body.JapaneseName.Null, Value: body.JapaneseName.Value},
	}
	var issues []ValidationIssue
	if body.Positions.Set {
		in.Positions = PatchField[[]Position]{
			Set:   true,
			Null:  body.Positions.Null,
			Value: stringsToPositions(body.Positions.Value),
		}
	}
	if body.Translations.Set {
		trs, trIssues := dtoMapToTranslations(body.Translations.Value)
		issues = append(issues, trIssues...)
		in.Translations = PatchField[map[string]Translation]{
			Set:   true,
			Null:  body.Translations.Null,
			Value: trs,
		}
	}
	if body.Tags.Set {
		in.Tags = PatchField[[]Tag]{
			Set:   true,
			Null:  body.Tags.Null,
			Value: dtoSliceToTags(body.Tags.Value),
		}
	}
	return in, issues
}

func toRadicalListDTO(res ListResult) RadicalListDTO {
	items := make([]RadicalListItemDTO, 0, len(res.Items))
	for _, item := range res.Items {
		items = append(items, toRadicalListItemDTO(item))
	}
	return RadicalListDTO{
		Items:      items,
		Total:      res.Total,
		NextCursor: res.NextCursor,
	}
}

func toRadicalListItemDTO(r RadicalSummary) RadicalListItemDTO {
	return RadicalListItemDTO{
		ID:                 r.ID,
		Slug:               r.Slug,
		Character:          r.Character,
		KangxiNumber:       r.KangxiNumber,
		CanonicalRadicalID: r.CanonicalRadicalID,
		StrokeCount:        r.StrokeCount,
		JapaneseName:       r.JapaneseName,
		Positions:          positionsToStrings(r.Positions),
		ResolvedLocale:     r.ResolvedLocale,
		Name:               r.Name,
		Mnemonic:           humarichtext.NewNullableDocDTO(r.Mnemonic),
		Tags:               tagsToDTOs(r.Tags),
		CreatedAt:          r.CreatedAt.UTC(),
		UpdatedAt:          r.UpdatedAt.UTC(),
	}
}

func toRadicalDetailDTO(r Radical) RadicalDetailDTO {
	translations := make(map[string]RadicalTranslationDTO, len(r.Translations))
	for loc, tr := range r.Translations {
		translations[loc] = RadicalTranslationDTO{
			Name:     tr.Name,
			Mnemonic: humarichtext.NewNullableDocDTO(tr.Mnemonic),
		}
	}

	var originKanji *RadicalOriginKanjiRefDTO
	if r.OriginKanji != nil {
		originKanji = &RadicalOriginKanjiRefDTO{
			ID:          r.OriginKanji.ID,
			Character:   r.OriginKanji.Character,
			StrokeCount: r.OriginKanji.StrokeCount,
		}
	}

	variants := make([]RadicalVariantDTO, 0, len(r.Variants))
	for _, v := range r.Variants {
		variants = append(variants, RadicalVariantDTO{
			ID:             v.ID,
			Slug:           v.Slug,
			Character:      v.Character,
			StrokeCount:    v.StrokeCount,
			JapaneseName:   v.JapaneseName,
			ResolvedLocale: v.ResolvedLocale,
			Name:           v.Name,
			Positions:      positionsToStrings(v.Positions),
		})
	}

	return RadicalDetailDTO{
		ID:                 r.ID,
		Slug:               r.Slug,
		Character:          r.Character,
		KangxiNumber:       r.KangxiNumber,
		CanonicalRadicalID: r.CanonicalRadicalID,
		StrokeCount:        r.StrokeCount,
		JapaneseName:       r.JapaneseName,
		Positions:          positionsToStrings(r.Positions),
		ResolvedLocale:     r.ResolvedLocale,
		Name:               r.Name,
		Mnemonic:           humarichtext.NewNullableDocDTO(r.Mnemonic),
		Translations:       translations,
		OriginKanji:        originKanji,
		Variants:           variants,
		Tags:               tagsToDTOs(r.Tags),
		UsedInKanjiCount:   r.UsedInKanjiCount,
		CreatedAt:          r.CreatedAt.UTC(),
		UpdatedAt:          r.UpdatedAt.UTC(),
	}
}

func positionsToStrings(positions []Position) []string {
	out := make([]string, 0, len(positions))
	for _, p := range positions {
		out = append(out, string(p))
	}
	return out
}

func stringsToPositions(raw []string) []Position {
	out := make([]Position, 0, len(raw))
	for _, s := range raw {
		out = append(out, Position(s))
	}
	return out
}

func parseOptionalRichDoc(field string, in humarichtext.OptionalInput, limits richtext.Limits) (*richtext.Document, []ValidationIssue) {
	if !in.Set || in.Null {
		return nil, nil
	}
	doc, err := in.Parse(limits)
	if err == nil {
		return doc, nil
	}
	if ve, ok := errors.AsType[*richtext.ValidationError](err); ok {
		issues := make([]ValidationIssue, 0, len(ve.Issues))
		for _, iss := range ve.Issues {
			issues = append(issues, ValidationIssue{
				Field:  field,
				Code:   iss.Code,
				Params: iss.Params,
			})
		}
		return nil, issues
	}
	return nil, []ValidationIssue{{Field: field, Code: richtext.CodeInvalidJSON}}
}

func dtoMapToTranslations(raw map[string]RadicalTranslationInputDTO) (map[string]Translation, []ValidationIssue) {
	if raw == nil {
		return nil, nil
	}
	out := make(map[string]Translation, len(raw))
	var issues []ValidationIssue
	for loc, tr := range raw {
		mnemonic, mIssues := parseOptionalRichDoc("translations."+loc+".mnemonic", tr.Mnemonic, richtext.LimitsMnemonic)
		issues = append(issues, mIssues...)
		out[loc] = Translation{
			Locale:   loc,
			Name:     tr.Name,
			Mnemonic: mnemonic,
		}
	}
	return out, issues
}

func dtoSliceToTags(raw []RadicalTagInputDTO) []Tag {
	out := make([]Tag, 0, len(raw))
	for _, t := range raw {
		out = append(out, Tag(t))
	}
	return out
}

func tagsToDTOs(tags []Tag) []RadicalTagDTO {
	out := make([]RadicalTagDTO, 0, len(tags))
	for _, t := range tags {
		out = append(out, RadicalTagDTO(t))
	}
	return out
}
