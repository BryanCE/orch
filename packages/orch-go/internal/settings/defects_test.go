package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func defectText(text string) *string { return &text }

func TestSettingsDefectsInNoFileHasNoDefects(t *testing.T) {
	if defects := SettingsDefectsIn(nil); len(defects) != 0 {
		t.Fatalf("defects = %+v", defects)
	}
}

func TestSettingsDefectsInNamesBrokenJSON(t *testing.T) {
	defects := SettingsDefectsIn(defectText("{not json"))
	if len(defects) != 1 {
		t.Fatalf("defects = %+v", defects)
	}
	if defects[0].Path != "" || defects[0].Value != nil || !strings.HasPrefix(defects[0].Problem, "not valid JSON: ") {
		t.Fatalf("defect = %+v", defects[0])
	}
	if empty := SettingsDefectsIn(defectText("")); len(empty) != 1 {
		t.Fatalf("an empty file is not JSON, defects = %+v", empty)
	}
}

func TestSettingsDefectsInAcceptsAnEmptyObject(t *testing.T) {
	if defects := SettingsDefectsIn(defectText(`{"schemaVersion":1,"runtime":"node"}`)); len(defects) != 0 {
		t.Fatalf("defects = %+v", defects)
	}
	if defects := SettingsDefectsIn(defectText("{}")); len(defects) != 2 {
		t.Fatalf("an empty object lacks the two required keys, defects = %+v", defects)
	}
}

func TestSettingsDefectsReadsTheFile(t *testing.T) {
	dir := t.TempDir()
	missing, err := SettingsDefects(filepath.Join(dir, "absent.json"))
	if err != nil || len(missing) != 0 {
		t.Fatalf("a missing file = %+v, %v", missing, err)
	}
	file := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(file, []byte("["), 0o600); err != nil {
		t.Fatal(err)
	}
	defects, err := SettingsDefects(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(defects) != 1 || !strings.HasPrefix(defects[0].Problem, "not valid JSON: ") {
		t.Fatalf("defects = %+v", defects)
	}
}

func TestSettingsDefectsRefusesAFileItCannotRead(t *testing.T) {
	if _, err := SettingsDefects(t.TempDir()); err == nil {
		t.Fatal("a directory read as a settings file")
	}
}

func TestIgnoredSettingsKeysNeedsAReadableFile(t *testing.T) {
	dir := t.TempDir()
	keys, err := IgnoredSettingsKeys(filepath.Join(dir, "absent.json"))
	if err != nil || len(keys) != 0 {
		t.Fatalf("a missing file = %v, %v", keys, err)
	}
	file := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(file, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	keys, err = IgnoredSettingsKeys(file)
	if err != nil || len(keys) != 0 {
		t.Fatalf("a broken file = %v, %v", keys, err)
	}
}
