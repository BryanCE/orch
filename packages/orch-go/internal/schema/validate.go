// Package schema rejects what the TypeScript side's zod schemas reject, with the same error text.
//
// The TypeScript orchd checks every request's params and every reply's result with zod. Those
// schemas are exported as JSON Schema in the protocol document. This package reads a schema node
// from that document, works out which zod schema it stands for, and runs that schema's checks in
// zod's order, so the issues, their key order and their English messages are the ones zod gives and
// Message prints the text of zod's error.message byte for byte.
//
// How a node maps back to its zod schema:
//
//   - `$ref` is the named schema it points at.
//   - `x-orch-check` names a check JSON Schema cannot state: "host-id" is a z.custom, "non-blank" a
//     refinement on a string, "empty-is-absent" a string that parses to absent when it is empty.
//   - `const` is z.literal, `enum` is z.enum.
//   - `anyOf` of one schema and `{"type":"null"}` is .nullable(); any other `anyOf` is z.union.
//   - `oneOf` is z.discriminatedUnion: the discriminator is the first property that is a `const` or
//     an `enum` in every option.
//   - A `type` list of one type and "null" is .nullable(); a longer list is a z.union of bare types.
//   - `type: "integer"` is z.number().int(): its safe-integer `minimum` and `maximum` are the int
//     format's own bounds, not checks of their own.
//   - An object with `propertyNames` is z.record. `additionalProperties: false` is a strict object,
//     a schema there is a catchall, and neither means unknown keys are dropped.
//   - An array with `prefixItems` is z.tuple, with `items` as its rest element.
//   - A property missing from `required` is .optional(). `readOnly` and `description` say nothing.
//   - `x-orch-nonoptional` on a property is .required() over an optional schema: the key left out
//     is reported as "nonoptional", not as the type the schema states.
//   - `x-orch-pattern-message` is the message a string's `pattern` was given in place of zod's own.
//   - `paramsOptional` beside a method's params is .optional() on them: a request may leave them out.
package schema

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// Document is the schemas of one protocol document.
type Document struct {
	schemas map[string]*Value
	methods map[string]methodSchemas
	checks  map[string]string
	custom  map[string][]Check
	// patterns is each `pattern` of the document compiled once, by its source.
	patterns patternCache
}

// Check is one refinement a JSON Schema cannot state: the test a string must pass and the message
// zod gives when it fails. A schema node names its checks with `x-orch-check`.
type Check struct {
	Message string
	OK      func(text string) bool
}

type methodSchemas struct {
	params *Value
	result *Value
	// paramsOptional is whether a request may leave the params out.
	paramsOptional bool
}

// A reference names its schema under one of these: the first in a protocol document, the second in
// a JSON Schema that stands alone.
const (
	componentPrefix  = "#/components/schemas/"
	definitionPrefix = "#/$defs/"
)

func newDocument() *Document {
	return &Document{schemas: map[string]*Value{}, methods: map[string]methodSchemas{}, checks: map[string]string{}, custom: map[string][]Check{}}
}

// Load reads a protocol document: its `components.schemas`, each method's params and result under
// `x-orch-methods`, and the named checks under `x-orch-checks`. A document without the last two
// loads with no methods and no check messages.
func Load(document []byte) (*Document, error) {
	root, err := Decode(document)
	if err != nil {
		return nil, fmt.Errorf("schema: read the document: %w", err)
	}
	loaded := newDocument()
	if schemas := root.Get("components").Get("schemas"); schemas != nil {
		loaded.schemas = schemas.Fields
	}
	if methods := root.Get("x-orch-methods"); methods != nil {
		for _, name := range methods.Keys {
			entry := methods.Fields[name]
			optional := entry.Get("paramsOptional")
			loaded.methods[name] = methodSchemas{params: entry.Get("params"), result: entry.Get("result"), paramsOptional: optional != nil && optional.Kind == Bool && optional.Bool}
		}
	}
	if checks := root.Get("x-orch-checks"); checks != nil {
		for _, check := range checks.Items {
			loaded.checks[check.Text("name")] = check.Text("message")
		}
	}
	return loaded, nil
}

// New is the document of one JSON Schema that stands alone: root's `$defs` are its named schemas.
// It has no methods. root itself is the schema to check values against.
func New(root *Value) *Document {
	loaded := newDocument()
	if definitions := root.Get("$defs"); definitions != nil {
		loaded.schemas = definitions.Fields
	}
	return loaded
}

// Register gives the checks a name stands for. A string whose schema node carries that name under
// `x-orch-check` must pass each one, in order, and a failure reports that check's message.
func (d *Document) Register(name string, checks ...Check) {
	d.custom[name] = checks
}

// Check checks a JSON value against a schema node and returns it as zod's parse outputs it. raw is
// nil for an absent value. A failure is an *Error.
func (d *Document) Check(schema *Value, raw []byte) ([]byte, error) {
	return d.check(schema, raw, false)
}

// Schema is the component schema of that name, or nil.
func (d *Document) Schema(name string) *Value { return d.schemas[name] }

// Params checks a method's params. raw is the params as JSON, or nil when the request carries none.
// It returns the params as zod's parse outputs them: unknown keys of an object that is not strict
// dropped, and a key dropped when its text is empty and its schema says empty means absent. A nil
// result with a nil error means the method takes no params. A failure is an *Error.
func (d *Document) Params(method string, raw []byte) ([]byte, error) {
	schemas, ok := d.methods[method]
	if !ok {
		return nil, fmt.Errorf("schema: no method %q", method)
	}
	if raw == nil && schemas.paramsOptional {
		return nil, nil
	}
	return d.check(schemas.params, raw, true)
}

// Result checks a method's result the same way Params checks its params.
func (d *Document) Result(method string, raw []byte) ([]byte, error) {
	schemas, ok := d.methods[method]
	if !ok {
		return nil, fmt.Errorf("schema: no method %q", method)
	}
	return d.check(schemas.result, raw, false)
}

func (d *Document) check(schema *Value, raw []byte, params bool) ([]byte, error) {
	var input *Value
	if raw != nil {
		decoded, err := Decode(raw)
		if err != nil {
			return nil, err
		}
		input = decoded
	}
	var issues []Issue
	var output *Value
	if params && isNullType(d.resolve(schema)) {
		// The document writes a method that takes no params as null; the zod schema is z.undefined().
		if input != nil {
			issues = []Issue{invalidType("undefined", input)}
		}
	} else {
		issues, output = d.run(schema, input)
	}
	if len(issues) > 0 {
		return nil, &Error{Issues: issues}
	}
	if output == nil {
		return nil, nil
	}
	return Encode(output), nil
}

// validate runs a schema node over a value and returns zod's issues for it, in zod's order. A nil
// value stands for an absent one.
func (d *Document) validate(schema *Value, value *Value) []Issue {
	issues, _ := d.run(schema, value)
	return issues
}

func (d *Document) resolve(schema *Value) *Value {
	for depth := 0; schema != nil && schema.Kind == Object && depth < 64; depth++ {
		ref := schema.Text("$ref")
		if ref == "" {
			return schema
		}
		schema = d.schemas[strings.TrimPrefix(strings.TrimPrefix(ref, componentPrefix), definitionPrefix)]
	}
	return schema
}

func isNullType(schema *Value) bool {
	return schema != nil && schema.Text("type") == "null"
}

// received is the name zod's messages give a value's type (util.parsedType).
func received(value *Value) string {
	if value == nil {
		return "undefined"
	}
	switch value.Kind {
	case Null:
		return "null"
	case Bool:
		return "boolean"
	case Number:
		if math.IsInf(value.Num, 1) {
			return "Infinity"
		}
		if math.IsInf(value.Num, -1) {
			return "-Infinity"
		}
		return "number"
	case String:
		return "string"
	case Array:
		return "array"
	case Object:
		return "object"
	}
	return "object"
}

// invalidType is the issue every zod type raises for a value of another type.
func invalidType(expected string, value *Value) Issue {
	return issue("Invalid input: expected "+expected+", received "+received(value), valueField("expected", text(expected)), valueField("code", text("invalid_type")))
}

// printed is a value as zod's util.stringifyPrimitive prints it: a string quoted, anything else bare.
func printed(value *Value) string {
	if value.Kind == String {
		return `"` + value.Str + `"`
	}
	return string(Encode(value))
}

func same(left, right *Value) bool {
	if left == nil || right == nil || left.Kind != right.Kind {
		return false
	}
	switch left.Kind {
	case Null:
		return true
	case Bool:
		return left.Bool == right.Bool
	case Number:
		return left.Num == right.Num
	case String:
		return left.Str == right.Str
	case Array:
	case Object:
	}
	return false
}

// run is one schema's parse: its issues and what it outputs. A nil output is an absent value.
func (d *Document) run(schema *Value, input *Value) ([]Issue, *Value) {
	schema = d.resolve(schema)
	if schema == nil || schema.Kind != Object {
		return nil, input
	}
	if schema.Text("x-orch-check") == "host-id" {
		return d.checkHostID(input)
	}
	if constant := schema.Get("const"); constant != nil {
		return oneOfValues([]*Value{constant}, input)
	}
	if values := schema.Get("enum"); values != nil {
		return oneOfValues(values.Items, input)
	}
	if options := schema.Get("anyOf"); options != nil {
		return d.union(options.Items, input)
	}
	if options := schema.Get("oneOf"); options != nil {
		return d.discriminated(options.Items, input)
	}
	kind := schema.Get("type")
	if kind == nil {
		return nil, input
	}
	if kind.Kind == Array {
		return d.typeList(schema, kind.Items, input)
	}
	return d.typed(schema, kind.Str, input)
}

// checkHostID is z.custom(isHostId): a custom issue that stops what follows.
func (d *Document) checkHostID(input *Value) ([]Issue, *Value) {
	if input != nil && input.Kind == String && input.Str != "" && js.Trim(input.Str) == input.Str {
		return nil, input
	}
	failed := issue(d.checks["host-id"], valueField("code", text("custom")))
	failed.flow = halts
	return []Issue{failed}, input
}

// oneOfValues is z.literal and z.enum: the value must be one of those listed.
func oneOfValues(values []*Value, input *Value) ([]Issue, *Value) {
	for _, value := range values {
		if same(value, input) {
			return nil, input
		}
	}
	message := "Invalid input: expected " + printed(values[0])
	if len(values) != 1 {
		parts := make([]string, len(values))
		for index, value := range values {
			parts[index] = printed(value)
		}
		message = "Invalid option: expected one of " + strings.Join(parts, "|")
	}
	return []Issue{issue(message, valueField("code", text("invalid_value")), valueField("values", &Value{Kind: Array, Items: values}))}, input
}

// union is z.union, or .nullable() when the options are one schema and null.
func (d *Document) union(options []*Value, input *Value) ([]Issue, *Value) {
	if len(options) == 2 {
		for index, option := range options {
			if isNullType(d.resolve(option)) && len(d.resolve(option).Keys) == 1 {
				if input != nil && input.Kind == Null {
					return nil, input
				}
				return d.run(options[1-index], input)
			}
		}
	}
	return d.firstMatch(len(options), func(index int) ([]Issue, *Value) { return d.run(options[index], input) }, input)
}

// firstMatch is zod's union parse: the first option with no issue wins. When exactly one option
// failed only on checks that do not stop a parse, its issues are the union's. Otherwise the union
// reports every option's issues together.
func (d *Document) firstMatch(count int, option func(index int) ([]Issue, *Value), input *Value) ([]Issue, *Value) {
	results := make([][]Issue, count)
	for index := range count {
		issues, output := option(index)
		if len(issues) == 0 {
			return nil, output
		}
		results[index] = issues
	}
	var open [][]Issue
	for _, issues := range results {
		if !aborted(issues) {
			open = append(open, issues)
		}
	}
	if len(open) == 1 {
		return open[0], input
	}
	return []Issue{issue("Invalid input", valueField("code", text("invalid_union")), nestedIssuesField("errors", results))}, input
}

// typeList is a `type` list: one type and "null" is .nullable(), a longer list a union of bare types.
func (d *Document) typeList(schema *Value, kinds []*Value, input *Value) ([]Issue, *Value) {
	if len(kinds) == 2 {
		for index, kind := range kinds {
			if kind.Str == "null" {
				if input != nil && input.Kind == Null {
					return nil, input
				}
				return d.typed(schema, kinds[1-index].Str, input)
			}
		}
	}
	return d.firstMatch(len(kinds), func(index int) ([]Issue, *Value) { return d.typed(schema, kinds[index].Str, input) }, input)
}

// discriminated is z.discriminatedUnion: the option is picked by the discriminator's value alone.
func (d *Document) discriminated(options []*Value, input *Value) ([]Issue, *Value) {
	if input == nil || input.Kind != Object {
		return []Issue{issue("Invalid input: expected object, received "+received(input), valueField("code", text("invalid_type")), valueField("expected", text("object")))}, input
	}
	resolved := make([]*Value, len(options))
	for index, option := range options {
		resolved[index] = d.resolve(option)
	}
	name := d.discriminator(resolved)
	tag := input.Fields[name]
	var known []*Value
	for _, option := range resolved {
		for _, value := range d.tagValues(option, name) {
			if same(value, tag) {
				return d.run(option, input)
			}
			known = append(known, value)
		}
	}
	quoted := make([]string, len(known))
	for index, value := range known {
		quoted[index] = "'" + strings.Trim(printed(value), `"`) + "'"
	}
	failed := issue("Invalid discriminator value. Expected "+strings.Join(quoted, " | "),
		valueField("code", text("invalid_union")), valueField("errors", &Value{Kind: Array, Items: []*Value{}}), valueField("note", text("No matching discriminator")),
		valueField("discriminator", text(name)), valueField("options", &Value{Kind: Array, Items: known}))
	failed.path = []*Value{text(name)}
	return []Issue{failed}, input
}

// discriminator is the first property that every option pins to a const or an enum.
func (d *Document) discriminator(options []*Value) string {
	if len(options) == 0 {
		return ""
	}
	first := options[0].Get("properties")
	if first == nil {
		return ""
	}
	for _, name := range first.Keys {
		everywhere := true
		for _, option := range options {
			if len(d.tagValues(option, name)) == 0 {
				everywhere = false
				break
			}
		}
		if everywhere {
			return name
		}
	}
	return ""
}

// tagValues is the values an option's property is pinned to, or none.
func (d *Document) tagValues(option *Value, name string) []*Value {
	property := d.resolve(option.Get("properties").Get(name))
	if constant := property.Get("const"); constant != nil {
		return []*Value{constant}
	}
	if values := property.Get("enum"); values != nil {
		return values.Items
	}
	return nil
}

// typed is the zod schema of one JSON type, with the node's other keywords as its checks.
func (d *Document) typed(schema *Value, kind string, input *Value) ([]Issue, *Value) {
	switch kind {
	case "string":
		return d.text(schema, input)
	case "number", "integer":
		return numeric(schema, kind == "integer", input), input
	case "boolean":
		return checkScalarType("boolean", Bool, input), input
	case "null":
		return checkScalarType("null", Null, input), input
	case "array":
		if schema.Get("prefixItems") != nil {
			return d.tuple(schema, input)
		}
		return d.array(schema, input)
	case "object":
		if schema.Get("propertyNames") != nil {
			return d.record(schema, input)
		}
		return d.object(schema, input)
	}
	return nil, input
}

// checkScalarType is the boolean and null types: the value must be of that kind.
func checkScalarType(name string, want Kind, input *Value) []Issue {
	if input != nil && input.Kind == want {
		return nil
	}
	return []Issue{invalidType(name, input)}
}

// sizes are the names zod's messages give what a length counts, by what was measured.
var sizes = map[string]string{"string": "characters", "array": "items"}

// lengthOf is the `length` zod's length checks read off a value, and what zod calls the value. Those
// checks run on anything that has a length, even after the type check failed.
func lengthOf(value *Value) (float64, string, bool) {
	if value == nil {
		return 0, "", false
	}
	switch value.Kind {
	case String:
		return float64(utf16Length(value.Str)), "string", true
	case Array:
		return float64(len(value.Items)), "array", true
	case Object:
		if length := value.Fields["length"]; length != nil && length.Kind == Number {
			return length.Num, "unknown", true
		}
	case Null, Bool, Number:
	}
	return 0, "", false
}

// lengths runs zod's min_length and max_length checks, which a string's minLength and maxLength and
// an array's minItems and maxItems both stand for.
func lengths(schema *Value, minimumKey, maximumKey string, input *Value, issues []Issue) []Issue {
	for _, bound := range []struct {
		key    string
		tooBig bool
	}{{minimumKey, false}, {maximumKey, true}} {
		limit := schema.Get(bound.key)
		if limit == nil || halted(issues) {
			continue
		}
		length, origin, ok := lengthOf(input)
		if !ok {
			continue
		}
		if failed, bad := checkLengthBound(input, origin, length, limit, bound.tooBig); bad {
			issues = append(issues, failed)
		}
	}
	return issues
}

// checkLengthBound is zod's too_small or too_big issue when a length breaks one bound, and false when it passes.
func checkLengthBound(input *Value, origin string, length float64, limit *Value, tooBig bool) (Issue, bool) {
	if origin == "string" {
		length = codePointLength(input, length, limit.Num, tooBig)
	}
	if (!tooBig && length >= limit.Num) || (tooBig && length <= limit.Num) {
		return Issue{}, false
	}
	return lengthIssue(origin, limit, tooBig), true
}

// codePointLength is the code point count once the code units are close enough to the bound to matter.
func codePointLength(input *Value, length float64, bound float64, tooBig bool) float64 {
	if (!tooBig && length >= bound && length < bound*2) || (tooBig && length > bound) {
		return float64(utf8.RuneCountInString(input.Str))
	}
	return length
}

// lengthIssue is the too_small or too_big issue that names the broken bound.
func lengthIssue(origin string, limit *Value, tooBig bool) Issue {
	compare := ">="
	code, word, key := "too_small", "Too small", "minimum"
	if tooBig {
		compare = "<="
		code, word, key = "too_big", "Too big", "maximum"
	}
	size := " to be " + compare + js.Number(limit.Num)
	if unit, sized := sizes[origin]; sized {
		size = " to have " + compare + js.Number(limit.Num) + " " + unit
	}
	failed := issue(word+": expected "+origin+size, valueField("origin", text(origin)), valueField("code", text(code)), valueField(key, limit), valueField("inclusive", boolean(true)))
	failed.flow = proceeds
	return failed
}

// text is z.string() with its checks.
func (d *Document) text(schema *Value, input *Value) ([]Issue, *Value) {
	var issues []Issue
	isText := input != nil && input.Kind == String
	if !isText {
		issues = append(issues, invalidType("string", input))
	}
	issues = lengths(schema, "minLength", "maxLength", input, issues)
	issues = d.checkTextFormat(schema, input, issues)
	name := schema.Text("x-orch-check")
	issues = d.checkCustomText(name, input, issues)
	if name == "empty-is-absent" && isText && input.Str == "" {
		return issues, nil
	}
	return issues, input
}

// checkTextFormat is the pattern and uri format checks of a string, each skipped once an earlier issue aborts.
func (d *Document) checkTextFormat(schema *Value, input *Value, issues []Issue) []Issue {
	if pattern := schema.Text("pattern"); pattern != "" && !aborted(issues) && !d.patterns.matches(pattern, input.Str) {
		message := schema.Text("x-orch-pattern-message")
		if message == "" {
			message = "Invalid string: must match pattern /" + pattern + "/"
		}
		failed := issue(message, valueField("origin", text("string")), valueField("code", text("invalid_format")), valueField("format", text("regex")), valueField("pattern", text("/"+pattern+"/")))
		failed.flow = proceeds
		issues = append(issues, failed)
	}
	if schema.Text("format") == "uri" && !aborted(issues) {
		if parsed, err := url.Parse(js.Trim(input.Str)); err != nil || parsed.Scheme == "" {
			failed := issue("Invalid URL", valueField("code", text("invalid_format")), valueField("format", text("url")))
			failed.flow = proceeds
			issues = append(issues, failed)
		}
	}
	return issues
}

// checkCustomText runs the custom checks registered for a string's x-orch-check, and the built-in non-blank check.
func (d *Document) checkCustomText(name string, input *Value, issues []Issue) []Issue {
	for _, check := range d.custom[name] {
		if !aborted(issues) && !check.OK(input.Str) {
			failed := issue(check.Message, valueField("code", text("custom")))
			failed.flow = proceeds
			issues = append(issues, failed)
		}
	}
	if name == "non-blank" && !aborted(issues) && js.Trim(input.Str) == "" {
		failed := issue(d.checks["non-blank"], valueField("code", text("custom")))
		failed.flow = proceeds
		issues = append(issues, failed)
	}
	return issues
}

// numeric is z.number() with its checks: the int format first, then the bounds.
func numeric(schema *Value, integer bool, input *Value) []Issue {
	if input == nil || input.Kind != Number {
		return []Issue{invalidType("number", input)}
	}
	if math.IsInf(input.Num, 0) {
		return []Issue{issue("Invalid input: expected number, received "+received(input), valueField("expected", text("number")), valueField("code", text("invalid_type")), valueField("received", text(received(input))))}
	}
	if integer && input.Num != math.Trunc(input.Num) {
		failed := issue("Invalid input: expected int, received number", valueField("expected", text("int")), valueField("format", text("safeint")), valueField("code", text("invalid_type")))
		failed.flow = halts
		return []Issue{failed}
	}
	var issues []Issue
	if integer && math.Abs(input.Num) > js.MaxSafeInteger {
		issues = append(issues, checkSafeInteger(input))
	}
	return checkNumberBounds(schema, integer, input, issues)
}

// checkSafeInteger is the too_big or too_small issue for an integer outside the safe integer range.
func checkSafeInteger(input *Value) Issue {
	note := text("Integers must be within the safe integer range.")
	failed := issue("Too big: expected int to be <=9007199254740991", valueField("code", text("too_big")), valueField("maximum", number(js.MaxSafeInteger)), valueField("note", note), valueField("origin", text("int")), valueField("inclusive", boolean(true)))
	if input.Num < 0 {
		failed = issue("Too small: expected int to be >=-9007199254740991", valueField("code", text("too_small")), valueField("minimum", number(-js.MaxSafeInteger)), valueField("note", note), valueField("origin", text("int")), valueField("inclusive", boolean(true)))
	}
	failed.flow = proceeds
	return failed
}

// checkNumberBounds runs the exclusive and inclusive minimum and maximum of a number schema against it.
func checkNumberBounds(schema *Value, integer bool, input *Value, issues []Issue) []Issue {
	for _, bound := range []struct {
		key       string
		tooBig    bool
		inclusive bool
	}{{"exclusiveMinimum", false, false}, {"minimum", false, true}, {"exclusiveMaximum", true, false}, {"maximum", true, true}} {
		limit := schema.Get(bound.key)
		if limit == nil || (integer && bound.inclusive && math.Abs(limit.Num) == js.MaxSafeInteger) {
			continue
		}
		if failed, bad := checkNumberBound(input.Num, limit, bound.tooBig, bound.inclusive); bad {
			issues = append(issues, failed)
		}
	}
	return issues
}

// checkNumberBound is the issue for a number that breaks one bound, and false when it passes.
func checkNumberBound(num float64, limit *Value, tooBig, inclusive bool) (Issue, bool) {
	passes := num > limit.Num
	if tooBig {
		passes = num < limit.Num
	}
	if passes || (inclusive && num == limit.Num) {
		return Issue{}, false
	}
	code, word, key, sign := "too_small", "Too small", "minimum", ">"
	if tooBig {
		code, word, key, sign = "too_big", "Too big", "maximum", "<"
	}
	if inclusive {
		sign += "="
	}
	failed := issue(word+": expected number to be "+sign+js.Number(limit.Num), valueField("origin", text("number")), valueField("code", text(code)), valueField(key, limit), valueField("inclusive", boolean(inclusive)))
	failed.flow = proceeds
	return failed, true
}

// array is z.array() with its length checks, which run after its items.
func (d *Document) array(schema *Value, input *Value) ([]Issue, *Value) {
	var issues []Issue
	output := input
	if input == nil || input.Kind != Array {
		issues = append(issues, invalidType("array", input))
	} else {
		output = &Value{Kind: Array, Items: make([]*Value, 0, len(input.Items))}
		for index, item := range input.Items {
			found, parsed := d.run(schema.Get("items"), item)
			issues = append(issues, under(number(float64(index)), found)...)
			if parsed == nil {
				parsed = item
			}
			output.Items = append(output.Items, parsed)
		}
	}
	return lengths(schema, "minItems", "maxItems", input, issues), output
}

// tuple is z.tuple(): fixed items, then a rest element when `items` is a schema.
func (d *Document) tuple(schema *Value, input *Value) ([]Issue, *Value) {
	if input == nil || input.Kind != Array {
		return []Issue{invalidType("tuple", input)}, input
	}
	fixed := schema.Get("prefixItems").Items
	rest := schema.Get("items")
	hasRest := rest != nil && rest.Kind == Object
	var issues []Issue
	if !hasRest {
		count := number(float64(len(fixed)))
		if len(input.Items) < len(fixed) {
			return []Issue{issue("Too small: expected array to have >="+js.Number(count.Num)+" items", valueField("code", text("too_small")), valueField("minimum", count), valueField("inclusive", boolean(true)), valueField("origin", text("array")))}, input
		}
		if len(input.Items) > len(fixed) {
			issues = append(issues, issue("Too big: expected array to have <="+js.Number(count.Num)+" items", valueField("code", text("too_big")), valueField("maximum", count), valueField("inclusive", boolean(true)), valueField("origin", text("array"))))
		}
	}
	for index, item := range fixed {
		var value *Value
		if index < len(input.Items) {
			value = input.Items[index]
		}
		found, _ := d.run(item, value)
		issues = append(issues, under(number(float64(index)), found)...)
	}
	if hasRest {
		for index := len(fixed); index < len(input.Items); index++ {
			found, _ := d.run(rest, input.Items[index])
			issues = append(issues, under(number(float64(index)), found)...)
		}
	}
	return issues, input
}

// unrecognized is the issue a strict object and an enum-keyed record raise for keys they do not know.
func unrecognized(keys []string) Issue {
	quoted := make([]string, len(keys))
	values := make([]*Value, len(keys))
	for index, key := range keys {
		quoted[index] = `"` + key + `"`
		values[index] = text(key)
	}
	word := "Unrecognized key: "
	if len(keys) > 1 {
		word = "Unrecognized keys: "
	}
	failed := issue(word+strings.Join(quoted, ", "), valueField("code", text("unrecognized_keys")), valueField("keys", &Value{Kind: Array, Items: values}))
	failed.flow = proceeds
	return failed
}

// object is z.object(): its properties in the schema's order, then the keys it does not list.
func (d *Document) object(schema *Value, input *Value) ([]Issue, *Value) {
	if input == nil || input.Kind != Object {
		return []Issue{invalidType("object", input)}, input
	}
	output := &Value{Kind: Object, Fields: map[string]*Value{}}
	issues := d.parseObjectProperties(schema, input, output, collectRequiredKeys(schema))
	extra := schema.Get("additionalProperties")
	if extra == nil {
		return issues, output
	}
	return append(issues, d.parseExtraProperties(schema, input, extra, output)...), output
}

// collectRequiredKeys is the set of keys the schema lists as required.
func collectRequiredKeys(schema *Value) map[string]bool {
	required := map[string]bool{}
	if names := schema.Get("required"); names != nil {
		for _, name := range names.Items {
			required[name.Str] = true
		}
	}
	return required
}

// parseObjectProperties parses the schema's listed properties in its order and keeps each parsed value in output.
func (d *Document) parseObjectProperties(schema *Value, input *Value, output *Value, required map[string]bool) []Issue {
	properties := schema.Get("properties")
	if properties == nil {
		return nil
	}
	var issues []Issue
	for _, key := range properties.Keys {
		value, present := input.Fields[key]
		if !present && !required[key] {
			continue
		}
		if !present && readNonoptionalMark(properties.Fields[key]) {
			// .required() over an optional schema: the inner schema takes the absent value.
			issues = append(issues, nonoptional(key))
			continue
		}
		found, parsed := d.run(properties.Fields[key], value)
		issues = append(issues, under(text(key), found)...)
		if !present && len(found) == 0 {
			// A required key whose schema takes an absent value is still required.
			issues = append(issues, nonoptional(key))
		}
		keepOutputField(output, key, parsed)
	}
	return issues
}

// parseExtraProperties parses the keys the schema does not list against additionalProperties, or reports them when that is false.
func (d *Document) parseExtraProperties(schema *Value, input *Value, extra *Value, output *Value) []Issue {
	properties := schema.Get("properties")
	var issues []Issue
	var unknown []string
	for _, key := range input.Keys {
		if properties.Get(key) != nil {
			continue
		}
		if extra.Kind == Bool {
			if !extra.Bool {
				unknown = append(unknown, key)
			}
			continue
		}
		found, parsed := d.run(extra, input.Fields[key])
		issues = append(issues, under(text(key), found)...)
		keepOutputField(output, key, parsed)
	}
	if len(unknown) > 0 {
		issues = append(issues, unrecognized(unknown))
	}
	return issues
}

// readNonoptionalMark reports whether a property schema carries the x-orch-nonoptional marker.
func readNonoptionalMark(property *Value) bool {
	marked := property.Get("x-orch-nonoptional")
	return marked != nil && marked.Kind == Bool && marked.Bool
}

// keepOutputField adds a parsed key to the output object when the parse produced a value.
func keepOutputField(output *Value, key string, value *Value) {
	if value != nil {
		output.Keys = append(output.Keys, key)
		output.Fields[key] = value
	}
}

// nonoptional is zod's issue for a required key that was left out and whose schema takes an absent value.
func nonoptional(key string) Issue {
	missing := issue("Invalid input: expected nonoptional, received undefined", valueField("code", text("invalid_type")), valueField("expected", text("nonoptional")))
	missing.path = []*Value{text(key)}
	return missing
}

// record is z.record(): every key against the key schema, every value against the value schema.
func (d *Document) record(schema *Value, input *Value) ([]Issue, *Value) {
	if input == nil || input.Kind != Object {
		return []Issue{invalidType("record", input)}, input
	}
	names := d.resolve(schema.Get("propertyNames"))
	listed := names.Get("enum") != nil || names.Get("const") != nil
	var issues []Issue
	var unknown []string
	output := &Value{Kind: Object, Fields: map[string]*Value{}}
	for _, key := range input.Keys {
		if found, _ := d.run(names, text(key)); len(found) > 0 {
			if listed {
				unknown = append(unknown, key)
				continue
			}
			bad := issue("Invalid key in record", valueField("code", text("invalid_key")), valueField("origin", text("record")), issuesField("issues", found))
			bad.path = []*Value{text(key)}
			issues = append(issues, bad)
			continue
		}
		found, parsed := d.run(schema.Get("additionalProperties"), input.Fields[key])
		issues = append(issues, under(text(key), found)...)
		if parsed != nil {
			output.Keys = append(output.Keys, key)
			output.Fields[key] = parsed
		}
	}
	if len(unknown) > 0 {
		issues = append(issues, unrecognized(unknown))
	}
	return issues, output
}

// patternCache is compiled patterns by their source. The zero value holds none.
type patternCache struct {
	mu     sync.Mutex
	values map[string]*regexp.Regexp
}

// matches runs a JavaScript regular expression from the document over text. Go's syntax differs in
// what `\s`, `\S` and `.` cover, so those three are rewritten to JavaScript's meaning first.
func (patterns *patternCache) matches(pattern, text string) bool {
	patterns.mu.Lock()
	defer patterns.mu.Unlock()
	expression := patterns.values[pattern]
	if expression == nil {
		compiled, err := regexp.Compile(goPattern(pattern))
		if err != nil {
			return false
		}
		expression = compiled
		if patterns.values == nil {
			patterns.values = make(map[string]*regexp.Regexp)
		}
		patterns.values[pattern] = expression
	}
	return expression.MatchString(text)
}

// writeGoEscape writes one escaped character of a JavaScript pattern, with `\s` and `\S` in Go's syntax.
func writeGoEscape(out *strings.Builder, next byte, inClass bool) {
	switch {
	case next == 's' && inClass:
		out.WriteString(js.SpaceClass)
	case next == 's':
		out.WriteString("[" + js.SpaceClass + "]")
	case next == 'S' && !inClass:
		out.WriteString("[^" + js.SpaceClass + "]")
	default:
		out.WriteByte('\\')
		out.WriteByte(next)
	}
}

// goPattern rewrites a JavaScript pattern so Go's regexp gives `\s`, `\S` and `.` JavaScript's meaning.
func goPattern(pattern string) string {
	var out strings.Builder
	inClass := false
	for index := 0; index < len(pattern); index++ {
		char := pattern[index]
		switch {
		case char == '\\' && index+1 < len(pattern):
			index++
			writeGoEscape(&out, pattern[index], inClass)
		case char == '[' && !inClass:
			inClass = true
			out.WriteByte(char)
		case char == ']' && inClass:
			inClass = false
			out.WriteByte(char)
		case char == '.' && !inClass:
			out.WriteString(`[^\n\r\x{2028}\x{2029}]`)
		default:
			out.WriteByte(char)
		}
	}
	return out.String()
}
