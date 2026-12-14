package text

import (
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// RenderTable renders headers and rows in fixed-width columns.
func RenderTable(headers []string, rows [][]string, caps []int) string {
	widths := make([]int, len(headers))
	for i, header := range headers {
		width := utf16Length(header)
		for _, row := range rows {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			if length := utf16Length(cell); length > width {
				width = length
			}
		}
		if i < len(caps) && caps[i] < width {
			width = caps[i]
		}
		widths[i] = width
	}
	format := func(cells []string) string {
		formatted := make([]string, len(cells))
		for i, cell := range cells {
			width := 0
			if i < len(widths) {
				width = widths[i]
			}
			cell = Truncate(cell, width)
			formatted[i] = cell + strings.Repeat(" ", max(0, width-utf16Length(cell)))
		}
		return js.TrimEnd(strings.Join(formatted, "  "))
	}
	lines := []string{format(headers)}
	rule := make([]string, len(widths))
	for i, width := range widths {
		rule[i] = strings.Repeat("-", max(0, width))
	}
	lines = append(lines, js.TrimEnd(strings.Join(rule, "  ")))
	for _, row := range rows {
		lines = append(lines, format(row))
	}
	return strings.Join(lines, "\n")
}

func utf16Length(value string) int { return len(utf16.Encode([]rune(value))) }
