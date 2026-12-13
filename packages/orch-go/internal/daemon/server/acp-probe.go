package server

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/acp"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// acpProbeHooks are the process facts a probe reads. Tests replace them; production uses the process's own.
type acpProbeHooks struct {
	// environ lists the environment as KEY=value entries.
	environ func() []string
	// getwd answers the working directory.
	getwd func() (string, error)
	// manifest answers the installed package's name and version.
	manifest func() (util.PackageManifest, error)
}

// processProbeHooks are the hooks of the running process.
func processProbeHooks() acpProbeHooks {
	return acpProbeHooks{environ: os.Environ, getwd: os.Getwd, manifest: installedPackageManifest}
}

// installedPackageManifest reads the manifest of the orch package this process runs from.
func installedPackageManifest() (util.PackageManifest, error) {
	executable, err := os.Executable()
	if err != nil {
		return util.PackageManifest{}, err
	}
	root, err := util.PackageRoot(executable)
	if err != nil {
		return util.PackageManifest{}, err
	}
	return util.PackageManifestAt(root)
}

// environMap is the KEY=value entries of an environment as a map. A later entry wins.
func environMap(environ []string) map[string]*string {
	out := make(map[string]*string, len(environ))
	for _, entry := range environ {
		for i := 0; i < len(entry); i++ {
			if entry[i] == '=' {
				value := entry[i+1:]
				out[entry[:i]] = &value
				break
			}
		}
	}
	return out
}

// ProbeBinding starts the binding's ACP agent, asks it to initialize and kills it. It fails when no
// reply comes within timeoutMs.
func ProbeBinding(ctx context.Context, pipes types.PipesProvider, role types.AcpRole, timeoutMs int64) (acp.AcpAgentProbe, error) {
	return probeBinding(ctx, pipes, role, timeoutMs, processProbeHooks())
}

func probeBinding(ctx context.Context, pipes types.PipesProvider, role types.AcpRole, timeoutMs int64, hooks acpProbeHooks) (acp.AcpAgentProbe, error) {
	cwd, err := hooks.getwd()
	if err != nil {
		return acp.AcpAgentProbe{}, err
	}
	env := environMap(hooks.environ())
	for key, value := range role.Env(types.SpawnOpts{}) {
		value := value
		env[key] = &value
	}
	child := pipes.Spawn(types.PipesSpawn{Argv: role.Argv(types.SpawnOpts{}), Cwd: cwd, Env: util.DefinedEnv(env)})
	defer child.Kill()
	info, err := hooks.manifest()
	if err != nil {
		return acp.AcpAgentProbe{}, err
	}
	probeCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()
	streams := acp.AcpStreams{Input: child.Input, Output: child.Output}
	type answer struct {
		probe acp.AcpAgentProbe
		err   error
	}
	answered := make(chan answer, 1)
	go func() {
		probe, err := acp.ProbeAcpAgent(probeCtx, streams, acp.AcpClientInfo{Name: info.Name, Version: info.Version})
		answered <- answer{probe: probe, err: err}
	}()
	select {
	case result := <-answered:
		if result.err != nil && probeCtx.Err() != nil && ctx.Err() == nil {
			return acp.AcpAgentProbe{}, fmt.Errorf("no ACP initialize reply within %d ms", timeoutMs)
		}
		return result.probe, result.err
	case <-probeCtx.Done():
		if ctx.Err() != nil {
			return acp.AcpAgentProbe{}, ctx.Err()
		}
		return acp.AcpAgentProbe{}, fmt.Errorf("no ACP initialize reply within %d ms", timeoutMs)
	}
}
