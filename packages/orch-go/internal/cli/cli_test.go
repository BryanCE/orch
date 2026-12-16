package cli_test

import (
	"io/fs"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDurationParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/duration.ts") {
		text, now := parity.Arg[string](t, c, 0), parity.Arg[float64](t, c, 1)
		var got any
		var err error
		if c.Fn == "durationInstant" {
			got, err = cli.DurationInstant(text, now)
		} else {
			got, err = cli.DurationSpan(text, now)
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
			parity.Same(t, c, cli.FlagUsage(parity.Arg[orchd.FlagSpec](t, c, 0)))
		case "synopsis":
			parity.Same(t, c, cli.Synopsis(parity.Arg[orchd.CommandSpec](t, c, 0), parity.Arg[[]string](t, c, 1)))
		case "unnamedFlags":
			parity.Same(t, c, cli.UnnamedFlags(parity.Arg[orchd.CommandSpec](t, c, 0)))
		case "usageLine":
			parity.Same(t, c, cli.UsageLine(parity.Arg[orchd.CommandSpec](t, c, 0), parity.Arg[[]string](t, c, 1)))
		case "usageError":
			spec, path := parity.Arg[orchd.CommandSpec](t, c, 0), parity.Arg[[]string](t, c, 1)
			var reason string
			if len(c.Args) > 2 {
				reason = parity.Arg[string](t, c, 2)
			}
			parity.Same(t, c, cli.UsageErrorFor(spec, path, reason).Message)
		}
	}
}
func TestParseParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/parse.ts") {
		spec, argv, globals := parity.Arg[orchd.CommandSpec](t, c, 0), parity.Arg[[]string](t, c, 1), parity.Arg[[]orchd.FlagSpec](t, c, 2)
		got, err := cli.ParseInvocation(spec, argv, globals)
		if err != nil {
			parity.SameError(t, c, err)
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
		flags := cli.ParsedFlags{Singles: map[string]string{}}
		if value != nil {
			flags.Singles["-n"] = *value
		}
		placeholder := "<count>"
		flagSpecs := []orchd.FlagSpec{{Name: "-n", Arity: orchd.FlagArityOne, Placeholder: placeholder, Help: "count"}}
		spec := orchd.CommandSpec{Name: "tail", Summary: "tail", Flags: flagSpecs}
		got, err := cli.ReadCount(cli.Invocation{Command: spec, Path: []string{"tail"}, Flags: flags})
		if err != nil {
			parity.SameError(t, c, err)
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
			parity.Same(t, c, cli.HelpDocPath(name))
		} else {
			parity.Same(t, c, cli.ReadHelpDoc(root, name))
		}
	}
}
func TestHelpParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/help.ts") {
		switch c.Fn {
		case "mapSynopsis":
			parity.Same(t, c, cli.MapSynopsis(parity.Arg[orchd.CommandSpec](t, c, 0)))
		case "renderMap":
			parity.Same(t, c, cli.RenderMap(parity.Arg[[]orchd.CommandSpec](t, c, 0)))
		case "renderTopic":
			spec := parity.Arg[orchd.CommandSpec](t, c, 0)
			doc := parity.Arg[cli.HelpDoc](t, c, 1)
			globals := parity.Arg[[]orchd.FlagSpec](t, c, 2)
			parity.Same(t, c, cli.RenderTopic(spec, doc, globals))
		}
	}
}
func TestUsageErrorParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/cli/spec.ts") {
		parity.SameError(t, c, cli.UsageError{Message: parity.Arg[string](t, c, 0)})
	}
}
