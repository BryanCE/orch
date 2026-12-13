package schema

import (
	"sort"
	"strings"
)

// Issue is one problem zod reports, with its keys in zod's order. zod builds each issue as an object
// whose key order depends on which schema or check raised it, and prints the list as JSON, so the
// order is part of the error text. Every issue ends with its path and its message.
type Issue struct {
	// fields are the issue's own keys, in order, before path and message.
	fields []field
	path   []*Value
	text   string
	// proceed is zod's `continue: true`: the issue does not stop the checks that follow it.
	proceed bool
	// halt is zod's `continue: false`: the issue stops even the checks that run after a failure.
	halt bool
}

// field is one key of an issue. Its value is a *Value, a []Issue, or a [][]Issue.
type field struct {
	key   string
	value any
}

// Code is the issue's zod code, such as "invalid_type" or "too_small".
func (i Issue) Code() string {
	for _, f := range i.fields {
		if f.key == "code" {
			if value, ok := f.value.(*Value); ok {
				return value.Str
			}
		}
	}
	return ""
}

// Path is where the issue is, from the root: each element is an object key or an array index.
func (i Issue) Path() []any {
	path := make([]any, len(i.path))
	for index, part := range i.path {
		if part.Kind == Number {
			path[index] = int(part.Num)
		} else {
			path[index] = part.Str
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
func issue(message string, pairs ...any) Issue {
	built := Issue{text: message, path: []*Value{}}
	for index := 0; index+1 < len(pairs); index += 2 {
		key, _ := pairs[index].(string)
		built.fields = append(built.fields, field{key: key, value: pairs[index+1]})
	}
	return built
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
	for _, each := range issues {
		if !each.proceed {
			return true
		}
	}
	return false
}

// halted is zod's util.explicitlyAborted: whether any issue carries `continue: false`.
func halted(issues []Issue) bool {
	for _, each := range issues {
		if each.halt {
			return true
		}
	}
	return false
}

// Message is the text of zod's error.message for these issues: the list as JSON, indented by two
// spaces, exactly as JSON.stringify(issues, null, 2) prints it.
func Message(issues []Issue) string {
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

func writeIssues(out *strings.Builder, issues []Issue, depth int) {
	if len(issues) == 0 {
		out.WriteString("[]")
		return
	}
	out.WriteByte('[')
	for index, each := range issues {
		if index > 0 {
			out.WriteByte(',')
		}
		indent(out, depth+1)
		writeIssue(out, each, depth+1)
	}
	indent(out, depth)
	out.WriteByte(']')
}

func writeIssue(out *strings.Builder, each Issue, depth int) {
	out.WriteByte('{')
	for _, f := range each.fields {
		indent(out, depth+1)
		out.WriteString(javascriptString(f.key))
		out.WriteString(": ")
		switch value := f.value.(type) {
		case *Value:
			writeValue(out, value, issueIndent, depth+1)
		case []Issue:
			writeIssues(out, value, depth+1)
		case [][]Issue:
			if len(value) == 0 {
				out.WriteString("[]")
				break
			}
			out.WriteByte('[')
			for index, group := range value {
				if index > 0 {
					out.WriteByte(',')
				}
				indent(out, depth+2)
				writeIssues(out, group, depth+2)
			}
			indent(out, depth+1)
			out.WriteByte(']')
		}
		out.WriteByte(',')
	}
	indent(out, depth+1)
	out.WriteString(`"path": `)
	writeValue(out, &Value{Kind: Array, Items: each.path}, issueIndent, depth+1)
	out.WriteByte(',')
	indent(out, depth+1)
	out.WriteString(`"message": `)
	out.WriteString(javascriptString(each.text))
	indent(out, depth)
	out.WriteByte('}')
}

// Error is a value that failed its schema. Its text is zod's error.message for the same value.
type Error struct {
	Issues []Issue
}

// Error is the issues as zod prints them.
func (e *Error) Error() string { return Message(e.Issues) }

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
			out.WriteString("[" + javascriptNumber(part.Num) + "]")
		case !plainName(part.Str):
			out.WriteString("[" + javascriptString(part.Str) + "]")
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
