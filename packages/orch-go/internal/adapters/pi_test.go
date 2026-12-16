package adapters_test

import (
	"bytes"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPiParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/adapters/pi.ts") {
		switch recorded.Fn {
		case "toolPolicyArgv":
			parity.Same(t, recorded, adapters.XtoolPolicyArgv(parity.Arg[string](t, recorded, 0), parity.Arg[*types.WorkerPolicy](t, recorded, 1), parity.Arg[orchd.Optional[string]](t, recorded, 2)))
		case "parsePiModelsOutput":
			parity.Same(t, recorded, adapters.XparsePiModelsOutput(parity.Arg[string](t, recorded, 0)))
		case "settingsDefaultModel":
			parity.Same(t, recorded, settingsDefaultModelInDir(t, parity.Arg[*string](t, recorded, 0)))
		case "bridgeModelArgv":
			parity.Same(t, recorded, adapters.XbridgeModelArgv(parity.Arg[types.SpawnOpts](t, recorded, 0)))
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}

// settingsDefaultModelInDir writes content, when present, as the settings.json of a fresh agent folder and reads its default model.
func settingsDefaultModelInDir(t *testing.T, content *string) orchd.Optional[string] {
	t.Helper()
	dir := t.TempDir()
	if content != nil {
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(*content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	return adapters.XsettingsDefaultModel(dir)
}

func TestPiArgvBuilders(t *testing.T) {
	adapter := adapters.NewPiAdapter(t.TempDir(), nil)
	if got := mustArgv(t)(adapter.InteractiveArgv(types.SpawnOpts{})); !reflect.DeepEqual(got, []string{"pi"}) {
		t.Fatalf("interactive argv = %q", got)
	}
	if got := mustArgv(t)(adapter.Argv(types.SpawnOpts{}, "abc")); !reflect.DeepEqual(got, []string{"pi", "--session", "abc"}) {
		t.Fatalf("resume argv = %q", got)
	}
	worker := types.SpawnOpts{
		Model:   orchd.Some("m"),
		Workers: &types.WorkerPolicy{InheritMcp: true, InheritSkills: true, BuiltinTools: true, AllowTools: []string{"read"}},
	}
	if got := mustArgv(t)(adapter.RestrictedInteractiveArgv(worker)); !reflect.DeepEqual(got, []string{"pi", "--tools", "read", "--model", "m"}) {
		t.Fatalf("restricted argv = %q", got)
	}
	if got := mustArgv(t)(adapter.RestrictedHeadlessCmd("go", worker)); got[len(got)-1] != "go" {
		t.Fatalf("headless argv does not end with the prompt: %q", got)
	}
}

func TestPiDeclaredAdapter(t *testing.T) {
	declared := adapters.NewPiAdapter(t.TempDir(), nil).Declared()
	if declared.Id != orchd.Pi || !declared.CommandGate || declared.Resume == nil || declared.WorkerLaunch == nil {
		t.Fatalf("declared adapter lost a role: %+v", declared)
	}
	if !declared.SessionEnvMarker.Set || declared.SessionEnvMarker.Value != "PI_CODING_AGENT" {
		t.Fatalf("session marker = %v", declared.SessionEnvMarker)
	}
	if got := declared.Thinking.LaunchArgs(types.ThinkingLevelLow); !reflect.DeepEqual(got, []string{"--thinking", "low"}) {
		t.Fatalf("thinking argv = %q", got)
	}
}

func TestPiWriteTrustEntry(t *testing.T) {
	trustFile := filepath.Join(t.TempDir(), "agent", "trust.json")
	cwd := t.TempDir()
	resolved, err := filepath.Abs(cwd)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapters.XwriteTrustEntry(trustFile, cwd); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(trustFile)
	if err != nil {
		t.Fatal(err)
	}
	var trusted map[string]bool
	if err := json.Unmarshal(first, &trusted); err != nil || !trusted[resolved] {
		t.Fatalf("trust file = %s, err %v", first, err)
	}
	if err := adapters.XwriteTrustEntry(trustFile, cwd); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(trustFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("a trusted workspace rewrote the file: %s", second)
	}
}

func TestPiExtensionLinkLifecycle(t *testing.T) {
	root := t.TempDir()
	bundle := filepath.Join(root, "dist", "extensions", "pi-bridge.js")
	writeTestFile(t, bundle, "bundle v1")
	previousName, previousVersion := buildstamp.PackageName, buildstamp.PackageVersion
	t.Cleanup(func() { buildstamp.PackageName, buildstamp.PackageVersion = previousName, previousVersion })
	buildstamp.PackageName, buildstamp.PackageVersion = "@bryance/orch", "0.0.0"
	extensionDir := filepath.Join(t.TempDir(), "extensions")
	destination := filepath.Join(extensionDir, "pi-bridge.js")

	wantLink(t, "missing link", diagnoseTestLink(t, root, extensionDir), types.CheckStatusFail)

	mustInstallLink(t, root, extensionDir, &types.ShimInstallOpts{Copy: orchd.Some(true)})
	if info, err := os.Lstat(destination); err != nil || info.Mode()&fs.ModeSymlink != 0 {
		t.Fatalf("copy mode left a symlink or no file: %v", err)
	}
	wantLink(t, "fresh copy", diagnoseTestLink(t, root, extensionDir), types.CheckStatusOk)

	writeTestFile(t, bundle, "bundle v2")
	stale := diagnoseTestLink(t, root, extensionDir)
	wantLink(t, "stale copy", stale, types.CheckStatusFail)
	if err := stale.Apply(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(destination); string(data) != "bundle v2" {
		t.Fatalf("redeploy left %q", data)
	}

	mustInstallLink(t, root, extensionDir, nil)
	if target, err := os.Readlink(destination); err == nil {
		if target != bundle {
			t.Fatalf("symlink target = %q, want %q", target, bundle)
		}
	} else if data, readErr := os.ReadFile(destination); readErr != nil || string(data) != "bundle v2" {
		t.Fatalf("extension is neither linked nor copied: read %q, err %v", data, readErr)
	}
	wantLink(t, "fresh symlink", diagnoseTestLink(t, root, extensionDir), types.CheckStatusOk)

	if err := os.Remove(bundle); err != nil {
		t.Fatal(err)
	}
	wantLink(t, "missing bundle", diagnoseTestLink(t, root, extensionDir), types.CheckStatusWarn)
	err := adapters.XinstallExtensionLink(root, "pi", extensionDir, adapters.XpiExtension, nil)
	if err == nil || !bytes.Contains([]byte(err.Error()), []byte("shipped extension bundle is missing from the install")) {
		t.Fatalf("install without a bundle: %v", err)
	}
}

// mustInstallLink installs the pi extension link and fails the test when it cannot.
func mustInstallLink(t *testing.T, root, extensionDir string, opts *types.ShimInstallOpts) {
	t.Helper()
	if err := adapters.XinstallExtensionLink(root, "pi", extensionDir, adapters.XpiExtension, opts); err != nil {
		t.Fatal(err)
	}
}

// wantLink checks a link diagnosis has the status, and that a failing one offers a fix.
func wantLink(t *testing.T, what string, got types.CheckResult, status types.CheckStatus) {
	t.Helper()
	if got.Status != status || (status == types.CheckStatusFail && got.Fix == nil) {
		t.Fatalf("%s = %+v", what, got)
	}
}

func diagnoseTestLink(t *testing.T, root, extensionDir string) types.CheckResult {
	t.Helper()
	result, err := adapters.XdiagnoseExtensionLink(root, "pi", extensionDir, adapters.XpiExtension)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o666); err != nil {
		t.Fatal(err)
	}
}

func TestPiToolCallArgumentsKeepTheirOrder(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "session.jsonl")
	writeTestFile(t, sessionFile, `{"type":"message","message":{"role":"assistant","content":[{"type":"toolCall","name":"edit","arguments":{"zeta":"z","alpha":"a"}}]}}`+"\n")
	path := sessionFile
	view := adapters.NewPiAdapter(t.TempDir(), nil).ReadSessionView(types.SessionViewInput{SessionPath: orchd.Some(path)})
	if view == nil || len(view.Entries) == 0 || len(view.Entries) != 1 || len(view.Entries[0].ToolCalls) == 0 {
		t.Fatalf("view = %+v", view)
	}
	calls := view.Entries[0].ToolCalls
	if len(calls) != 1 || calls[0].Arg != "zeta=z" {
		t.Fatalf("tool call argument = %+v, want the first key the call gives", calls)
	}
}

func TestPiTrustFileKeepsKeyOrder(t *testing.T) {
	trustFile := filepath.Join(t.TempDir(), "trust.json")
	writeTestFile(t, trustFile, "{\n  \"/b\": true,\n  \"/a\": true\n}\n")
	cwd := t.TempDir()
	resolved, err := filepath.Abs(cwd)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapters.XwriteTrustEntry(trustFile, cwd); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(trustFile)
	if err != nil {
		t.Fatal(err)
	}
	encodedPath, _ := json.Marshal(resolved)
	want := "{\n  \"/b\": true,\n  \"/a\": true,\n  " + string(encodedPath) + ": true\n}\n"
	if string(data) != want {
		t.Fatalf("trust file = %q, want %q", data, want)
	}
}
