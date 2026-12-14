package verbs

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

func TestEventsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/events.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "eventAcceptor":
				options := parity.Arg[EventsOptions](t, call, 0)
				var itemNames []string
				if err := json.Unmarshal(call.Args[1], &itemNames); err != nil {
					t.Fatal(err)
				}
				items := make(map[string]struct{}, len(itemNames))
				for _, item := range itemNames {
					items[item] = struct{}{}
				}
				scope := parity.Arg[policy.ResolvedCallerScope](t, call, 2)
				space := parity.Arg[*string](t, call, 3)
				event := parity.Arg[orchd.NotifyEvent](t, call, 4)
				parity.Same(t, call, EventAcceptor(options, items, scope, space)(event))
			case "passesStates":
				options := parity.Arg[EventsOptions](t, call, 0)
				event := parity.Arg[orchd.NotifyEvent](t, call, 1)
				parity.Same(t, call, PassesStates(options)(event))
			case "parseEventsOptions":
				args := parity.Arg[[]string](t, call, 0)
				got, err := ParseEventsOptions(args, orchd.StreamVerbEvents)
				if err != nil {
					parity.Same(t, call, err)
					return
				}
				var only, hide []string
				for state := range got.Only {
					only = append(only, state)
				}
				for state := range got.Hide {
					hide = append(hide, state)
				}
				sort.Strings(only)
				sort.Strings(hide)
				parity.Same(t, call, map[string]any{
					"json": got.JSON, "sinceSeq": got.SinceSeq, "once": got.Once, "scope": got.Scope,
					"only": only, "hide": hide, "targets": got.Targets,
				})
			case "renderEvent":
				event := parity.Arg[orchd.NotifyEvent](t, call, 0)
				asJSON := parity.Arg[bool](t, call, 1)
				seq := parity.Arg[int64](t, call, 2)
				chars := parity.Arg[int64](t, call, 3)
				space := parity.Arg[*string](t, call, 4)
				parity.Same(t, call, RenderEvent(event, asJSON, seq, chars, space))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
