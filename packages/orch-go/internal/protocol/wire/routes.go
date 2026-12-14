// Package protocol provides helpers for HTTP routes and REST requests.
package wire

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// DecodeResult checks a daemon result against the protocol and decodes it into its result type.
func DecodeResult[T any](method string, raw json.RawMessage) (T, error) {
	var zero T
	checked, err := DaemonResult(method, raw, Protocol())
	if err != nil {
		return zero, err
	}
	result, err := orchjson.Decode[T](checked)
	if err != nil {
		return zero, fmt.Errorf("%s: orchd answered a result this orch cannot read: %w", method, err)
	}
	return result, nil
}

// HTTP_VERBS lists the verbs used by REST routes.
var HTTP_VERBS = []string{"get", "post", "put", "patch", "delete"}

// BODYLESS_VERBS is the set of verbs whose params come from path and query.
var BODYLESS_VERBS = map[string]struct{}{"get": {}, "delete": {}}

// ROUTE_TAGS describes the groups the API's operations are listed under.
var ROUTE_TAGS = map[string]string{
	"agents":    "Spawn, drive, read and close agents.",
	"screens":   "Attach to an agent's terminal, send it input, and lay out its tab.",
	"messages":  "Mail between agents and orchs, and notifications to the human.",
	"questions": "Questions agents ask, and their answers.",
	"queue":     "The durable task queue idle agents take work from.",
	"councils":  "Multi-model councils that score a subject round by round.",
	"spaces":    "Spaces: the groups agents and orchs work in.",
	"grants":    "Grants a human signs to let a gated command run, and command locks.",
	"hosts":     "Linked hosts orchd runs agents on, and paired orchs.",
	"reviews":   "Worktree reviews and runs.",
	"settings":  "Reading and writing settings.",
	"setup":     "Installing and checking orch, its harnesses and plexers.",
	"daemon":    "orchd itself: its status, reloads, updates and event streams.",
	"peers":     "Calls one orchd makes to another over a host link.",
	"harness":   "Calls a harness bridge makes to report what its agent does.",
}

// Route is one REST endpoint.
type Route struct {
	Verb     string `json:"verb"`
	Path     string `json:"path"`
	Tag      string `json:"tag"`
	Summary  string `json:"summary"`
	Internal bool   `json:"internal,omitempty"`
}

// RouteOutcome is what matching a verb and path against the route table finds: a RouteMatch, NoPath or NoVerb.
type RouteOutcome interface{ routeOutcome() }

// RouteMatch is the route a verb and path match.
type RouteMatch struct {
	Method     string            `json:"method"`
	PathParams map[string]string `json:"pathParams"`
}

// NoPath is the outcome when no route has the path.
type NoPath struct{}

// NoVerb is the outcome when a route has the path under another verb.
type NoVerb struct{}

func (RouteMatch) routeOutcome() {}
func (NoPath) routeOutcome()     {}
func (NoVerb) routeOutcome()     {}

func (NoPath) MarshalJSON() ([]byte, error) { return []byte(`"no-path"`), nil }
func (NoVerb) MarshalJSON() ([]byte, error) { return []byte(`"no-verb"`), nil }

type compiledRoute struct {
	method   string
	route    Route
	segments []string
}

var paramSegment = regexp.MustCompile(`^\{([A-Za-z][A-Za-z0-9]*)\}$`)

// RouteMatcher builds a matcher for a complete route table.
func RouteMatcher(table map[string]Route) (func(verb, path string) RouteOutcome, error) {
	seen := map[string]bool{}
	list := []compiledRoute{}
	for method, route := range table {
		if !IsRPCMethodName(method) {
			return nil, fmt.Errorf("not a method: %s", method)
		}
		key := route.Verb + " " + route.Path
		if seen[key] {
			return nil, fmt.Errorf("two routes are %s %s", route.Verb, route.Path)
		}
		seen[key] = true
		list = append(list, compiledRoute{method, route, strings.Split(route.Path, "/")})
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i].segments, list[j].segments
		n := len(a)
		if len(b) < n {
			n = len(b)
		}
		for index := 0; index < n; index++ {
			aParam, bParam := paramSegment.MatchString(a[index]), paramSegment.MatchString(b[index])
			if aParam != bParam {
				return !aParam
			}
			if !aParam && a[index] != b[index] {
				return a[index] < b[index]
			}
		}
		return len(a) < len(b)
	})
	return func(verb, path string) RouteOutcome {
		if path != "/" && strings.HasSuffix(path, "/") {
			path = strings.TrimSuffix(path, "/")
		}
		raw := strings.Split(path, "/")
		segments := make([]string, len(raw))
		for index, segment := range raw {
			decoded, err := url.PathUnescape(segment)
			if err != nil {
				return NoPath{}
			}
			segments[index] = decoded
		}
		pathMatched := false
		for _, candidate := range list {
			if len(candidate.segments) != len(segments) {
				continue
			}
			params := map[string]string{}
			matched := true
			for index, segment := range segments {
				match := paramSegment.FindStringSubmatch(candidate.segments[index])
				if match != nil {
					params[match[1]] = segment
				} else if candidate.segments[index] != segment {
					matched = false
					break
				}
			}
			if !matched {
				continue
			}
			pathMatched = true
			if candidate.route.Verb == verb {
				return RouteMatch{candidate.method, params}
			}
		}
		if pathMatched {
			return NoVerb{}
		}
		return NoPath{}
	}, nil
}

// QueryParams converts query values according to the fields declared by a method's params schema.
func QueryParams(fields []orchd.RouteField, search url.Values) map[string]json.RawMessage {
	declared := make(map[string]orchd.RouteField, len(fields))
	for _, field := range fields {
		declared[field.Name] = field
	}
	params := map[string]json.RawMessage{}
	for key, values := range search {
		field, found := declared[key]
		if !found {
			params[key] = encodeQueryValue(firstValue(values))
			continue
		}
		if field.Array {
			items := make([]json.RawMessage, len(values))
			for index, value := range values {
				items[index] = queryValue(field.Kind, value)
			}
			params[key] = encodeQueryValue(items)
			continue
		}
		params[key] = queryValue(field.Kind, firstValue(values))
	}
	return params
}

// encodeQueryValue is the JSON of a string, a number, a boolean or a list of those, which marshalling cannot refuse.
func encodeQueryValue(value any) json.RawMessage {
	encoded, _ := json.Marshal(value)
	return encoded
}

func firstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func queryValue(kind, value string) json.RawMessage {
	switch kind {
	case "number":
		number, valid, rangeError := queryNumber(value)
		if valid && !rangeError && !math.IsInf(number, 0) && !math.IsNaN(number) {
			return encodeQueryValue(number)
		}
	case "boolean":
		if value == "true" || value == "false" {
			return json.RawMessage(value)
		}
	}
	return encodeQueryValue(value)
}

// QueryNumber is Number(text): the number the text spells, and false when it is NaN.
func QueryNumber(text string) (float64, bool) {
	number, valid, _ := queryNumber(text)
	return number, valid
}

func queryNumber(text string) (float64, bool, bool) {
	trimmed := js.Trim(text)
	if trimmed == "" {
		return 0, true, false
	}
	if len(trimmed) > 2 && trimmed[0] == '0' {
		base := 0
		switch trimmed[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			parsed, err := strconv.ParseUint(trimmed[2:], base, 64)
			if err != nil {
				return 0, false, false
			}
			return float64(parsed), true, false
		}
	}
	switch trimmed {
	case "Infinity", "+Infinity":
		return math.Inf(1), true, false
	case "-Infinity":
		return math.Inf(-1), true, false
	}
	if strings.ContainsAny(strings.ToLower(trimmed), "nixp_") {
		return 0, false, false
	}
	parsed, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		if numError, ok := err.(*strconv.NumError); ok && numError.Err == strconv.ErrRange {
			return parsed, true, true
		}
		return 0, false, false
	}
	return parsed, true, false
}

// RouteParams merges the query, body, path params and caller in that order.
func RouteParams(fields []orchd.RouteField, search url.Values, body map[string]json.RawMessage, pathParams map[string]string, caller json.RawMessage, callerPresent bool) map[string]json.RawMessage {
	params := QueryParams(fields, search)
	for key, value := range body {
		params[key] = value
	}
	for key, value := range pathParams {
		params[key] = encodeQueryValue(value)
	}
	if callerPresent {
		params["caller"] = caller
	}
	return params
}
