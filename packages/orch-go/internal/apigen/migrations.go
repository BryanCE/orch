package apigen

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type migrationRecord struct {
	Name         string
	Hash         string
	FolderMillis int64
	Statements   []string
}

// MigrationFiles returns migrations.gen.go for package store from a Drizzle migrations folder.
func MigrationFiles(folder string) (map[string][]byte, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	migrations := make([]migrationRecord, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		path := filepath.Join(folder, name, "migration.sql")
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read migration %s: %w", path, err)
		}
		if len(name) < 14 {
			return nil, fmt.Errorf("migration folder %q does not start with a 14-digit timestamp", name)
		}
		date, err := time.Parse("20060102150405", name[:14])
		if err != nil {
			return nil, fmt.Errorf("parse migration folder timestamp %q: %w", name, err)
		}
		digest := sha256.Sum256(data)
		parts := strings.Split(string(data), "--> statement-breakpoint")
		migrations = append(migrations, migrationRecord{
			Name:         name,
			Hash:         fmt.Sprintf("%x", digest),
			FolderMillis: date.UTC().UnixMilli(),
			Statements:   parts,
		})
	}
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].Name < migrations[j].Name })
	source, err := migrationSource(migrations)
	if err != nil {
		return nil, err
	}
	return map[string][]byte{"migrations.gen.go": source}, nil
}

func migrationSource(migrations []migrationRecord) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString(storeHeader)
	fmt.Fprintf(&out, "package %s\n\n", StorePackage)
	out.WriteString("// Migration is one Drizzle migration folder and its SQL statements.\ntype Migration struct {\n\tName string\n\tHash string\n\tFolderMillis int64\n\tStatements []string\n}\n\n")
	out.WriteString("var Migrations = []Migration{\n")
	for _, migration := range migrations {
		fmt.Fprintf(&out, "\t{Name: %s, Hash: %s, FolderMillis: %d, Statements: []string{", strconv.Quote(migration.Name), strconv.Quote(migration.Hash), migration.FolderMillis)
		for i, statement := range migration.Statements {
			if i > 0 {
				out.WriteString(", ")
			}
			out.WriteString(strconv.Quote(statement))
		}
		out.WriteString("}},\n")
	}
	out.WriteString("}\n")
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated migrations: %w", err)
	}
	return formatted, nil
}
