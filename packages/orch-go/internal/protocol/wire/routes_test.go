package wire_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"net/url"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRoutesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/routes.ts") {
		checkRoutesCall(t, call)
	}
}

func checkRoutesCall(t *testing.T, call parity.Call) {
	switch call.Fn {
	case "HTTP_VERBS":
		checkHTTPVerbs(t, call)
	case "BODYLESS_VERBS":
		checkBodylessVerbs(t, call)
	case "ROUTE_TAGS":
		parity.Same(t, call, map[string]string{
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
		})
	case "routeMatcher":
		checkRouteMatcher(t, call)
	case "queryParams":
		fields := parity.Arg[[]orchd.RouteField](t, call, 0)
		search := valuesArg(t, call, 2)
		parity.Same(t, call, wire.QueryParams(fields, search))
	case "routeParams":
		fields := parity.Arg[[]orchd.RouteField](t, call, 0)
		search := valuesArg(t, call, 2)
		body := parity.Arg[map[string]json.RawMessage](t, call, 3)
		path := parity.Arg[map[string]string](t, call, 4)
		caller := parity.Arg[json.RawMessage](t, call, 5)
		callerPresent := parity.Arg[bool](t, call, 6)
		parity.Same(t, call, wire.RouteParams(fields, search, body, path, caller, callerPresent))
	default:
		t.Errorf("unknown parity function %q", call.Fn)
	}
}

func checkHTTPVerbs(t *testing.T, call parity.Call) {
	verbs := []string{"get", "post", "put", "patch", "delete"}
	for _, verb := range verbs {
		if !wire.IsHTTPVerb(verb) {
			t.Errorf("IsHTTPVerb(%q) = false, want true", verb)
		}
	}
	parity.Same(t, call, verbs)
}

func checkBodylessVerbs(t *testing.T, call parity.Call) {
	verbs := []string{"get", "delete"}
	for _, verb := range verbs {
		if !wire.IsBodylessVerb(verb) {
			t.Errorf("IsBodylessVerb(%q) = false, want true", verb)
		}
	}
	if len(verbs) == 2 && verbs[0] > verbs[1] {
		verbs[0], verbs[1] = verbs[1], verbs[0]
	}
	parity.Same(t, call, verbs)
}

func checkRouteMatcher(t *testing.T, call parity.Call) {
	table := parity.Arg[map[string]wire.Route](t, call, 0)
	matcher, err := wire.RouteMatcher(table)
	if err != nil {
		parity.SameError(t, call, err)
		return
	}
	parity.Same(t, call, matcher(parity.Arg[string](t, call, 1), parity.Arg[string](t, call, 2)))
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
