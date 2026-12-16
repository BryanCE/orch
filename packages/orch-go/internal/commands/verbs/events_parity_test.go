package verbs_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"sort"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

func eventSet(values []string) map[string]struct{} {
	if values == nil {
		return nil
	}
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}
	return set
}

func eventsOptions(t *testing.T, call parity.Call, index int) verbs.EventsOptions {
	t.Helper()
	input := parity.Arg[struct {
		JSON     bool                     `json:"json"`
		SinceSeq orchd.Optional[int64]    `json:"sinceSeq"`
		Once     bool                     `json:"once"`
		Scope    policy.CallerScopeChoice `json:"scope"`
		Only     []string                 `json:"only"`
		Hide     []string                 `json:"hide"`
		Targets  []string                 `json:"targets"`
	}](t, call, index)
	return verbs.EventsOptions{JSON: input.JSON, SinceSeq: input.SinceSeq, Once: input.Once, Scope: input.Scope, Only: eventSet(input.Only), Hide: eventSet(input.Hide), Targets: input.Targets}
}

func TestEventsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/events.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "eventAcceptor":
				options := eventsOptions(t, call, 0)
				var itemNames []string
				if err := json.Unmarshal(call.Args[1], &itemNames); err != nil {
					t.Fatal(err)
				}
				items := make(map[string]struct{}, len(itemNames))
				for _, item := range itemNames {
					items[item] = struct{}{}
				}
				scope := parity.Arg[policy.ResolvedCallerScope](t, call, 2)
				space := parity.Arg[orchd.Optional[string]](t, call, 3)
				event := parity.Arg[orchd.NotifyEvent](t, call, 4)
				parity.Same(t, call, verbs.EventAcceptor(options, items, scope, space)(event))
			case "passesStates":
				options := eventsOptions(t, call, 0)
				event := parity.Arg[orchd.NotifyEvent](t, call, 1)
				parity.Same(t, call, verbs.PassesStates(options)(event))
			case "parseEventsOptions":
				args := parity.Arg[[]string](t, call, 0)
				got, err := verbs.ParseEventsOptions(args, orchd.StreamVerbEvents)
				if err != nil {
					parity.SameError(t, call, err)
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
				parity.Same(t, call, struct {
					JSON     bool                     `json:"json"`
					SinceSeq orchd.Optional[int64]    `json:"sinceSeq"`
					Once     bool                     `json:"once"`
					Scope    policy.CallerScopeChoice `json:"scope"`
					Only     []string                 `json:"only"`
					Hide     []string                 `json:"hide"`
					Targets  []string                 `json:"targets"`
				}{JSON: got.JSON, SinceSeq: got.SinceSeq, Once: got.Once, Scope: got.Scope, Only: only, Hide: hide, Targets: got.Targets})
			case "renderEvent":
				event := parity.Arg[orchd.NotifyEvent](t, call, 0)
				asJSON := parity.Arg[bool](t, call, 1)
				seq := parity.Arg[int64](t, call, 2)
				chars := parity.Arg[int64](t, call, 3)
				space := parity.Arg[string](t, call, 4)
				parity.Same(t, call, verbs.RenderEvent(event, asJSON, seq, chars, space))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
