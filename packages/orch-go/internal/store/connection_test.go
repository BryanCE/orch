package store_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type migrationRecord struct {
	ID        int64   `json:"id"`
	Hash      string  `json:"hash"`
	CreatedAt float64 `json:"created_at"`
	Name      *string `json:"name"`
	AppliedAt *string `json:"applied_at"`
}

func scriptSnapshot(t *testing.T, dir string) ([]json.RawMessage, []migrationRecord) {
	t.Helper()
	calls := parity.Calls(t, "scripts/parity/store/connection.ts", dir)
	if len(calls) != 7 {
		t.Fatalf("expected schema, migrations, live presence, store utility and replaced calls, got %d", len(calls))
	}
	var schema []json.RawMessage
	if err := json.Unmarshal(calls[0].Result, &schema); err != nil {
		t.Fatal(err)
	}
	var migrations []migrationRecord
	if err := json.Unmarshal(calls[1].Result, &migrations); err != nil {
		t.Fatal(err)
	}
	return schema, migrations
}

func goSnapshot(t *testing.T, s *store.Store) ([]json.RawMessage, []migrationRecord) {
	t.Helper()
	rows, err := s.DB().Query(context.Background(), store.Stmt("SELECT type, name, tbl_name, sql FROM sqlite_master ORDER BY type, name"))
	if err != nil {
		t.Fatal(err)
	}
	var schema []json.RawMessage
	for rows.Next() {
		var typ, name, table string
		var statement sql.NullString
		if err := rows.Scan(&typ, &name, &table, &statement); err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(struct {
			Type  string  `json:"type"`
			Name  string  `json:"name"`
			Table string  `json:"tbl_name"`
			SQL   *string `json:"sql"`
		}{typ, name, table, nullableString(statement)})
		if err != nil {
			t.Fatal(err)
		}
		schema = append(schema, encoded)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	rows, err = s.DB().Query(context.Background(), store.Stmt("SELECT id, hash, created_at, name, applied_at FROM __drizzle_migrations ORDER BY id"))
	if err != nil {
		t.Fatal(err)
	}
	var migrations []migrationRecord
	for rows.Next() {
		var record migrationRecord
		var name, appliedAt sql.NullString
		if err := rows.Scan(&record.ID, &record.Hash, &record.CreatedAt, &name, &appliedAt); err != nil {
			t.Fatal(err)
		}
		record.Name = nullableString(name)
		record.AppliedAt = nullableString(appliedAt)
		migrations = append(migrations, record)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	return schema, migrations
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

// schemaRows decodes schema rows, so two encodings of one row compare equal: JavaScript and Go
// escape different characters in a JSON string.
func schemaRows(t *testing.T, rows []json.RawMessage) []map[string]any {
	t.Helper()
	decoded := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		var fields map[string]any
		if err := json.Unmarshal(row, &fields); err != nil {
			t.Fatal(err)
		}
		decoded = append(decoded, fields)
	}
	return decoded
}

func assertSnapshots(t *testing.T, expectedSchema []json.RawMessage, expectedMigrations []migrationRecord, actualSchema []json.RawMessage, actualMigrations []migrationRecord) {
	t.Helper()
	if !reflect.DeepEqual(schemaRows(t, expectedSchema), schemaRows(t, actualSchema)) {
		t.Fatalf("schema differs\nexpected: %s\nactual: %s", mustJSON(expectedSchema), mustJSON(actualSchema))
	}
	if len(expectedMigrations) != len(actualMigrations) {
		t.Fatalf("migration count differs: %d != %d", len(expectedMigrations), len(actualMigrations))
	}
	for i, want := range expectedMigrations {
		assertMigrationRecord(t, i, want, actualMigrations[i])
	}
}

func assertMigrationRecord(t *testing.T, i int, want, got migrationRecord) {
	if want.ID != got.ID || want.Hash != got.Hash || want.CreatedAt != got.CreatedAt || !reflect.DeepEqual(want.Name, got.Name) {
		t.Errorf("migration %d differs: expected %#v, got %#v", i, want, got)
	}
	if want.AppliedAt == nil || got.AppliedAt == nil {
		t.Errorf("migration %d applied_at is null", i)
		return
	}
	checkMigrationAppliedAt(t, i, *want.AppliedAt, *got.AppliedAt)
}

func checkMigrationAppliedAt(t *testing.T, i int, wantAt, gotAt string) {
	wantTime, wantErr := time.Parse(time.RFC3339Nano, wantAt)
	gotTime, gotErr := time.Parse(time.RFC3339Nano, gotAt)
	if wantErr != nil || gotErr != nil || wantTime.Location() != time.UTC || gotTime.Location() != time.UTC {
		t.Errorf("migration %d applied_at is not an ISO UTC timestamp: %q, %q", i, wantAt, gotAt)
	}
}

func mustJSON(value any) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

func TestStoreExists(t *testing.T) {
	dir := types.OrchDir(t.TempDir())
	if store.StoreExists(dir) {
		t.Fatal("StoreExists() = true before the database exists")
	}
	if err := os.WriteFile(filepath.Join(string(dir), orchd.StoreFilesDatabase), []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}
	if !store.StoreExists(dir) {
		t.Fatal("StoreExists() = false after the database exists")
	}
}

func TestLivePresenceHoldersParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/connection.ts", dir)
	got, err := store.LivePresenceHolders(types.OrchDir(dir), testprobe.Process{})
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, calls[2], got)
	parity.Same(t, calls[3], store.DatabasePath(types.OrchDir(dir)))
	parity.Same(t, calls[4], store.StoreFiles(types.OrchDir(dir)))
	parity.Same(t, calls[5], store.StoreRebuildRemedy(types.OrchDir(dir)))
}

func TestHandleTracksItsStoreFile(t *testing.T) {
	dir := t.TempDir()
	handle, err := store.OpenHandle(context.Background(), dir, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Error(err)
		}
	})
	if handle.StoreReplaced() {
		t.Fatal("a newly opened store reads as replaced")
	}
	path := store.DatabasePath(types.OrchDir(dir))
	if err := os.Rename(path, path+".old"); err != nil {
		t.Skipf("cannot move an open store file here: %v", err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !handle.StoreReplaced() {
		t.Fatal("a replaced store file reads as unchanged")
	}
}

func TestAssertStoreRecreatable(t *testing.T) {
	t.Setenv(orchd.LaunchEnv, "")
	dir := types.OrchDir(t.TempDir())
	if err := store.AssertStoreRecreatable(dir, testprobe.Process{}); err != nil {
		t.Fatalf("AssertStoreRecreatable returned %v", err)
	}
	t.Setenv(orchd.LaunchEnv, "malformed")
	want := orchd.LaunchEnv + ` is set but is not an agent id: "malformed"`
	if err := store.AssertStoreRecreatable(dir, testprobe.Process{}); err == nil || err.Error() != want {
		t.Fatalf("AssertStoreRecreatable error = %v, want %q", err, want)
	}
}

func TestOpenMatchesTypeScriptStore(t *testing.T) {
	tsDir := t.TempDir()
	wantSchema, wantMigrations := scriptSnapshot(t, tsDir)
	goDir := t.TempDir()
	gotStore, err := store.Open(context.Background(), goDir, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	gotSchema, gotMigrations := goSnapshot(t, gotStore)
	assertSnapshots(t, wantSchema, wantMigrations, gotSchema, gotMigrations)
	if err := gotStore.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTypeScriptDoesNotReapplyGoMigrations(t *testing.T) {
	dir := t.TempDir()
	opened, err := store.Open(context.Background(), dir, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	beforeSchema, beforeMigrations := goSnapshot(t, opened)
	if err := opened.Close(); err != nil {
		t.Fatal(err)
	}
	afterSchema, afterMigrations := scriptSnapshot(t, dir)
	assertSnapshots(t, beforeSchema, beforeMigrations, afterSchema, afterMigrations)
}

func TestOpenDoesNotReapplyTypeScriptMigrations(t *testing.T) {
	dir := t.TempDir()
	wantSchema, wantMigrations := scriptSnapshot(t, dir)
	opened, err := store.Open(context.Background(), dir, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	gotSchema, gotMigrations := goSnapshot(t, opened)
	assertSnapshots(t, wantSchema, wantMigrations, gotSchema, gotMigrations)
	if err := opened.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentOpenAppliesMigrationsOnce(t *testing.T) {
	dir := t.TempDir()
	results := make(chan error, 2)
	stores := make(chan *store.Store, 2)
	for range 2 {
		go func() {
			s, err := store.Open(context.Background(), dir, 5*time.Second)
			results <- err
			stores <- s
		}()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	first, second := <-stores, <-stores
	if first == nil || second == nil {
		t.Fatal("concurrent open returned a nil store")
	}
	_, migrations := goSnapshot(t, first)
	if len(migrations) != len(store.Migrations) {
		t.Fatalf("migration rows = %d, want %d", len(migrations), len(store.Migrations))
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
}
