package schema

import (
	"slices"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// PathStep is one key or array index in a schema issue's path.
type PathStep interface {
	isPathStep()
}

type PathKey string
type PathIndex int

func (PathKey) isPathStep()   {}
func (PathIndex) isPathStep() {}

// Issue is one problem zod reports, with its keys in zod's order. zod builds each issue as an object
// whose key order depends on which schema or check raised it, and prints the list as JSON, so the
// order is part of the error text. Every issue ends with its path and its message.
type Issue struct {
	// fields are the issue's own keys, in order, before path and message.
	fields []field
	path   []*Value
	text   string
	flow   continuation
}

// continuation is zod's `continue` on an issue. The zero value is an issue that leaves it unset.
type continuation int

const (
	// stops leaves `continue` unset: the issue stops the checks that follow it.
	stops continuation = iota
	// proceeds is `continue: true`: the issue does not stop the checks that follow it.
	proceeds
	// halts is `continue: false`: the issue stops even the checks that run after a failure.
	halts
)

// fieldContent is one of the value shapes an issue carries.
type fieldContent interface {
	isFieldContent()
}

type valueContent struct{ value *Value }
type issuesContent struct{ value []Issue }
type nestedIssuesContent struct{ value [][]Issue }

func (valueContent) isFieldContent()        {}
func (issuesContent) isFieldContent()       {}
func (nestedIssuesContent) isFieldContent() {}

// field is one key of an issue and its closed value shape.
type field struct {
	key   string
	value fieldContent
}

// Code is the issue's zod code, such as "invalid_type" or "too_small".
func (i Issue) Code() string {
	for _, f := range i.fields {
		if f.key == "code" {
			switch value := f.value.(type) {
			case valueContent:
				return value.value.Str
			case issuesContent:
				return ""
			case nestedIssuesContent:
				return ""
			}
		}
	}
	return ""
}

// Path is where the issue is, from the root: each element is an object key or an array index.
func (i Issue) Path() []PathStep {
	path := make([]PathStep, len(i.path))
	for index, part := range i.path {
		if part.Kind == Number {
			path[index] = PathIndex(part.Num)
		} else {
			path[index] = PathKey(part.Str)
		}
	}
	return path
}

// Message is the issue's English message, as zod words it.
func (i Issue) Message() string { return i.text }

func text(value string) *Value    { return &Value{Kind: String, Str: value} }
func number(value float64) *Value { return &Value{Kind: Number, Num: value} }
func boolean(value bool) *Value   { return &Value{Kind: Bool, Bool: value} }

// issue builds an issue from key and value pairs, in zod's order for that issue.
func valueField(key string, value *Value) field {
	return field{key: key, value: valueContent{value: value}}
}

func issuesField(key string, value []Issue) field {
	return field{key: key, value: issuesContent{value: value}}
}

func nestedIssuesField(key string, value [][]Issue) field {
	return field{key: key, value: nestedIssuesContent{value: value}}
}

func issue(message string, fields ...field) Issue {
	return Issue{text: message, path: []*Value{}, fields: fields, flow: stops}
}

// under puts every issue under one more path element, as zod's prefixIssues does.
func under(part *Value, issues []Issue) []Issue {
	for index := range issues {
		issues[index].path = append([]*Value{part}, issues[index].path...)
	}
	return issues
}

// aborted is zod's util.aborted: whether any issue stops the checks that follow.
func aborted(issues []Issue) bool {
	return slices.ContainsFunc(issues, func(each Issue) bool { return each.flow != proceeds })
}

// halted is zod's util.explicitlyAborted: whether any issue carries `continue: false`.
func halted(issues []Issue) bool {
	return slices.ContainsFunc(issues, func(each Issue) bool { return each.flow == halts })
}

// issuesMessage is the text of zod's error.message for these issues: the list as JSON, indented by
// two spaces, exactly as JSON.stringify(issues, null, 2) prints it.
func issuesMessage(issues []Issue) string {
	var out strings.Builder
	writeIssues(&out, issues, 0)
	return out.String()
}

// issueIndent is the indent zod prints its issues with: JSON.stringify(issues, null, 2).
const issueIndent = "  "

func indent(out *strings.Builder, depth int) {
	out.WriteByte('\n')
	out.WriteString(strings.Repeat(issueIndent, depth))
}

func writeList[T any](out *strings.Builder, items []T, depth int, write func(out *strings.Builder, item T, depth int)) {
	if len(items) == 0 {
		out.WriteString("[]")
		return
	}
	out.WriteByte('[')
	for index, item := range items {
		if index > 0 {
			out.WriteByte(',')
		}
		indent(out, depth+1)
		write(out, item, depth+1)
	}
	indent(out, depth)
	out.WriteByte(']')
}

func writeIssues(out *strings.Builder, issues []Issue, depth int) {
	writeList(out, issues, depth, writeIssue)
}

func writeIssue(out *strings.Builder, each Issue, depth int) {
	out.WriteByte('{')
	for _, f := range each.fields {
		indent(out, depth+1)
		out.WriteString(js.Quote(f.key))
		out.WriteString(": ")
		switch value := f.value.(type) {
		case valueContent:
			writeValue(out, value.value, issueIndent, depth+1)
		case issuesContent:
			writeIssues(out, value.value, depth+1)
		case nestedIssuesContent:
			writeList(out, value.value, depth+1, writeIssues)
		}
		out.WriteByte(',')
	}
	indent(out, depth+1)
	out.WriteString(`"path": `)
	writeValue(out, &Value{Kind: Array, Items: each.path}, issueIndent, depth+1)
	out.WriteByte(',')
	indent(out, depth+1)
	out.WriteString(`"message": `)
	out.WriteString(js.Quote(each.text))
	indent(out, depth)
	out.WriteByte('}')
}

// Error is a value that failed its schema. Its text is zod's error.message for the same value.
type Error struct {
	Issues []Issue
}

// Error is the issues as zod prints them.
func (e *Error) Error() string { return issuesMessage(e.Issues) }

// Pretty is the issues as zod's prettifyError prints them: each message on a line of its own, with
// the place it is at beneath it, shallowest place first.
func Pretty(issues []Issue) string {
	sorted := make([]Issue, len(issues))
	copy(sorted, issues)
	sort.SliceStable(sorted, func(i, j int) bool { return len(sorted[i].path) < len(sorted[j].path) })
	var lines []string
	for _, each := range sorted {
		lines = append(lines, "\u2716 "+each.text)
		if len(each.path) > 0 {
			lines = append(lines, "  \u2192 at "+dotPath(each.path))
		}
	}
	return strings.Join(lines, "\n")
}

// dotPath is a path as zod's toDotPath writes it: `a.b[0]["odd key"]`.
func dotPath(path []*Value) string {
	var out strings.Builder
	for _, part := range path {
		switch {
		case part.Kind == Number:
			out.WriteString("[" + js.Number(part.Num) + "]")
		case !plainName(part.Str):
			out.WriteString("[" + js.Quote(part.Str) + "]")
		default:
			if out.Len() > 0 {
				out.WriteByte('.')
			}
			out.WriteString(part.Str)
		}
	}
	return out.String()
}

// plainName reports whether a key is only letters, digits, underscores and dollar signs.
func plainName(key string) bool {
	for _, char := range key {
		if !(char == '_' || char == '$' || (char >= '0' && char <= '9') || (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')) {
			return false
		}
	}
	return true
}
