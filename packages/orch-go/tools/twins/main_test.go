package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const generatedSource = "package orchd\n\ntype HostOs string\n\nconst (\n\tHostOsLinux HostOs = \"linux\"\n\tHostOsWindows HostOs = \"windows\"\n)\n\ntype Host struct {\n\tDest string `json:\"dest\"`\n\tName string `json:\"name\"`\n\tPort *int64 `json:\"port,omitempty\"`\n\tUser string `json:\"user\"`\n\tSeen int64 `json:\"seen\"`\n}\n"

const handSource = "package types\n\ntype HostOs string\n\nconst (\n\tHostOsLinux HostOs = \"linux\"\n\tHostOsWindows HostOs = \"windows\"\n)\n\ntype Host = orchd.Host\n\ntype LinkedHost struct {\n\tDest string `json:\"dest\"`\n\tName string `json:\"name\"`\n\tPort int64 `json:\"port,omitempty\"`\n\tUser string `json:\"user\"`\n\tSeen int64 `json:\"seen\"`\n}\n\ntype Lane struct {\n\tName string `json:\"name\"`\n\tDest string `json:\"dest\"`\n\tDepth int `json:\"depth\"`\n\tOwner string `json:\"owner\"`\n}\n\ntype Pair struct {\n\tDest string `json:\"dest\"`\n\tName string `json:\"name\"`\n}\n"

func writeModule(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range map[string]string{"internal/orchd/orchd.gen.go": generatedSource, "internal/types/host.go": handSource, "internal/types/host_test.go": handSource} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func twinReport(t *testing.T, generated, hand string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range map[string]string{"internal/orchd/orchd.gen.go": generated, "internal/types/hand.go": hand} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	check(root, "twins-baseline.json", false, &out)
	return out.String()
}

func TestSameKeysWithSameKindsAreATwin(t *testing.T) {
	generated := "package orchd\n\ntype Out struct {\n\tA string `json:\"a\"`\n\tB []string `json:\"b\"`\n\tC int `json:\"c\"`\n\tD bool `json:\"d\"`\n}\n"
	hand := "package types\n\ntype Count int64\n\ntype In struct {\n\tA string `json:\"a\"`\n\tB []int `json:\"b\"`\n\tC *Count `json:\"c\"`\n\tD bool `json:\"d\"`\n}\n"
	if printed := twinReport(t, generated, hand); !strings.Contains(printed, "internal/types.In ~ internal/orchd.Out: 100%") {
		t.Errorf("same kinds are a twin: %s", printed)
	}
}

func TestSameKeysWithDifferentKindsAreNoTwin(t *testing.T) {
	generated := "package orchd\n\ntype Out struct {\n\tA string `json:\"a\"`\n\tB float64 `json:\"b\"`\n\tC int `json:\"c\"`\n\tD bool `json:\"d\"`\n}\n"
	hand := "package types\n\ntype In struct {\n\tA string `json:\"a\"`\n\tB []string `json:\"b\"`\n\tC int `json:\"c\"`\n\tD bool `json:\"d\"`\n}\n"
	if printed := twinReport(t, generated, hand); strings.Contains(printed, "types.In") {
		t.Errorf("a slice and a number are two types: %s", printed)
	}
}

func TestARequiredKeyAndAnOptionalKeyAreNoTwin(t *testing.T) {
	generated := "package orchd\n\ntype Out struct {\n\tA string `json:\"a,omitzero\"`\n\tB string `json:\"b,omitzero\"`\n\tC int `json:\"c,omitzero\"`\n}\n"
	hand := "package types\n\ntype In struct {\n\tA string `json:\"a\"`\n\tB string `json:\"b\"`\n\tC int `json:\"c\"`\n}\n"
	if printed := twinReport(t, generated, hand); strings.Contains(printed, "types.In") {
		t.Errorf("a resolved value and its optional file layer are two schemas: %s", printed)
	}
}

func TestAnUnknownKindMatchesAnyKind(t *testing.T) {
	generated := "package orchd\n\ntype Out struct {\n\tA string `json:\"a\"`\n\tB string `json:\"b\"`\n\tC int `json:\"c\"`\n}\n"
	hand := "package types\n\ntype In struct {\n\tA string `json:\"a\"`\n\tB any `json:\"b\"`\n\tC int `json:\"c\"`\n}\n"
	if printed := twinReport(t, generated, hand); !strings.Contains(printed, "internal/types.In ~ internal/orchd.Out: 100%") {
		t.Errorf("any matches a string: %s", printed)
	}
}

func TestAHandStructWithTheKeysOfAGeneratedOneIsATwin(t *testing.T) {
	root := writeModule(t)
	var out bytes.Buffer
	code := check(root, "twins-baseline.json", false, &out)
	printed := out.String()
	if code != 1 || !strings.Contains(printed, "check:twins FAIL internal/types.LinkedHost ~ internal/orchd.Host: 100% of the keys are the same. Declare `type LinkedHost = orchd.Host`.") || !strings.Contains(printed, "check:twins FIX twins with \"One declaration\"") {
		t.Fatalf("the twin fails: %d %s", code, printed)
	}
	if !strings.Contains(printed, "check:twins FAIL internal/types.HostOs ~ internal/orchd.HostOs: 100% of the values are the same.") {
		t.Errorf("the enum twin fails: %s", printed)
	}
	for _, spared := range []string{"Lane", "Pair", "types.Host "} {
		if strings.Contains(printed, spared) {
			t.Errorf("%s is no twin: %s", spared, printed)
		}
	}
	if strings.Count(printed, "LinkedHost ~") != 1 {
		t.Errorf("a test file holds no twin: %s", printed)
	}
}
