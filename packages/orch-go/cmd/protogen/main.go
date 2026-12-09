// Command protogen writes internal/protocol/rpc_gen.go from packages/orch/protocol/rpc.schema.json.
// Run it from packages/orch-go. With -check it writes nothing and fails when the file is not what
// the schema says now.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/protogen"
)

func main() {
	schema := flag.String("schema", "../orch/protocol/rpc.schema.json", "the protocol schema to read")
	out := flag.String("out", "internal/protocol/rpc_gen.go", "the Go file to write")
	check := flag.Bool("check", false, "fail when the file is out of date instead of writing it")
	flag.Parse()
	if err := run(*schema, *out, *check); err != nil {
		fmt.Fprintln(os.Stderr, "protogen:", err)
		os.Exit(1)
	}
}

func run(schemaPath, outPath string, check bool) error {
	data, err := os.ReadFile(schemaPath)
	if err != nil {
		return err
	}
	source, err := protogen.Generate(data)
	if err != nil {
		return err
	}
	if check {
		current, err := os.ReadFile(outPath)
		if err != nil || !bytes.Equal(current, source) {
			return fmt.Errorf("%s does not match %s; run `bun run protocol`", outPath, schemaPath)
		}
		return nil
	}
	if err := os.WriteFile(outPath, source, 0o644); err != nil {
		return err
	}
	fmt.Println("protogen: wrote", outPath)
	return nil
}
