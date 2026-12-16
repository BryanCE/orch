package presence

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PresenceRoot returns the root holding every agent's presence directory.
func PresenceRoot(root types.OrchDir) string { return filepath.Join(string(root), "agents") }

// presenceAgentDir returns the presence directory for one agent. The presence key IS the directory name.
func presenceAgentDir(key string, root types.OrchDir) string {
	return filepath.Join(PresenceRoot(root), key)
}

func (book *Book) queuePresenceLine(key string, name string, record types.PresenceRecord) {
	data, err := json.Marshal(record)
	if err != nil {
		book.reportFailure(err)
		return
	}
	file := filepath.Join(presenceAgentDir(key, book.orchDir), name)
	book.historyMu.Lock()
	book.pending[file] = append(book.pending[file], string(data)+"\n")
	book.historyMu.Unlock()
}

// FlushPresenceHistory lands every queued history line: one mkdir per agent dir, one append per file.
func (book *Book) FlushPresenceHistory() {
	book.historyMu.Lock()
	files := book.pending
	book.pending = map[string][]string{}
	book.historyMu.Unlock()
	reporter := book.reportFailure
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
func (book *Book) WriteResult(key string, result types.PresenceRecord) {
	book.queuePresenceLine(key, results_file, result)
}

// AppendOutcome appends what the agent did with one control command.
func (book *Book) AppendOutcome(key string, outcome types.PresenceRecord) {
	book.queuePresenceLine(key, outcomes_file, outcome)
}

// AppendStatusHistory appends one accepted status report to the daemon's history.
func (book *Book) AppendStatusHistory(key string, record types.PresenceRecord) {
	book.queuePresenceLine(key, status_log_file, record)
}

// AppendScore appends one council review orchd scored for the agent.
func (book *Book) AppendScore(key string, score types.PresenceRecord) {
	book.queuePresenceLine(key, scores_file, score)
}
