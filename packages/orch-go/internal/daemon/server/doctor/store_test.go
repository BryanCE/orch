package doctor

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// makeParityStore builds the store the TypeScript script made at dir, which the script removed when
// it finished: every declared table with one text column, and when withMigrations is set the
// migrations table holding two applied rows. A table named omit is left out.
func makeParityStore(t *testing.T, dir string, withMigrations bool, omit string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, orchd.StoreFilesDatabase))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	statements := make([]string, 0)
	if withMigrations {
		statements = append(statements,
			"CREATE TABLE "+drizzleMigrationsTable+" (applied_at INTEGER)",
			"INSERT INTO "+drizzleMigrationsTable+" (applied_at) VALUES (1), (2)")
	}
	for _, table := range declaredStoreTables() {
		if table != omit {
			statements = append(statements, `CREATE TABLE "`+table+`" (id TEXT)`)
		}
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCheckStoreParity(t *testing.T) {
	for _, c := range parity.LiveCalls(t, "scripts/parity/daemon/server/doctor/store.ts") {
		if c.Fn != "CheckStore" {
			t.Fatalf("unknown parity function %q", c.Fn)
		}
		dir := parity.Arg[string](t, c, 0)
		// The script deletes its directories before it exits, so the stores are rebuilt here.
		switch filepath.Base(dir) {
		case "old":
			makeParityStore(t, dir, false, "")
		case "incomplete":
			makeParityStore(t, dir, true, "outbox")
		case "healthy":
			makeParityStore(t, dir, true, "")
		}
		parity.Same(t, c, CheckStore(dir))
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
	}
}
