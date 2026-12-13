package backends

import (
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSharedCliParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/shared-cli.ts") {
		switch call.Fn {
		case "FindFreshCacheEntry":
			cache := parity.Arg[map[string]CliCacheEntry](t, call, 0)
			args := parity.Arg[[]string](t, call, 1)
			ttl := parity.Arg[float64](t, call, 2)
			now := float64(1000)
			for _, entry := range cache {
				if entry.At == 100 {
					now = entry.At + ttl/2
				}
			}
			parity.Same(t, call, FindFreshCacheEntry(now, cache, args, ttl))
		case "BuildCommandFailure":
			parity.Same(t, call, BuildCommandFailure(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1), parity.Arg[string](t, call, 2)))
		case "ParseCliJson":
			value := parity.Arg[any](t, call, 0)
			command := parity.Arg[string](t, call, 2)
			parsed, err := ParseCliJson(value, func(input any) (any, []string) {
				object, ok := input.(map[string]any)
				if !ok {
					return nil, []string{"Invalid input: expected object, received " + jsonType(input)}
				}
				text, ok := object["value"].(string)
				if !ok {
					return nil, []string{"Invalid input: expected string, received " + jsonType(object["value"])}
				}
				return map[string]any{"value": text}, nil
			}, command)
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, parsed)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func jsonType(value any) string {
	switch value.(type) {
	case nil:
		return "undefined"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return fmt.Sprintf("%T", value)
	}
}
