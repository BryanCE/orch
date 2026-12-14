// Package commands parses plan sections into task text.
package commands

import (
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

var (
	fencePattern = regexp.MustCompile("^[" + js.SpaceClass + "]*(?:```|~~~)")
	lineBreaks   = regexp.MustCompile(`\r?\n`)
)

// PlanSections returns the task texts a plan file holds, in file order.
func PlanSections(body string) []string {
	preamble := make([]string, 0)
	sections := make([][]string, 0)
	fenced := false
	for _, line := range lineBreaks.Split(body, -1) {
		if fencePattern.MatchString(line) {
			fenced = !fenced
		}
		if !fenced && strings.HasPrefix(line, "## ") {
			sections = append(sections, make([]string, 0))
		}
		if len(sections) == 0 {
			preamble = append(preamble, line)
		} else {
			sections[len(sections)-1] = append(sections[len(sections)-1], line)
		}
	}
	lead := js.Trim(strings.Join(preamble, "\n"))
	out := make([]string, 0, len(sections))
	for _, lines := range sections {
		section := js.Trim(strings.Join(lines, "\n"))
		if lead == "" {
			out = append(out, section)
		} else {
			out = append(out, lead+"\n\n"+section)
		}
	}
	return out
}
