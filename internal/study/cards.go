package study

import "github.com/vulpeculaconst/momiji/internal/studycard"

type (
	SubjectContext       = studycard.SubjectContext
	CardBuilder          = studycard.CardBuilder
	BuilderRegistry      = studycard.BuilderRegistry
	RadicalNamingBuilder = studycard.RadicalNamingBuilder
	KanjiWritingBuilder  = studycard.KanjiWritingBuilder
	KanjiMeaningBuilder  = studycard.KanjiMeaningBuilder
	KanjiReadingBuilder  = studycard.KanjiReadingBuilder
	VocabMeaningBuilder  = studycard.VocabMeaningBuilder
	VocabReadingBuilder  = studycard.VocabReadingBuilder
)

func NewBuilderRegistry(builders ...CardBuilder) *BuilderRegistry {
	return studycard.NewBuilderRegistry(builders...)
}

func DefaultBuilderRegistry() *BuilderRegistry {
	return studycard.DefaultBuilderRegistry()
}

func cloneIntPtr(v *int) *int {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}
