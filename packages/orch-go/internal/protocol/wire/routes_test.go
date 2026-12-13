package wire

import (
	"net/url"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRoutesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/routes.ts") {
		switch call.Fn {
		case "HTTP_VERBS":
			parity.Same(t, call, HTTP_VERBS)
		case "BODYLESS_VERBS":
			verbs := []string{}
			for verb := range BODYLESS_VERBS {
				verbs = append(verbs, verb)
			}
			if len(verbs) == 2 && verbs[0] > verbs[1] {
				verbs[0], verbs[1] = verbs[1], verbs[0]
			}
			parity.Same(t, call, verbs)
		case "ROUTE_TAGS":
			parity.Same(t, call, ROUTE_TAGS)
		case "pathParamNames":
			parity.Same(t, call, PathParamNames(parity.Arg[string](t, call, 0)))
		case "routeMatcher":
			table := parity.Arg[map[string]Route](t, call, 0)
			matcher, err := RouteMatcher(table)
			if err != nil {
				parity.Same(t, call, err)
				continue
			}
			parity.Same(t, call, matcher(parity.Arg[string](t, call, 1), parity.Arg[string](t, call, 2)))
		case "queryParams":
			fields := parity.Arg[[]orchd.RouteField](t, call, 0)
			search := valuesArg(t, call, 2)
			parity.Same(t, call, QueryParams(fields, search))
		case "routeParams":
			fields := parity.Arg[[]orchd.RouteField](t, call, 0)
			search := valuesArg(t, call, 2)
			body := parity.Arg[map[string]any](t, call, 3)
			path := parity.Arg[map[string]string](t, call, 4)
			caller := parity.Arg[any](t, call, 5)
			callerPresent := parity.Arg[bool](t, call, 6)
			parity.Same(t, call, RouteParams(fields, search, body, path, caller, callerPresent))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

func valuesArg(t *testing.T, call parity.Call, index int) url.Values {
	t.Helper()
	recorded := parity.Arg[map[string][]string](t, call, index)
	values := make(url.Values, len(recorded))
	for key, entries := range recorded {
		values[key] = entries
	}
	return values
}
