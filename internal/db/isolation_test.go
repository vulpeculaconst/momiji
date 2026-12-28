package db

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	queryHeaderRe   = regexp.MustCompile(`(?m)^--\s*name:\s*([A-Za-z0-9_]+)\s+:([a-z]+)\s*$`)
	sensitiveStarRe = regexp.MustCompile(`(?is)\bSELECT\s+(?:[A-Za-z0-9_]+\.)?\*\s+FROM\s+(users|sessions|password_reset_tokens|user_identities|webauthn_credentials)\b`)
	updateDelRe     = regexp.MustCompile(`(?is)^(UPDATE|DELETE)\b`)
	returningRe     = regexp.MustCompile(`(?is)\bRETURNING\b`)
	insertRe        = regexp.MustCompile(`(?is)^INSERT\b`)
	userIDInsertRe  = regexp.MustCompile(`(?is)\b(?:owner_)?user_id\b`)
	userIDWhereRe   = regexp.MustCompile(`(?is)\b(?:[A-Za-z0-9_]+\.)?(?:owner_)?user_id\s*=`)
	idWhereRe       = regexp.MustCompile(`(?is)\b(?:[A-Za-z0-9_]+\.)?id\s*=`)
	usersTableRe    = regexp.MustCompile(`(?is)\b(?:FROM|UPDATE)\s+users\b`)
	whereSplitRe    = regexp.MustCompile(`(?is)\bWHERE\b`)
	lineCommentRe   = regexp.MustCompile(`(?m)--[^\n]*`)
	blockCommentRe  = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

// systemUserTableAllowlist lists auth/session/job queries on user-owned tables that legitimately
// operate by token_hash, primary id, admin listing, or global expiry rather than user_id.
// Note: jobs handler / runner still enforce owner authorization before returning rows.
var systemUserTableAllowlist = map[string]bool{
	"GetSessionWithUserByTokenHash":    true,
	"TouchSessionByID":                 true,
	"DeleteSessionByTokenHash":         true,
	"DeleteExpiredSessions":            true,
	"GetPasswordResetTokenByHash":      true,
	"ConsumePasswordResetToken":        true,
	"DeleteExpiredPasswordResetTokens": true,
	"UpdateJobProgress":                true,
	"UpdateJobProgressByPublicID":      true,
	"CompleteJobRun":                   true,
	"CompleteJobRunByPublicID":         true,
	"FailStaleRunningJobRuns":          true,
	"GetJobRunByPublicID":              true,
	"ListAllJobRuns":                   true,
	"CountAllJobRuns":                  true,
	"DeleteExpiredStudySessions":       true,
	"DeleteExpiredSRSLessonSessions":   true,
}

// collectionReBACAllowlist lists collection queries on user-owned tables whose tenant/access
// boundaries are enforced via effective-root ReBAC predicates in internal/authz inside
// internal/collections (always inside WriteTx for mutations).
// Zero overlays.sql queries may ever appear in any allowlist.
var collectionReBACAllowlist = map[string]bool{
	// Root metadata & published catalog reads (service enforces CanViewCollection / 404 concealment).
	"GetCollectionByPublicID":   true,
	"GetCollectionByID":         true,
	"ListPublishedCollections":  true,
	"CountPublishedCollections": true,
	// Root ReBAC writes (service enforces CanEditCollection / CanDeleteCollection inside WriteTx).
	"UpdateCollection":         true,
	"TouchCollectionUpdatedAt": true,
	"DeleteCollectionByID":     true,
	// Tree reads & batched rollups scoped via collection_id / parent_collection_id (effective root checked by service).
	"ListCollectionAncestors":                true,
	"ListCollectionSubtree":                  true,
	"ListChildCollections":                   true,
	"ListChildCollectionsByParentIDs":        true,
	"CountChildCollections":                  true,
	"CountChildCollectionsByParentIDs":       true,
	"GetMaxChildCollectionSortOrder":         true,
	"ListEarlierTreeCollections":             true,
	"CountCollectionSubtreeItems":            true,
	"CountCollectionSubtreeItemsByRootIDs":   true,
	"ListRootIDsContainingEntry":             true,
	"ListChildIDsContainingEntryByParentIDs": true,
	// Deck-tree scope & smart vocab suggestions (effective root checked by service).
	"ListDeckTreeScopeKanjiIDs":            true,
	"CountDeckKanjiVocabSuggestions":       true,
	"ListDeckKanjiVocabSuggestions":        true,
	"CountSearchDeckKanjiVocabSuggestions": true,
	"SearchDeckKanjiVocabSuggestions":      true,
	"ListDeckKanjiVocabReadingCounts":      true,
	// Tree reparenting & 2-phase reorder/compaction mutations (:execrows, WriteTx authorized).
	"UpdateCollectionParent":             true,
	"ShiftAllChildCollectionSortOrders":  true,
	"ShiftChildCollectionSortOrderRange": true,
	"UpdateChildCollectionSortOrder":     true,
	// Member/subscription manager & lifecycle cleanup queries (authorized in WriteTx / CanManageCollectionMembers).
	"ListCollectionMembers":                       true,
	"CountCollectionMembers":                      true,
	"DeleteCollectionMembersByCollectionID":       true,
	"CountCollectionSubscribers":                  true,
	"CountCollectionSubscribersByCollectionIDs":   true,
	"DeleteCollectionSubscriptionsByCollectionID": true,
	"PruneInaccessibleSubscriptionsOnUnpublish":   true,
}

type parsedSQLQuery struct {
	file string
	name string
	cmd  string
	body string
}

func discoverUserOwnedTables(t *testing.T) []string {
	t.Helper()
	ctx := t.Context()
	d, err := Open(ctx, filepath.Join(t.TempDir(), "isolation.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	rows, err := d.reader.QueryContext(ctx, `
		SELECT name FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND name NOT LIKE 'goose_%'
		ORDER BY name`)
	if err != nil {
		t.Fatalf("list sqlite_master tables: %v", err)
	}
	defer rows.Close()

	var allTables []string
	for rows.Next() {
		var tbl string
		if err := rows.Scan(&tbl); err != nil {
			t.Fatalf("scan table name: %v", err)
		}
		allTables = append(allTables, tbl)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate tables: %v", err)
	}

	var owned []string
	for _, tbl := range allTables {
		if tableHasOwnerColumn(ctx, t, d, tbl) {
			owned = append(owned, tbl)
		}
	}

	requiredOwned := []string{
		"sessions",
		"password_reset_tokens",
		"user_identities",
		"webauthn_credentials",
		"job_runs",
		"user_overlays",
		"user_overlay_synonyms",
		"user_overlay_tags",
		"user_overlay_reading_rules",
		"user_overlay_custom_readings",
		"user_overlay_meaning_rules",
		"collections",
		"collection_members",
		"collection_subscriptions",
		"study_sessions",
		"study_session_cards",
		"srs_user_settings",
		"srs_user_card_types",
		"srs_deck_enrollments",
		"srs_deck_enrollment_card_types",
		"srs_cards",
		"srs_review_logs",
		"srs_lesson_sessions",
		"srs_lesson_session_entries",
		"srs_lesson_session_cards",
	}
	for _, required := range requiredOwned {
		if !slices.Contains(owned, required) {
			t.Fatalf("expected user-owned table %q to be discovered (got %v)", required, owned)
		}
	}
	for _, parentAuthTbl := range []string{
		"collection_locales",
		"collection_items",
		"collection_item_overlay_translations",
		"collection_item_overlay_synonyms",
		"collection_item_overlay_reading_rules",
		"collection_item_overlay_custom_readings",
		"collection_item_overlay_meaning_rules",
	} {
		if slices.Contains(owned, parentAuthTbl) {
			t.Fatalf("expected parent-authorized table %s not to be in owned tables (got %v)", parentAuthTbl, owned)
		}
	}
	return owned
}

func tableHasOwnerColumn(ctx context.Context, t *testing.T, d *DB, tbl string) bool {
	t.Helper()

	colRows, err := d.reader.QueryContext(ctx, `PRAGMA table_info("`+strings.ReplaceAll(tbl, `"`, `""`)+`")`)
	if err != nil {
		t.Fatalf("pragma table_info(%s): %v", tbl, err)
	}
	defer func() {
		_ = colRows.Close()
	}()

	for colRows.Next() {
		var (
			cid     int
			colName string
			colType string
			notNull int
			dflt    any
			pk      int
		)
		if err := colRows.Scan(&cid, &colName, &colType, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan pragma(%s): %v", tbl, err)
		}
		if colName == "user_id" || colName == "owner_user_id" {
			return true
		}
	}
	if err := colRows.Err(); err != nil {
		t.Fatalf("iterate pragma(%s): %v", tbl, err)
	}
	return false
}

func loadAllSQLQueries(t *testing.T) []parsedSQLQuery {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("queries", "*.sql"))
	if err != nil {
		t.Fatalf("glob queries: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no sql files found in queries/")
	}

	var queries []parsedSQLQuery
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		text := string(raw)
		matches := queryHeaderRe.FindAllStringSubmatchIndex(text, -1)
		for i, m := range matches {
			name := text[m[2]:m[3]]
			cmd := text[m[4]:m[5]]
			start := m[1]
			end := len(text)
			if i+1 < len(matches) {
				end = matches[i+1][0]
			}
			body := strings.TrimSpace(text[start:end])
			queries = append(queries, parsedSQLQuery{
				file: filepath.Base(file),
				name: name,
				cmd:  cmd,
				body: body,
			})
		}
	}
	return queries
}

func TestSQLIsolationInvariants(t *testing.T) {
	ownedTables := discoverUserOwnedTables(t)
	escaped := make([]string, 0, len(ownedTables))
	for _, tbl := range ownedTables {
		escaped = append(escaped, regexp.QuoteMeta(tbl))
	}
	userOwnedRe := regexp.MustCompile(`(?is)\b(` + strings.Join(escaped, "|") + `)\b`)

	queries := loadAllSQLQueries(t)
	if len(queries) == 0 {
		t.Fatal("expected parsed SQL queries")
	}

	seenQueries := make(map[string]string, len(queries))
	for _, q := range queries {
		seenQueries[q.name] = q.file
		mainStmt := stripCommentsAndCTEPreamble(q.body)
		whereClause := extractWhereClause(mainStmt)

		if q.file == "overlays.sql" && (systemUserTableAllowlist[q.name] || collectionReBACAllowlist[q.name]) {
			t.Errorf("%s (%s): overlays.sql queries must never be allowlisted", q.name, q.file)
		}

		if sensitiveStarRe.MatchString(q.body) {
			t.Errorf("%s (%s): must not use SELECT * or alias.* on sensitive auth tables", q.name, q.file)
		}

		if updateDelRe.MatchString(mainStmt) {
			hasReturning := q.cmd == "one" && returningRe.MatchString(mainStmt)
			if q.cmd != "execrows" && !hasReturning {
				t.Errorf("%s (%s): UPDATE/DELETE must use :execrows (or :one with RETURNING), got :%s", q.name, q.file, q.cmd)
			}
		}

		isAllowlisted := systemUserTableAllowlist[q.name] || collectionReBACAllowlist[q.name]
		if userOwnedRe.MatchString(q.body) && !isAllowlisted {
			if insertRe.MatchString(mainStmt) {
				if !userIDInsertRe.MatchString(mainStmt) {
					t.Errorf("%s (%s): INSERT into user-owned table must specify user_id / owner_user_id", q.name, q.file)
				}
			} else {
				if !userIDWhereRe.MatchString(whereClause) {
					t.Errorf("%s (%s): query touches user-owned table without (owner_)user_id = ? in WHERE", q.name, q.file)
				}
				if hasTopLevelORInWhere(mainStmt) {
					t.Errorf("%s (%s): user-owned table query must not contain top-level OR in WHERE", q.name, q.file)
				}
			}
		}

		if strings.Contains(q.name, "Own") {
			if insertRe.MatchString(mainStmt) {
				if !userIDInsertRe.MatchString(mainStmt) {
					t.Errorf("%s (%s): Own* INSERT must specify user_id / owner_user_id", q.name, q.file)
				}
			} else {
				targetsUsersOnly := usersTableRe.MatchString(mainStmt) && !userOwnedRe.MatchString(mainStmt)
				hasUserScope := userIDWhereRe.MatchString(whereClause)
				hasUsersIDScope := targetsUsersOnly && idWhereRe.MatchString(whereClause)
				if !hasUserScope && !hasUsersIDScope {
					t.Errorf("%s (%s): Own* query must scope WHERE clause by (owner_)user_id = ? (or users.id = ? on users table)", q.name, q.file)
				}
				if hasTopLevelORInWhere(mainStmt) {
					t.Errorf("%s (%s): Own* query must not contain top-level OR in WHERE", q.name, q.file)
				}
			}
		}
	}

	for name := range systemUserTableAllowlist {
		file, ok := seenQueries[name]
		if !ok {
			t.Errorf("systemUserTableAllowlist entry %q does not match any query in queries/*.sql", name)
		}
		if file == "overlays.sql" {
			t.Errorf("systemUserTableAllowlist must not contain overlays.sql query %q", name)
		}
		if collectionReBACAllowlist[name] {
			t.Errorf("query %q must not appear in both systemUserTableAllowlist and collectionReBACAllowlist", name)
		}
	}
	for name := range collectionReBACAllowlist {
		file, ok := seenQueries[name]
		if !ok {
			t.Errorf("collectionReBACAllowlist entry %q does not match any query in queries/*.sql", name)
		}
		if file != "collections.sql" {
			t.Errorf("collectionReBACAllowlist entry %q belongs to %q, want collections.sql", name, file)
		}
	}
}

func stripCommentsAndCTEPreamble(sqlBody string) string {
	clean := blockCommentRe.ReplaceAllString(sqlBody, " ")
	clean = lineCommentRe.ReplaceAllString(clean, " ")
	clean = strings.TrimSpace(clean)

	upper := strings.ToUpper(clean)
	if !strings.HasPrefix(upper, "WITH") || (len(upper) > 4 && !isSQLBoundary(upper[4])) {
		return clean
	}
	// Advance past WITH [RECURSIVE] cte AS (...), ... until main SELECT/INSERT/UPDATE/DELETE.
	i := 4
	depth := 0
	for i < len(clean) {
		switch clean[i] {
		case '(':
			depth++
			i++
			continue
		case ')':
			if depth > 0 {
				depth--
			}
			i++
			continue
		}
		if depth == 0 {
			for _, kw := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
				if strings.HasPrefix(upper[i:], kw) {
					prevOK := i == 0 || isSQLBoundary(upper[i-1]) || clean[i-1] == ')'
					nextOK := i+len(kw) == len(upper) || isSQLBoundary(upper[i+len(kw)])
					if prevOK && nextOK {
						return strings.TrimSpace(clean[i:])
					}
				}
			}
		}
		i++
	}
	return clean
}

func extractWhereClause(sqlStmt string) string {
	loc := whereSplitRe.FindStringIndex(sqlStmt)
	if loc == nil {
		return ""
	}
	return sqlStmt[loc[1]:]
}

func hasTopLevelORInWhere(sqlStmt string) bool {
	whereClause := extractWhereClause(sqlStmt)
	if whereClause == "" {
		return false
	}
	depth := 0
	upper := strings.ToUpper(whereClause)
	for i := 0; i < len(upper); i++ {
		switch upper[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		}
		if depth != 0 {
			continue
		}
		if strings.HasPrefix(upper[i:], "ORDER BY") ||
			strings.HasPrefix(upper[i:], "LIMIT") ||
			strings.HasPrefix(upper[i:], "RETURNING") {
			break
		}
		if strings.HasPrefix(upper[i:], "OR") {
			prevOK := i == 0 || isSQLBoundary(upper[i-1])
			nextOK := i+2 == len(upper) || isSQLBoundary(upper[i+2])
			if prevOK && nextOK {
				return true
			}
		}
	}
	return false
}

func isSQLBoundary(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '(' || b == ')' || b == ','
}
