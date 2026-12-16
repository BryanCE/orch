// Command typed runs each check that reads the module's types, on one load of the module.
package main

import (
	"flag"
	"io"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/tools/exported"
	"github.com/BryanCE/orch/packages/orch-go/tools/floatverb"
	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
	"github.com/BryanCE/orch/packages/orch-go/tools/nilfunc"
	"github.com/BryanCE/orch/packages/orch-go/tools/oneimpl"
	"github.com/BryanCE/orch/packages/orch-go/tools/sumswitch"
	"github.com/BryanCE/orch/packages/orch-go/tools/unitctx"
)

func main() {
	prune := flag.Bool("prune", false, "lower each baseline to what the code holds now, or create it")
	list := flag.Bool("list", false, "list each exported name that no other package uses")
	unexport := flag.Bool("unexport", false, "rename each name that nothing outside its package uses to its unexported form")
	flag.Parse()
	if *unexport {
		os.Exit(exported.UnexportRoot(".", os.Stdout))
	}
	os.Exit(run(".", *prune, *list, os.Stdout))
}

// run loads the module at root one time, runs each check on it, and returns the exit code.
func run(root string, prune bool, list bool, out io.Writer) int {
	module, err := loader.LoadModule(root)
	if err != nil {
		gate.Say(out, "check:typed FAIL %v\n", err)
		return 1
	}
	return max(
		exported.Check(module, "exported-baseline.json", prune, list, out),
		floatverb.Check(module, "floatverb-baseline.json", prune, out),
		nilfunc.Check(module, "nilfunc-baseline.json", prune, out),
		oneimpl.Check(module, "oneimpl-baseline.json", prune, out),
		sumswitch.Check(module, "sumswitch-baseline.json", prune, out),
		unitctx.Check(module, out),
	)
}
