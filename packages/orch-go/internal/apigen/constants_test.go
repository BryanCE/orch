package apigen

import (
	"strings"
	"testing"
)

const sessionEnvDocument = `{
  "x-orch-constants": {"orchHome": {"env": "ORCH_DIR"}},
  "x-orch-settings-defaults": {"fleet": {"max_depth": 1}},
  "x-orch-session-env": [
    { "harness": "pi", "marker": "PI_CODING_AGENT", "sessionId": "PI_SESSION_ID", "sessionPid": "" },
    { "harness": "claude", "marker": "CLAUDECODE", "sessionId": "CLAUDE_CODE_SESSION_ID", "sessionPid": "CLAUDE_PID" }
  ]
}`

const piLine = `{Harness: "pi", Marker: "PI_CODING_AGENT", SessionID: "PI_SESSION_ID", SessionPID: ""},`
const claudeLine = `{Harness: "claude", Marker: "CLAUDECODE", SessionID: "CLAUDE_CODE_SESSION_ID", SessionPID: "CLAUDE_PID"},`

func TestConstantsSourceWritesSessionEnvs(t *testing.T) {
	source, err := constantsSource([]byte(sessionEnvDocument))
	if err != nil {
		t.Fatalf("constantsSource: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		`OrchHomeEnv = "ORCH_DIR"`,
		"type SessionEnv struct {",
		piLine,
		claudeLine,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("source lacks %q:\n%s", want, text)
		}
	}
	if strings.Index(text, piLine) > strings.Index(text, claudeLine) {
		t.Errorf("the pi entry must come before the claude entry:\n%s", text)
	}
}

func TestConstantsSourceWithoutSessionEnvsWritesEmptySlice(t *testing.T) {
	document := `{
  "x-orch-constants": {"orchHome": {"env": "ORCH_DIR"}},
  "x-orch-settings-defaults": {"fleet": {"max_depth": 1}}
}`
	source, err := constantsSource([]byte(document))
	if err != nil {
		t.Fatalf("constantsSource: %v", err)
	}
	if text := string(source); !strings.Contains(text, "var SessionEnvs = []SessionEnv{}") {
		t.Errorf("source lacks an empty SessionEnvs:\n%s", text)
	}
}
