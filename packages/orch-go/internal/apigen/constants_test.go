package apigen_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/apigen"
)

const sessionEnvDocument = `{
  "x-orch-constants": {"orchHome": {"env": "ORCH_DIR"}},
  "x-orch-errors": {"statusByCode": {}, "methodsByCode": {}},
  "x-orch-settings-defaults": {"fleet": {"max_depth": 1}},
  "x-orch-cli": {"exitCodes": [{"name":"success","code":0,"meaning":"The command completed successfully."},{"name":"failure","code":1,"meaning":"The command could not complete successfully."}]},
  "x-orch-session-env": [
    { "harness": "pi", "marker": "PI_CODING_AGENT", "sessionId": "PI_SESSION_ID", "sessionPid": "" },
    { "harness": "claude", "marker": "CLAUDECODE", "sessionId": "CLAUDE_CODE_SESSION_ID", "sessionPid": "CLAUDE_PID" }
  ]
}`

const piLine = `{Harness: "pi", Marker: "PI_CODING_AGENT", SessionID: "PI_SESSION_ID", SessionPID: ""},`
const claudeLine = `{Harness: "claude", Marker: "CLAUDECODE", SessionID: "CLAUDE_CODE_SESSION_ID", SessionPID: "CLAUDE_PID"},`

func TestConstantsSourceWritesSessionEnvs(t *testing.T) {
	source, err := apigen.ConstantsSource([]byte(sessionEnvDocument))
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
  "x-orch-errors": {"statusByCode": {}, "methodsByCode": {}},
  "x-orch-settings-defaults": {"fleet": {"max_depth": 1}},
  "x-orch-cli": {"exitCodes": [{"name":"success","code":0,"meaning":"ok"}]}
}`
	source, err := apigen.ConstantsSource([]byte(document))
	if err != nil {
		t.Fatalf("constantsSource: %v", err)
	}
	if text := string(source); !strings.Contains(text, "var SessionEnvs = []SessionEnv{}") {
		t.Errorf("source lacks an empty SessionEnvs:\n%s", text)
	}
}

const errorTablesDocument = `{
  "x-orch-constants": {"orchHome": {"env": "ORCH_DIR"}},
  "x-orch-cli": {"exitCodes": [{"name":"success","code":0,"meaning":"ok"}]},
  "x-orch-errors": {
    "statusByCode": {"MONITOR_ARMED": 409, "INVALID_REQUEST": 400, "HANDLER_ERROR": 500},
    "methodsByCode": {"MONITOR_ARMED": ["subscribe-events", "agent-status"]}
  },
  "x-orch-settings-defaults": {"fleet": {"max_depth": 1}}
}`

// flatSource collapses every run of whitespace, so gofmt's alignment of map values does not matter.
func flatSource(t *testing.T, document string) string {
	t.Helper()
	source, err := apigen.ConstantsSource([]byte(document))
	if err != nil {
		t.Fatalf("constantsSource: %v", err)
	}
	return strings.Join(strings.Fields(string(source)), " ")
}

func TestConstantsSourceWritesTheErrorTables(t *testing.T) {
	text := flatSource(t, errorTablesDocument)
	for _, want := range []string{
		"// StatusByCode is the HTTP status a REST call answers each error code with.",
		"var StatusByCode = map[string]int{",
		`"HANDLER_ERROR": 500,`,
		`"INVALID_REQUEST": 400,`,
		`"MONITOR_ARMED": 409,`,
		"// MethodsByCode is the methods that answer an error code only some methods answer. Any method may answer a code with no entry.",
		"var MethodsByCode = map[string][]string{",
		`"MONITOR_ARMED": {"subscribe-events", "agent-status"},`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("source lacks %q:\n%s", want, text)
		}
	}
}

func TestConstantsSourceSortsTheErrorTablesByCode(t *testing.T) {
	text := flatSource(t, errorTablesDocument)
	handler := strings.Index(text, `"HANDLER_ERROR": 500,`)
	invalid := strings.Index(text, `"INVALID_REQUEST": 400,`)
	monitor := strings.Index(text, `"MONITOR_ARMED": 409,`)
	if handler < 0 || invalid < 0 || monitor < 0 || !(handler < invalid && invalid < monitor) {
		t.Errorf("StatusByCode is not in sorted key order:\n%s", text)
	}
}

func TestConstantsSourceWritesExitCodesInDocumentOrder(t *testing.T) {
	document := `{"x-orch-errors":{"statusByCode":{},"methodsByCode":{}},"x-orch-settings-defaults":{},"x-orch-cli":{"exitCodes":[{"name":"success","code":0,"meaning":"The command completed successfully."},{"name":"failure","code":1,"meaning":"The command could not complete successfully."}]}}`
	text := flatSource(t, document)
	success := strings.Index(text, "// ExitCodeSuccess The command completed successfully. ExitCodeSuccess = 0")
	failure := strings.Index(text, "// ExitCodeFailure The command could not complete successfully. ExitCodeFailure = 1")
	if success < 0 || failure < 0 || success >= failure {
		t.Errorf("exit codes are missing or out of document order:\\n%s", text)
	}
}

func TestConstantsSourceRefusesADocumentWithoutExitCodes(t *testing.T) {
	document := `{"x-orch-errors":{"statusByCode":{},"methodsByCode":{}},"x-orch-settings-defaults":{},"x-orch-cli":{"commands":[]}}`
	_, err := apigen.ConstantsSource([]byte(document))
	if err == nil || !strings.Contains(err.Error(), "exitCodes") {
		t.Errorf("want an error naming exitCodes, got %v", err)
	}
}

func TestConstantsSourceRefusesADocumentWithoutErrors(t *testing.T) {
	document := `{
  "x-orch-constants": {"orchHome": {"env": "ORCH_DIR"}},
  "x-orch-settings-defaults": {"fleet": {"max_depth": 1}}
}`
	_, err := apigen.ConstantsSource([]byte(document))
	if err == nil || !strings.Contains(err.Error(), "the document has no x-orch-errors") {
		t.Errorf("want an error naming x-orch-errors, got %v", err)
	}
}
