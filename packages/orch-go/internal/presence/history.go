package presence

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var historyMu sync.Mutex
var pending = map[string][]string{}
var historyFailureReporter = func(error) {}

// PresenceRoot returns the root holding every agent's presence directory.
func PresenceRoot(root types.OrchDir) string { return filepath.Join(string(root), "agents") }

// PresenceAgentDir returns the presence directory for one agent. The presence key IS the directory name.
func PresenceAgentDir(key string, root types.OrchDir) string {
	return filepath.Join(PresenceRoot(root), key)
}

// EnsurePresenceAgentDir creates (recursively) and returns an agent's presence directory.
func EnsurePresenceAgentDir(key string, root types.OrchDir) *string {
	directory := PresenceAgentDir(key, root)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil
	}
	return &directory
}

// ReportHistoryFailures reports errors while flushing history lines.
func ReportHistoryFailures(report func(error)) {
	historyMu.Lock()
	defer historyMu.Unlock()
	historyFailureReporter = report
}

func queuePresenceLine(key string, root types.OrchDir, name string, record types.PresenceRecord) {
	data, err := json.Marshal(record)
	if err != nil {
		historyFailureReporter(err)
		return
	}
	file := filepath.Join(PresenceAgentDir(key, root), name)
	historyMu.Lock()
	pending[file] = append(pending[file], string(data)+"\n")
	historyMu.Unlock()
}

// FlushPresenceHistory lands every queued history line: one mkdir per agent dir, one append per file.
func FlushPresenceHistory() {
	historyMu.Lock()
	files := pending
	pending = map[string][]string{}
	reporter := historyFailureReporter
	historyMu.Unlock()
	for file, lines := range files {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			reporter(err)
			continue
		}
		f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			_, err = f.WriteString(joinLines(lines))
			closeErr := f.Close()
			if err == nil {
				err = closeErr
			}
		}
		if err != nil {
			reporter(err)
		}
	}
}

func joinLines(lines []string) string {
	result := ""
	for _, line := range lines {
		result += line
	}
	return result
}

// WriteResult appends the agent's settled-turn result.
func WriteResult(key string, root types.OrchDir, result types.PresenceRecord) {
	queuePresenceLine(key, root, RESULTS_FILE, result)
}

// AppendOutcome appends what the agent did with one control command.
func AppendOutcome(key string, root types.OrchDir, outcome types.PresenceRecord) {
	queuePresenceLine(key, root, OUTCOMES_FILE, outcome)
}

// AppendStatusHistory appends one accepted status report to the daemon's history.
func AppendStatusHistory(key string, root types.OrchDir, record types.PresenceRecord) {
	queuePresenceLine(key, root, STATUS_LOG_FILE, record)
}

// AppendScore appends one council review orchd scored for the agent.
func AppendScore(key string, root types.OrchDir, score types.PresenceRecord) {
	queuePresenceLine(key, root, SCORES_FILE, score)
}
