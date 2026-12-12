// Command apigen writes package orchd (internal/orchd) from packages/orch/protocol/openapi.json.
// Run it from packages/orch-go. With -check it writes nothing and fails when a file is not what
// the document says now.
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
	check := flag.Bool("check", false, "fail when a file is out of date instead of writing it")
	flag.Parse()
	if err := run(*spec, *out, *check); err != nil {
		fmt.Fprintln(os.Stderr, "apigen:", err)
		os.Exit(1)
	}
}

func run(specPath, outDir string, check bool) error {
	files, err := apigen.Files(specPath)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(files))
	for name := range files {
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
			if err != nil || !bytes.Equal(current, files[name]) {
				return fmt.Errorf("%s does not match %s; run `bun run protocol`", path, specPath)
			}
			continue
		}
		if err := os.WriteFile(path, files[name], 0o644); err != nil {
			return err
		}
		fmt.Println("apigen: wrote", path)
	}
	return nil
}
