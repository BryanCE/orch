package cli

import (
	"io/fs"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDurationParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/duration.ts") {
		text, now := parity.Arg[string](t, c, 0), parity.Arg[float64](t, c, 1)
		var got any
		var err error
		if c.Fn == "durationInstant" {
			got, err = DurationInstant(text, now)
		} else {
			got, err = DurationSpan(text, now)
		}
		if err != nil {
			got = err
		}
		parity.Same(t, c, got)
	}
}
func TestUsageParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/usage.ts") {
		switch c.Fn {
		case "flagUsage":
			parity.Same(t, c, FlagUsage(parity.Arg[orchd.FlagSpec](t, c, 0)))
		case "synopsis":
			parity.Same(t, c, Synopsis(parity.Arg[orchd.CommandSpec](t, c, 0), parity.Arg[[]string](t, c, 1)))
		case "unnamedFlags":
			parity.Same(t, c, UnnamedFlags(parity.Arg[orchd.CommandSpec](t, c, 0)))
		case "usageLine":
			parity.Same(t, c, UsageLine(parity.Arg[orchd.CommandSpec](t, c, 0), parity.Arg[[]string](t, c, 1)))
		case "usageError":
			spec, path := parity.Arg[orchd.CommandSpec](t, c, 0), parity.Arg[[]string](t, c, 1)
			var reason *string
			if len(c.Args) > 2 {
				value := parity.Arg[string](t, c, 2)
				reason = &value
			}
			parity.Same(t, c, UsageErrorFor(spec, path, reason).Message)
		}
	}
}
func TestParseParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/parse.ts") {
		spec, argv, globals := parity.Arg[orchd.CommandSpec](t, c, 0), parity.Arg[[]string](t, c, 1), parity.Arg[[]orchd.FlagSpec](t, c, 2)
		got, err := ParseInvocation(spec, argv, globals)
		if err != nil {
			parity.Same(t, c, err)
		} else {
			parity.Same(t, c, got)
		}
	}
}
func TestCountParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/count.ts") {
		var value *string
		if len(c.Args) > 0 && string(c.Args[0]) != "null" {
			text := parity.Arg[string](t, c, 0)
			value = &text
		}
		flags := ParsedFlags{Singles: map[string]string{}}
		if value != nil {
			flags.Singles["-n"] = *value
		}
		placeholder := "<count>"
		flagSpecs := []orchd.FlagSpec{{Name: "-n", Arity: orchd.FlagArityOne, Placeholder: &placeholder, Help: "count"}}
		spec := orchd.CommandSpec{Name: "tail", Summary: "tail", Flags: flagSpecs}
		got, err := ReadCount(Invocation{Command: spec, Path: []string{"tail"}, Flags: flags})
		if err != nil {
			parity.Same(t, c, err)
		} else {
			parity.Same(t, c, got)
		}
	}
}
func TestDocParity(t *testing.T) {
	root := fs.FS(os.DirFS("../../../orch"))
	for _, c := range parity.Calls(t, "scripts/parity/cli/doc.ts") {
		name := parity.Arg[string](t, c, 0)
		if c.Fn == "helpDocPath" {
			parity.Same(t, c, HelpDocPath(name))
		} else {
			parity.Same(t, c, ReadHelpDoc(root, name))
		}
	}
}
func TestHelpParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/help.ts") {
		switch c.Fn {
		case "mapSynopsis":
			parity.Same(t, c, MapSynopsis(parity.Arg[orchd.CommandSpec](t, c, 0)))
		case "renderMap":
			parity.Same(t, c, RenderMap(parity.Arg[[]orchd.CommandSpec](t, c, 0)))
		case "renderTopic":
			spec := parity.Arg[orchd.CommandSpec](t, c, 0)
			doc := parity.Arg[HelpDoc](t, c, 1)
			globals := parity.Arg[[]orchd.FlagSpec](t, c, 2)
			parity.Same(t, c, RenderTopic(spec, doc, globals))
		}
	}
}
func TestUsageErrorParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/spec.ts") {
		parity.Same(t, c, UsageError{Message: parity.Arg[string](t, c, 0)})
	}
}
