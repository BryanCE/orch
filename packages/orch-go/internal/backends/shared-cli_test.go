package backends_test

import (
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSharedCliParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/shared-cli.ts") {
		switch call.Fn {
		case "FindFreshCacheEntry":
			cache := parity.Arg[map[string]backends.CliCacheEntry](t, call, 0)
			args := parity.Arg[[]string](t, call, 1)
			ttl := parity.Arg[float64](t, call, 2)
			now := float64(time.Now().UnixMilli())
			parity.Same(t, call, backends.FindFreshCacheEntry(now, cache, args, ttl))
		case "BuildCommandFailure":
			parity.Same(t, call, backends.BuildCommandFailure(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1), parity.Arg[string](t, call, 2)))
		case "ParseCliJson":
			value := parity.Arg[json.RawMessage](t, call, 0)
			command := parity.Arg[string](t, call, 2)
			answer := func([]string) (json.RawMessage, error) { return value, nil }
			parsed, err := backends.ReadCliJSON(answer, command, nil, func(input json.RawMessage) (map[string]string, error) {
				var object map[string]json.RawMessage
				if err := json.Unmarshal(input, &object); err != nil || object == nil {
					return nil, errors.New("Invalid input: expected object, received " + rawJSONType(input))
				}
				var text string
				if err := json.Unmarshal(object["value"], &text); err != nil {
					return nil, errors.New("Invalid input: expected string, received " + rawJSONType(object["value"]))
				}
				return map[string]string{"value": text}, nil
			})
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, parsed)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func rawJSONType(value json.RawMessage) string {
	for _, char := range value {
		switch char {
		case ' ', '\n', '\r', '\t':
			continue
		case '{':
			return "object"
		case '[':
			return "array"
		case '"':
			return "string"
		case 't', 'f':
			return "boolean"
		case 'n':
			return "null"
		default:
			return "number"
		}
	}
	return "undefined"
}
