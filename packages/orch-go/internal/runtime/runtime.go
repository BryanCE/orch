// Package runtime builds commands for the declared JavaScript runtime.
package runtime

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

var denoFullAccess = []string{"run", "-A"}

// RunningRuntime returns the runtime THIS process runs under, from its own version table: a process cannot be wrong about its interpreter.
func RunningRuntime(versions map[string]string) orchd.OrchRuntime {
	if versions["bun"] != "" {
		return orchd.Bun
	}
	if versions["deno"] != "" {
		return orchd.Deno
	}
	return orchd.Node
}

// ShebangInterpreter returns what follows #!/usr/bin/env in an entrypoint that runs under runtime.
func ShebangInterpreter(runtime orchd.OrchRuntime) string {
	if runtime == orchd.Deno {
		return strings.Join(append([]string{"-S", "deno"}, denoFullAccess...), " ")
	}
	return string(runtime)
}

// EntrypointArgs returns the args that run an orch entrypoint under runtime, after the runtime's own binary.
func EntrypointArgs(runtime orchd.OrchRuntime, script string, args []string) []string {
	if runtime == orchd.Deno {
		return append(append(append([]string{}, denoFullAccess...), script), args...)
	}
	return append([]string{script}, args...)
}

// RuntimeArgv returns the argv that executes a plain ESM JS file under one runtime.
func RuntimeArgv(getenv func(string) string, runtime orchd.OrchRuntime, script string, args []string, scope types.ShimScope) []string {
	bin := util.BinaryPath(getenv, string(runtime), string(host.HostOsCurrent()))
	if bin == "" {
		bin = string(runtime)
	}
	if runtime != orchd.Deno {
		return append([]string{bin, script}, args...)
	}
	readable := []string{string(scope.OrchDir), script}
	readable = append(readable, scope.ReadOnly...)
	argv := []string{
		bin,
		"run",
		"--allow-env=" + strings.Join(session.ShimEnvVars, ","),
		"--allow-sys=homedir",
		"--allow-read=" + strings.Join(readable, ","),
		"--allow-write=" + string(scope.OrchDir),
		script,
	}
	return append(argv, args...)
}
