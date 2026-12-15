package wire

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type restRequest struct {
	Verb    string             `json:"verb"`
	Target  string             `json:"target"`
	Headers map[string]string  `json:"headers"`
	Body    types.Null[string] `json:"body"`
}

// restField is one member of the params object, in the order the object gave it.
type restField struct {
	key string
	raw json.RawMessage
}

// restFields reads the members of a JSON object in order. A params value that is a json.RawMessage is
// read as it is, so the order and text of every member survive; any other value is marshalled first.
func restFields(params json.RawMessage) ([]restField, bool) {
	dec := json.NewDecoder(bytes.NewReader(params))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return nil, false
	}
	var fields []restField
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return nil, false
		}
		var key string
		switch value := token.(type) {
		case string:
			key = value
		default:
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

// restRequestFor builds the HTTP request that calls one method over REST.
func restRequestFor(method string, params json.RawMessage, route Route) (restRequest, error) {
	var rest restFieldList
	if params != nil {
		fields, ok := restFields(params)
		if !ok {
			return restRequest{}, fmt.Errorf("%s params must be an object", method)
		}
		rest = fields
	}
	headers := map[string]string{}
	path, err := fillPath(method, route.Path, &rest)
	if err != nil {
		return restRequest{}, err
	}
	if raw, ok := rest.take("caller"); ok {
		headers[protocol.CallerHeader] = compactJSON(raw)
	}
	if IsBodylessVerb(route.Verb) {
		target, err := queryTarget(path, rest)
		if err != nil {
			return restRequest{}, err
		}
		return restRequest{route.Verb, target, headers, types.Null[string]{}}, nil
	}
	headers["content-type"] = orchd.ContentTypesJSON
	body, err := jsonBody(rest)
	if err != nil {
		return restRequest{}, err
	}
	return restRequest{route.Verb, path, headers, types.Null[string]{Set: true, Value: body}}, nil
}

// restFieldList is the members of a params object that are not yet sent as a path param, the caller or a query.
type restFieldList []restField

// take removes the named member from the list and returns its value.
func (list *restFieldList) take(name string) (json.RawMessage, bool) {
	for i, field := range *list {
		if field.key == name {
			*list = append((*list)[:i:i], (*list)[i+1:]...)
			return field.raw, true
		}
	}
	return nil, false
}

// fillPath writes each {name} of the path from the member of that name, taking it out of the list.
func fillPath(method string, path string, rest *restFieldList) (string, error) {
	for {
		start := strings.Index(path, "{")
		if start < 0 {
			return path, nil
		}
		end := strings.Index(path[start:], "}")
		if end < 0 {
			return path, nil
		}
		end += start
		name := path[start+1 : end]
		raw, ok := rest.take(name)
		if !ok {
			return "", fmt.Errorf("%s needs %s", method, name)
		}
		text, err := queryValueText(raw)
		if err != nil {
			return "", err
		}
		path = path[:start] + encodeURIComponent(text) + path[end+1:]
	}
}

// queryTarget appends the members left over to the path as a query string.
func queryTarget(path string, rest restFieldList) (string, error) {
	var query []string
	for _, field := range rest {
		values := []json.RawMessage{field.raw}
		if orchjson.Kind(field.raw) == '[' {
			if err := json.Unmarshal(field.raw, &values); err != nil {
				return "", err
			}
		}
		for _, value := range values {
			text, err := queryValueText(value)
			if err != nil {
				return "", err
			}
			query = append(query, urlSearchEscape(field.key)+"="+urlSearchEscape(text))
		}
	}
	if len(query) == 0 {
		return path, nil
	}
	return path + "?" + strings.Join(query, "&"), nil
}

// jsonBody writes the members left over as one JSON object, each value as its own text.
func jsonBody(rest restFieldList) (string, error) {
	members := make([]string, len(rest))
	for i, field := range rest {
		key, err := json.Marshal(field.key)
		if err != nil {
			return "", err
		}
		members[i] = string(key) + ":" + compactJSON(field.raw)
	}
	return "{" + strings.Join(members, ",") + "}", nil
}

// queryValueText is how JavaScript's String() writes one JSON value: a list joins its members with commas, an object is "[object Object]".
func queryValueText(raw json.RawMessage) (string, error) {
	switch orchjson.Kind(raw) {
	case '"':
		var text string
		err := json.Unmarshal(raw, &text)
		return text, err
	case '[':
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return "", err
		}
		parts := make([]string, len(items))
		for i, item := range items {
			text, err := queryValueText(item)
			if err != nil {
				return "", err
			}
			parts[i] = text
		}
		return strings.Join(parts, ","), nil
	case '{':
		return "[object Object]", json.Unmarshal(raw, &map[string]json.RawMessage{})
	case 't', 'f', 'n':
		return string(bytes.TrimSpace(raw)), nil
	}
	var number float64
	err := json.Unmarshal(raw, &number)
	return js.Number(number), err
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
