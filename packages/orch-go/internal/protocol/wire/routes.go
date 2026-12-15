// Package protocol provides helpers for HTTP routes and REST requests.
package wire

import (
	"encoding/json"
	"errors"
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

// IsHTTPVerb says whether a verb is one REST routes use.
func IsHTTPVerb(verb string) bool {
	switch verb {
	case "get", "post", "put", "patch", "delete":
		return true
	}
	return false
}

// IsBodylessVerb says whether a verb's params come from path and query, not from a body.
func IsBodylessVerb(verb string) bool {
	switch verb {
	case "get", "delete":
		return true
	}
	return false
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
	list, err := compileRoutes(table)
	if err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool { return routeBefore(list[i].segments, list[j].segments) })
	return func(verb, path string) RouteOutcome {
		segments, ok := decodeSegments(trimTrailingSlash(path))
		if !ok {
			return NoPath{}
		}
		fits := fittingRoutes(list, segments)
		if len(fits) == 0 {
			return NoPath{}
		}
		for _, fit := range fits {
			if fit.candidate.route.Verb == verb {
				return RouteMatch{fit.candidate.method, fit.params}
			}
		}
		return NoVerb{}
	}, nil
}

// compileRoutes lists each route of the table with its path split into segments.
func compileRoutes(table map[string]Route) ([]compiledRoute, error) {
	seen := map[string]bool{}
	list := []compiledRoute{}
	for method, route := range table {
		if !isRPCMethodName(method) {
			return nil, fmt.Errorf("not a method: %s", method)
		}
		key := route.Verb + " " + route.Path
		if seen[key] {
			return nil, fmt.Errorf("two routes are %s %s", route.Verb, route.Path)
		}
		seen[key] = true
		list = append(list, compiledRoute{method, route, strings.Split(route.Path, "/")})
	}
	return list, nil
}

// routeBefore orders two route paths: a literal segment before a param, then by text.
func routeBefore(a, b []string) bool {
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
}

// trimTrailingSlash drops one slash at the end of a path, unless the path is the root.
func trimTrailingSlash(path string) string {
	if path != "/" && strings.HasSuffix(path, "/") {
		return strings.TrimSuffix(path, "/")
	}
	return path
}

// decodeSegments splits a path and unescapes each segment; false when a segment is not valid escaping.
func decodeSegments(path string) ([]string, bool) {
	raw := strings.Split(path, "/")
	segments := make([]string, len(raw))
	for index, segment := range raw {
		decoded, err := url.PathUnescape(segment)
		if err != nil {
			return nil, false
		}
		segments[index] = decoded
	}
	return segments, true
}

// routeFit is a route whose path fits a request path, with the params that path gives it.
type routeFit struct {
	candidate compiledRoute
	params    map[string]string
}

// fittingRoutes lists the routes, in table order, whose path fits the segments.
func fittingRoutes(list []compiledRoute, segments []string) []routeFit {
	var fits []routeFit
	for _, candidate := range list {
		if params, ok := candidate.match(segments); ok {
			fits = append(fits, routeFit{candidate, params})
		}
	}
	return fits
}

// match returns the params the segments give the route, and false when the path does not fit.
func (c compiledRoute) match(segments []string) (map[string]string, bool) {
	if len(c.segments) != len(segments) {
		return nil, false
	}
	params := map[string]string{}
	for index, segment := range segments {
		captured := paramSegment.FindStringSubmatch(c.segments[index])
		if captured != nil {
			params[captured[1]] = segment
		} else if c.segments[index] != segment {
			return nil, false
		}
	}
	return params, true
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
func encodeQueryValue[T any](value T) json.RawMessage {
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
	if base := radixOf(trimmed); base != 0 {
		parsed, err := strconv.ParseUint(trimmed[2:], base, 64)
		if err != nil {
			return 0, false, false
		}
		return float64(parsed), true, false
	}
	if infinite, ok := infinityNumber(trimmed); ok {
		return infinite, true, false
	}
	if strings.ContainsAny(strings.ToLower(trimmed), "nixp_") {
		return 0, false, false
	}
	parsed, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		var numError *strconv.NumError
		if errors.As(err, &numError) && numError.Err == strconv.ErrRange {
			return parsed, true, true
		}
		return 0, false, false
	}
	return parsed, true, false
}

// radixOf is the base of a 0x, 0o or 0b prefixed integer, or 0 when the text has no such prefix.
func radixOf(text string) int {
	if len(text) <= 2 || text[0] != '0' {
		return 0
	}
	switch text[1] {
	case 'x', 'X':
		return 16
	case 'o', 'O':
		return 8
	case 'b', 'B':
		return 2
	}
	return 0
}

// infinityNumber is the value of the spelled infinities, and false for any other text.
func infinityNumber(text string) (float64, bool) {
	switch text {
	case "Infinity", "+Infinity":
		return math.Inf(1), true
	case "-Infinity":
		return math.Inf(-1), true
	}
	return 0, false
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
