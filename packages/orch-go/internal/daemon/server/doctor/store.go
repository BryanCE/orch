// Package doctor contains shared doctor checks.
package doctor

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	_ "modernc.org/sqlite"
)

const storeCheckID = "store"
const storeCheckLabel = "Store"
const drizzleMigrationsTable = "__drizzle_migrations"

var createTableName = regexp.MustCompile("(?i)^\\s*CREATE\\s+TABLE\\s+[`\\\"]?([^`\\\"\\s(]+)")
var renameTableName = regexp.MustCompile("(?i)^\\s*ALTER\\s+TABLE\\s+[`\\\"]?([^`\\\"\\s]+)[`\\\"]?\\s+RENAME\\s+TO\\s+[`\\\"]?([^`\\\"\\s;]+)")

// CheckStore checks that the store exists, records migrations, and has every declared table.
func CheckStore(orchDir string) types.CheckResult {
	file := filepath.Join(orchDir, orchd.StoreFilesDatabase)
	if _, err := os.Stat(file); err != nil {
		return types.CheckResult{ID: storeCheckID, Label: storeCheckLabel, Status: types.CheckStatusWarn, Detail: orchd.StoreFilesDatabase + " is absent"}
	}

	db, err := openStoreCheck(file)
	if err != nil {
		return storeFailure("cannot open " + orchd.StoreFilesDatabase + ": " + err.Error())
	}
	defer db.Close()

	present, err := storeTables(db)
	if err != nil {
		return storeFailure("cannot open " + orchd.StoreFilesDatabase + ": " + err.Error())
	}
	if _, ok := present[drizzleMigrationsTable]; !ok {
		return storeFailure(orchd.StoreFilesDatabase + " predates orch's migrations. " + store.StoreRebuildRemedy(types.OrchDir(orchDir)))
	}
	missing := make([]string, 0)
	for _, table := range declaredStoreTables() {
		if _, ok := present[table]; !ok {
			missing = append(missing, table)
		}
	}
	if len(missing) > 0 {
		return storeFailure("missing store tables: " + strings.Join(missing, ", "))
	}
	var applied int64
	if err := db.QueryRow("SELECT COUNT(*) AS applied FROM " + drizzleMigrationsTable).Scan(&applied); err != nil {
		return storeFailure("cannot open " + orchd.StoreFilesDatabase + ": " + err.Error())
	}
	noun := "applied migrations"
	if applied == 1 {
		noun = "applied migration"
	}
	return types.CheckResult{ID: storeCheckID, Label: storeCheckLabel, Status: types.CheckStatusOk, Detail: fmt.Sprintf("store healthy at %d %s", applied, noun)}
}

func openStoreCheck(file string) (*sql.DB, error) {
	return sql.Open("sqlite", "file:"+filepath.ToSlash(file)+"?mode=ro")
}

func storeTables(db *sql.DB) (map[string]struct{}, error) {
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type = 'table'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	present := make(map[string]struct{})
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		present[name] = struct{}{}
	}
	return present, rows.Err()
}

func declaredStoreTables() []string {
	seen := make(map[string]struct{})
	renamed := make(map[string]string)
	var tables []string
	for _, migration := range store.Migrations {
		for _, statement := range migration.Statements {
			if match := renameTableName.FindStringSubmatch(statement); len(match) == 3 {
				renamed[match[1]] = match[2]
				continue
			}
			match := createTableName.FindStringSubmatch(statement)
			if len(match) == 2 {
				if _, ok := seen[match[1]]; !ok {
					seen[match[1]] = struct{}{}
					tables = append(tables, match[1])
				}
			}
		}
	}
	for index, table := range tables {
		for renamed[table] != "" {
			table = renamed[table]
		}
		tables[index] = table
	}
	return tables
}

func storeFailure(detail string) types.CheckResult {
	return types.CheckResult{ID: storeCheckID, Label: storeCheckLabel, Status: types.CheckStatusFail, Detail: detail}
}


