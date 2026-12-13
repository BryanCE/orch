package wire

import (
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
)

type RestRequest struct {
	Verb    string            `json:"verb"`
	Target  string            `json:"target"`
	Headers map[string]string `json:"headers"`
	Body    *string           `json:"body"`
}

// RestRequestFor builds the HTTP request that calls one method over REST.
func RestRequestFor(method string, params any, route Route) (RestRequest, error) {
	var rest map[string]any
	if params == nil {
		rest = map[string]any{}
	} else {
		b, e := json.Marshal(params)
		if e != nil {
			return RestRequest{}, e
		}
		if e = json.Unmarshal(b, &rest); e != nil || rest == nil {
			return RestRequest{}, fmt.Errorf("%s params must be an object", method)
		}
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
		value, ok := rest[name]
		if !ok || value == nil {
			return RestRequest{}, fmt.Errorf("%s needs %s", method, name)
		}
		delete(rest, name)
		path = path[:start] + encodeURIComponent(queryValueText(value)) + path[end+1:]
	}
	if caller, ok := rest["caller"]; ok && caller != nil {
		b, e := json.Marshal(caller)
		if e != nil {
			return RestRequest{}, e
		}
		headers[protocol.CallerHeader] = string(b)
		delete(rest, "caller")
	}
	if _, ok := BODYLESS_VERBS[route.Verb]; ok {
		query := url.Values{}
		for k, v := range rest {
			if v == nil {
				continue
			}
			rv := reflect.ValueOf(v)
			if rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) {
				for i := 0; i < rv.Len(); i++ {
					query.Add(k, queryValueText(rv.Index(i).Interface()))
				}
			} else {
				query.Add(k, queryValueText(v))
			}
		}
		target := path
		if s := query.Encode(); s != "" {
			target += "?" + s
		}
		return RestRequest{route.Verb, target, headers, nil}, nil
	}
	headers["content-type"] = protocol.ContentTypes["json"]
	b, e := json.Marshal(rest)
	if e != nil {
		return RestRequest{}, e
	}
	body := string(b)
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
func encodeURIComponent(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
