package commands

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnreachedOrchd(t *testing.T) {
	finding := unreachedOrchd(errors.New("socket gone"))
	if finding.Id != "orchd-reach" || finding.Label != "orchd reach" || string(finding.Status) != "fail" {
		t.Errorf("finding = %+v", finding)
	}
	if finding.Detail != "this CLI could not reach orchd: socket gone" {
		t.Errorf("detail = %q", finding.Detail)
	}
}

func TestIsTerminal(t *testing.T) {
	if IsTerminal(nil) {
		t.Error("nil file is not a terminal")
	}
	file, err := os.Create(filepath.Join(t.TempDir(), "plain"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if IsTerminal(file) {
		t.Error("a regular file is not a terminal")
	}
}

func TestCurrentProjectRoot(t *testing.T) {
	t.Setenv("ORCH_PROJECT", "/stamped")
	root, err := currentProjectRoot()
	if err != nil || root != "/stamped" {
		t.Errorf("root = %q, %v", root, err)
	}
	t.Setenv("ORCH_PROJECT", "")
	root, err = currentProjectRoot()
	cwd, _ := os.Getwd()
	if err != nil || root != cwd || strings.TrimSpace(root) == "" {
		t.Errorf("root = %q, %v", root, err)
	}
}
