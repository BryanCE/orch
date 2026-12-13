// Command apigen writes package orchd (internal/orchd) and package wire's method types from the
// OpenAPI document, package store's
// generated files from the store schema and the migrations, and, from the settings file schemas,
// package fileschema's copy of them and package types' declaration of the file. Run it from
// packages/orch-go. With -check it writes nothing and fails when
// a file is not what its source says now.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BryanCE/orch/packages/orch-go/internal/apigen"
)

func main() {
	spec := flag.String("spec", "../orch/protocol/openapi.json", "the OpenAPI document to read")
	out := flag.String("out", "internal/orchd", "the package directory to write")
	wireOut := flag.String("wire-out", "internal/protocol/wire", "the directory of package wire")
	storeSpec := flag.String("store-spec", "../orch/protocol/store-schema.json", "the store schema to read")
	storeOut := flag.String("store-out", "internal/store", "the directory of package store")
	migrations := flag.String("migrations", "../orch/drizzle", "the Drizzle migrations folder")
	settingsSpec := flag.String("settings-spec", "../orch/protocol/settings-schema.json", "the settings file schemas to read")
	settingsOut := flag.String("settings-out", "internal/settings/fileschema", "the directory of package fileschema")
	typesOut := flag.String("types-out", "internal/types", "the directory of package types")
	check := flag.Bool("check", false, "fail when a file is out of date instead of writing it")
	flag.Parse()
	if err := run(*spec, *out, apigen.Files, *check); err != nil {
		fmt.Fprintln(os.Stderr, "apigen:", err)
		os.Exit(1)
	}
	if err := run(*spec, *wireOut, apigen.WireFiles, *check); err != nil {
		fmt.Fprintln(os.Stderr, "apigen:", err)
		os.Exit(1)
	}
	if err := run(*storeSpec, *storeOut, apigen.StoreFiles, *check); err != nil {
		fmt.Fprintln(os.Stderr, "apigen:", err)
		os.Exit(1)
	}
	if err := run(*migrations, *storeOut, apigen.MigrationFiles, *check); err != nil {
		fmt.Fprintln(os.Stderr, "apigen:", err)
		os.Exit(1)
	}
	if err := run(*settingsSpec, *settingsOut, apigen.SettingsFiles, *check); err != nil {
		fmt.Fprintln(os.Stderr, "apigen:", err)
		os.Exit(1)
	}
	if err := run(*settingsSpec, *typesOut, apigen.SettingsTypes, *check); err != nil {
		fmt.Fprintln(os.Stderr, "apigen:", err)
		os.Exit(1)
	}
}

func run(specPath, outDir string, files func(string) (map[string][]byte, error), check bool) error {
	generated, err := files(specPath)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(generated))
	for name := range generated {
		names = append(names, name)
	}
	sort.Strings(names)
	if !check {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			return err
		}
	}
	for _, name := range names {
		path := filepath.Join(outDir, name)
		if check {
			current, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(current, generated[name]) {
				return fmt.Errorf("%s does not match %s; run `bun run protocol`", path, specPath)
			}
			continue
		}
		if err := os.WriteFile(path, generated[name], 0o644); err != nil {
			return err
		}
		fmt.Println("apigen: wrote", path)
	}
	return nil
}
