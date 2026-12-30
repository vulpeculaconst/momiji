package dbtest_test

import (
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db/dbtest"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestOpenReturnsMigratedIsolatedReadWriteDB(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	db1 := dbtest.Open(t)
	applied, err := db1.MigrateApplied(ctx)
	if err != nil {
		t.Fatalf("MigrateApplied(): %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("expected pre-migrated DB with 0 pending migrations, got %v", applied)
	}

	params := sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kanjidic2",
		SourceUrl:     "https://example.test/a",
		ContentSha256: "abc",
		MetadataJson:  "{}",
	}
	if err := db1.WriteQueries().UpsertSyncSource(ctx, params); err != nil {
		t.Fatalf("write to db1: %v", err)
	}

	db2 := dbtest.Open(t)
	sources, err := db2.ReadQueries().ListSyncSources(ctx)
	if err != nil {
		t.Fatalf("ListSyncSources(db2): %v", err)
	}
	if len(sources) != 0 {
		t.Fatalf("db2 leaked state from db1: %+v", sources)
	}

	params.SourceKey = "kradfile"
	if err := db2.ReadQueries().UpsertSyncSource(ctx, params); err == nil {
		t.Fatal("expected reader pool to reject write via query_only(1)")
	}
}
