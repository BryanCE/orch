package wire

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
)

type RestRequest struct {
	Verb    string            `json:"verb"`
	Target  string            `json:"target"`
	Headers map[string]string `json:"headers"`
	Body    *string           `json:"body"`
}

// restField is one member of the params object, in the order the object gave it.
type restField struct {
	key string
	raw json.RawMessage
}

// restFields reads the members of a JSON object in order. A params value that is a json.RawMessage is
// read as it is, so the order and text of every member survive; any other value is marshalled first.
func restFields(params any) ([]restField, bool) {
	var data []byte
	if raw, ok := params.(json.RawMessage); ok {
		data = raw
	} else {
		b, err := json.Marshal(params)
		if err != nil {
			return nil, false
		}
		data = b
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return nil, false
	}
	var fields []restField
	for dec.More() {
		token, err := dec.Token()
		key, isKey := token.(string)
		if err != nil || !isKey {
			return nil, false
		}
		var raw json.RawMessage
		if dec.Decode(&raw) != nil {
			return nil, false
		}
		fields = append(fields, restField{key, raw})
	}
	if token, err := dec.Token(); err != nil || token != json.Delim('}') {
		return nil, false
	}
	return fields, true
}

// compactJSON removes the insignificant whitespace of one JSON value without rewriting its text.
func compactJSON(raw json.RawMessage) string {
	var out bytes.Buffer
	if json.Compact(&out, raw) != nil {
		return string(raw)
	}
	return out.String()
}

// RestRequestFor builds the HTTP request that calls one method over REST.
func RestRequestFor(method string, params any, route Route) (RestRequest, error) {
	var rest []restField
	if params != nil {
		fields, ok := restFields(params)
		if !ok {
			return RestRequest{}, fmt.Errorf("%s params must be an object", method)
		}
		rest = fields
	}
	take := func(name string) (json.RawMessage, bool) {
		for i, field := range rest {
			if field.key == name {
				rest = append(rest[:i:i], rest[i+1:]...)
				return field.raw, true
			}
		}
		return nil, false
	}
	headers := map[string]string{}
	path := route.Path
	for {
		start := strings.Index(path, "{")
		if start < 0 {
			break
		}
		end := strings.Index(path[start:], "}")
		if end < 0 {
			break
		}
		end += start
		name := path[start+1 : end]
		raw, ok := take(name)
		if !ok {
			return RestRequest{}, fmt.Errorf("%s needs %s", method, name)
		}
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			return RestRequest{}, err
		}
		path = path[:start] + encodeURIComponent(queryValueText(value)) + path[end+1:]
	}
	if raw, ok := take("caller"); ok {
		headers[protocol.CallerHeader] = compactJSON(raw)
	}
	if _, ok := BODYLESS_VERBS[route.Verb]; ok {
		var query []string
		add := func(key string, value any) {
			query = append(query, urlSearchEscape(key)+"="+urlSearchEscape(queryValueText(value)))
		}
		for _, field := range rest {
			var value any
			if err := json.Unmarshal(field.raw, &value); err != nil {
				return RestRequest{}, err
			}
			if items, isList := value.([]any); isList {
				for _, item := range items {
					add(field.key, item)
				}
			} else {
				add(field.key, value)
			}
		}
		target := path
		if len(query) != 0 {
			target += "?" + strings.Join(query, "&")
		}
		return RestRequest{route.Verb, target, headers, nil}, nil
	}
	headers["content-type"] = protocol.ContentTypes["json"]
	members := make([]string, len(rest))
	for i, field := range rest {
		key, err := json.Marshal(field.key)
		if err != nil {
			return RestRequest{}, err
		}
		members[i] = string(key) + ":" + compactJSON(field.raw)
	}
	body := "{" + strings.Join(members, ",") + "}"
	return RestRequest{route.Verb, path, headers, &body}, nil
}

func queryValueText(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return numberText(x)
	case []any:
		a := make([]string, len(x))
		for i, e := range x {
			a[i] = queryValueText(e)
		}
		return strings.Join(a, ",")
	case map[string]any:
		return "[object Object]"
	default:
		return fmt.Sprint(v)
	}
}

// numberText prints a number as JavaScript's Number.prototype.toString does for the ranges JSON uses.
func numberText(x float64) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	if x == 0 {
		return "0"
	}
	if abs := math.Abs(x); abs >= 1e-6 && abs < 1e21 {
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return strconv.FormatFloat(x, 'g', -1, 64)
}

// escapeBytes percent-encodes every byte of s that is not a letter, a digit or in keep. A space becomes
// a plus sign when plus is set.
func escapeBytes(s string, keep string, plus bool) string {
	const hex = "0123456789ABCDEF"
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', strings.IndexByte(keep, c) >= 0:
			out.WriteByte(c)
		case c == ' ' && plus:
			out.WriteByte('+')
		default:
			out.WriteByte('%')
			out.WriteByte(hex[c>>4])
			out.WriteByte(hex[c&15])
		}
	}
	return out.String()
}

// encodeURIComponent is JavaScript's function of that name.
func encodeURIComponent(s string) string { return escapeBytes(s, "-_.!~*'()", false) }

// urlSearchEscape is how URLSearchParams writes one key or value.
func urlSearchEscape(s string) string { return escapeBytes(s, "-_.*", true) }
