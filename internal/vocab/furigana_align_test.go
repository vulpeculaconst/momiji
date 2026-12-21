package vocab

import (
	"path/filepath"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

func TestCreateAndPatchAlignCustomVocabFurigana(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_furigana.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	var seiID int64
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		pubID, err := publicid.New()
		if err != nil {
			return err
		}
		entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     "kanji",
		})
		if err != nil {
			return err
		}
		seiID = entry.ID
		if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID:          seiID,
			Character:   "生",
			StrokeCount: 5,
		}); err != nil {
			return err
		}
		for _, r := range []struct {
			t, rd, ok string
		}{
			{"kun", "い", "きる"},
			{"kun", "い", "かす"},
		} {
			if _, err := q.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{
				KanjiID:     seiID,
				ReadingType: r.t,
				Reading:     r.rd,
				Okurigana:   r.ok,
				IsPrimary:   1,
				IsJoyo:      1,
				SortOrder:   0,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seed kanji: %v", err)
	}

	svc := NewService(database, true)
	curator := authz.System("test-curator")

	created, err := svc.Create(ctx, curator, CreateInput{
		Forms:    []FormInput{{Text: "生きる", IsPrimary: true}},
		Readings: []ReadingInput{{Text: "いきる", IsPrimary: true}},
		Senses: []SenseInput{{
			Glosses: map[string][]GlossInput{
				"en": {{Text: "to live"}},
			},
		}},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	rq := database.ReadQueries()
	checkAligned := func(label, wantNorm, wantOkuri string) {
		t.Helper()
		vids, err := rq.ListAllVocabIDs(ctx)
		if err != nil {
			t.Fatalf("%s ListAllVocabIDs: %v", label, err)
		}
		rows, err := rq.ListVocabKanjiReadingsByVocabIDs(ctx, vids)
		if err != nil {
			t.Fatalf("%s ListVocabKanjiReadingsByVocabIDs: %v", label, err)
		}
		if len(rows) != 1 {
			t.Fatalf("%s got %d aligned rows, want 1: %+v", label, len(rows), rows)
		}
		r := rows[0]
		if r.KanjiID != seiID || r.ReadingNorm != wantNorm || r.Okurigana != wantOkuri ||
			!r.ReadingType.Valid || r.ReadingType.String != "kun" ||
			r.Source != "heuristic" || r.IsIrregular != 0 || r.InPrimaryPair != 1 {
			t.Fatalf("%s unexpected row: %+v", label, r)
		}
	}

	checkAligned("after Create", "い", "きる")

	// Patch to 生かす and confirm alignment updates inside WriteTx.
	newForms := []FormInput{{Text: "生かす", IsPrimary: true}}
	newReadings := []ReadingInput{{Text: "いかす", IsPrimary: true}}
	if _, err := svc.Patch(ctx, curator, created.ID, PatchInput{
		Forms:    &newForms,
		Readings: &newReadings,
	}); err != nil {
		t.Fatalf("Patch: %v", err)
	}

	checkAligned("after Patch", "い", "かす")
}
