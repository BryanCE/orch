package main

import (
	"go/token"
	"slices"
	"testing"
)

func scanned(t *testing.T, source string) []string {
	t.Helper()
	files := token.NewFileSet()
	file := files.AddFile("sample.go", -1, len(source))
	tokens, positions := scanSourceTokens([]byte(source), file)
	if len(tokens) != len(positions) {
		t.Fatalf("%d tokens, %d positions", len(tokens), len(positions))
	}
	return tokens
}

func TestErrorCheckIsOneToken(t *testing.T) {
	tokens := scanned(t, "a, err := load(x)\nif err != nil {\n\treturn Result{}, err\n}\nuse(a)\n")
	want := []string{"name", ",", "name", ":=", "name", "(", "name", ")", ";", "errcheck", ";", "name", "(", "name", ")", ";"}
	if !slices.Equal(tokens, want) {
		t.Fatalf("tokens = %q, want %q", tokens, want)
	}
}

func TestOtherComparisonStays(t *testing.T) {
	tokens := scanned(t, "if a != b {\n\treturn a\n}\n")
	if slices.Contains(tokens, "errcheck") {
		t.Fatalf("a comparison of two names other than err and nil was folded: %q", tokens)
	}
}
