// Package shared contains helpers shared by the CLI and orchd.
package shared

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// The line the script prints once orch's key is in place.
const AuthorizedReport = "orch's key is authorized here."

// The line the script ends with: the orch the authorized line starts, or nothing found.
const OrchReport = "orch="

func reportLines(output string) []string {
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		lines[i] = js.Trim(strings.TrimSuffix(line, "\r"))
	}
	return lines
}

// AuthorizedIn says whether the script got as far as putting orch's key in place.
func AuthorizedIn(output string) bool {
	for _, line := range reportLines(output) {
		if line == AuthorizedReport {
			return true
		}
	}
	return false
}

// ReportedOrch returns the orch a host reported, or nil when it found none.
func ReportedOrch(output string) *string {
	lines := reportLines(output)
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(lines[i], OrchReport) {
			path := strings.TrimPrefix(lines[i], OrchReport)
			if path != "" {
				return &path
			}
			return nil
		}
	}
	return nil
}
