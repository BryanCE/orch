package council

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// roundReview is what a member's round file says.
type roundReview struct {
	Score        int      `json:"score"`
	Improvements []string `json:"improvements"`
}

// roundFileParse is a round file read back: the review, or what is wrong with the file.
type roundFileParse struct {
	OK      bool         `json:"ok"`
	Review  *roundReview `json:"review,omitempty"`
	Problem string       `json:"problem,omitempty"`
}

var scoreLine = regexp.MustCompile(`^Score:[` + js.SpaceClass + `]*(\d+)[` + js.SpaceClass + `]*/[` + js.SpaceClass + `]*(\d+)$`)
var improvementLine = regexp.MustCompile(`^\d+\.[` + js.SpaceClass + `]+(.*)$`)
var headingLine = regexp.MustCompile(`^#{1,6}[` + js.SpaceClass + `]`)

// RoundFileName is the name of a member's file for one round, inside the member's directory.
func RoundFileName(round int) string { return fmt.Sprintf("round-%d.md", round) }

// RoundFileLayout is the layout a member is told to write, for a council that scores out of scale.
func RoundFileLayout(scale int) string {
	return fmt.Sprintf("Score: <a whole number from 0 to %d>/%d\n\n## Checks\n\n- <check id> <PASS, FAIL or N/A> <file:line> <what it shows>\n\n## Improvements\n\n1. <the FAIL it clears, and the change that clears it>\n2. <the next one>\n\n## Notes\n\n- <a nit, or a question for the convener; it leaves the score as it is>", scale, scale)
}

// ParseRoundFile reads a round file's text back, for a council that scores out of scale.
func ParseRoundFile(text string, scale int) roundFileParse {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = js.TrimEnd(line)
	}
	match := findScoreMatch(lines)
	if match == nil {
		return roundFileParse{Problem: fmt.Sprintf("the file has no `Score: <n>/%d` line", scale)}
	}
	score, _ := strconv.Atoi(match[1])
	denominator, _ := strconv.Atoi(match[2])
	if denominator != scale {
		return roundFileParse{Problem: fmt.Sprintf("the score is out of %d, and this council scores out of %d", denominator, scale)}
	}
	if score > scale {
		return roundFileParse{Problem: fmt.Sprintf("the score %d is above %d", score, scale)}
	}
	heading := findImprovementsHeading(lines)
	if heading == -1 {
		return roundFileParse{Problem: "the file has no `## Improvements` heading"}
	}
	improvements := readImprovements(lines[heading+1:])
	return roundFileParse{OK: true, Review: &roundReview{Score: score, Improvements: improvements}}
}

// findScoreMatch returns the submatches of the first Score line, or nil when there is none.
func findScoreMatch(lines []string) []string {
	for _, line := range lines {
		if found := scoreLine.FindStringSubmatch(line); found != nil {
			return found
		}
	}
	return nil
}

// findImprovementsHeading returns the index of the Improvements heading, or -1 when there is none.
func findImprovementsHeading(lines []string) int {
	for i, line := range lines {
		if line == "## Improvements" {
			return i
		}
	}
	return -1
}

// readImprovements collects the numbered items up to the next heading, folding each wrapped line into the
// item before it.
func readImprovements(lines []string) []string {
	improvements := []string{}
	for _, line := range lines {
		if headingLine.MatchString(line) {
			break
		}
		if item := improvementLine.FindStringSubmatch(line); item != nil {
			improvements = append(improvements, item[1])
		} else if len(improvements) > 0 && js.Trim(line) != "" {
			improvements[len(improvements)-1] += " " + js.Trim(line)
		}
	}
	return improvements
}
