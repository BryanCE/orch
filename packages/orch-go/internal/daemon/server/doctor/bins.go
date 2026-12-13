package doctor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/acp"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// BindingProbe asks one ACP binding who it is.
type BindingProbe interface {
	Probe(context.Context, any, int64) (BindingIdentity, error)
}

// BindingIdentity is the identity returned by an ACP binding.
type BindingIdentity struct {
	Name            *string
	Version         *string
	ProtocolVersion int64
}

// DoctorAdapter contains the adapter facts the binary checks consume.
type DoctorAdapter struct {
	ID      string
	Binding *BindingDefinition
	Server  ServerProbe
}

// BindingDefinition identifies an ACP binding and its probe role.
type BindingDefinition struct {
	Argv  []string
	Value any
}

// ServerProbe starts and asks an adapter server who it is.
type ServerProbe interface {
	Probe(context.Context, any) (BindingIdentity, error)
}

// SessionOpenContext is the opaque context passed to a server probe.
type SessionOpenContext any

// identityOfProbe is what a binding said about itself, as doctor reports it.
func identityOfProbe(probe acp.AcpAgentProbe) BindingIdentity {
	return BindingIdentity{Name: probe.Name, Version: probe.Version, ProtocolVersion: probe.ProtocolVersion}
}

// pipesBindingProbe starts a binding on pipes and asks it to initialize.
type pipesBindingProbe struct {
	pipes types.PipesProvider
}

// PipesBindingProbe is how doctor starts an ACP binding on these pipes to ask who it is.
func PipesBindingProbe(pipes types.PipesProvider) BindingProbe {
	return pipesBindingProbe{pipes: pipes}
}

// Probe starts the binding's ACP agent, asks it to initialize and kills it. It fails when no reply
// comes within timeoutMs. The binding is the adapter's ACP role.
func (p pipesBindingProbe) Probe(ctx context.Context, binding any, timeoutMs int64) (BindingIdentity, error) {
	role, ok := binding.(types.AcpRole)
	if !ok {
		return BindingIdentity{}, fmt.Errorf("a binding probe needs the adapter's ACP role")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return BindingIdentity{}, err
	}
	env := make(map[string]*string)
	for _, entry := range os.Environ() {
		if name, value, found := strings.Cut(entry, "="); found {
			value := value
			env[name] = &value
		}
	}
	for key, value := range role.Env(types.SpawnOpts{}) {
		value := value
		env[key] = &value
	}
	child := p.pipes.Spawn(types.PipesSpawn{Argv: role.Argv(types.SpawnOpts{}), Cwd: cwd, Env: util.DefinedEnv(env)})
	defer child.Kill()
	executable, err := os.Executable()
	if err != nil {
		return BindingIdentity{}, err
	}
	root, err := util.PackageRoot(executable)
	if err != nil {
		return BindingIdentity{}, err
	}
	info, err := util.PackageManifestAt(root)
	if err != nil {
		return BindingIdentity{}, err
	}
	probeCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()
	type answer struct {
		probe acp.AcpAgentProbe
		err   error
	}
	answered := make(chan answer, 1)
	go func() {
		probe, probeErr := acp.ProbeAcpAgent(probeCtx, acp.AcpStreams{Input: child.Input, Output: child.Output}, acp.AcpClientInfo{Name: info.Name, Version: info.Version})
		answered <- answer{probe: probe, err: probeErr}
	}()
	silent := fmt.Errorf("no ACP initialize reply within %d ms", timeoutMs)
	select {
	case result := <-answered:
		if result.err != nil {
			if probeCtx.Err() != nil && ctx.Err() == nil {
				return BindingIdentity{}, silent
			}
			return BindingIdentity{}, result.err
		}
		return identityOfProbe(result.probe), nil
	case <-probeCtx.Done():
		if ctx.Err() != nil {
			return BindingIdentity{}, ctx.Err()
		}
		return BindingIdentity{}, silent
	}
}

func bindingLine(command string, found *string, answer *bindingAnswer) types.CheckResult {
	id, label := "binding-"+command, command+" binding"
	if found == nil || *found == "" {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusWarn, Detail: command + " is not on PATH; other harness forms remain available"}
	}
	if answer == nil {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: command + " found at " + *found}
	}
	status := types.CheckStatusWarn
	if answer.answering {
		status = types.CheckStatusOk
	}
	return types.CheckResult{ID: id, Label: label, Status: status, Detail: command + " found at " + *found + "; " + answer.text}
}

type bindingAnswer struct {
	answering bool
	text      string
}

func bindingPrerequisites(adapters []DoctorAdapter) ([]struct {
	command string
	binding BindingDefinition
}, error) {
	seen := map[string]bool{}
	var result []struct {
		command string
		binding BindingDefinition
	}
	for _, adapter := range adapters {
		if adapter.Binding == nil {
			continue
		}
		if len(adapter.Binding.Argv) == 0 || adapter.Binding.Argv[0] == "" {
			return nil, fmt.Errorf("%s declares an empty binding argv", adapter.ID)
		}
		command := adapter.Binding.Argv[0]
		if !seen[command] {
			seen[command] = true
			result = append(result, struct {
				command string
				binding BindingDefinition
			}{command, *adapter.Binding})
		}
	}
	return result, nil
}

// CheckBindingPrerequisites reports optional ACP binding executables independently of their harnesses.
func CheckBindingPrerequisites(adapters []DoctorAdapter, lookup func(string) *string) ([]types.CheckResult, error) {
	bindings, err := bindingPrerequisites(adapters)
	if err != nil {
		return nil, err
	}
	results := make([]types.CheckResult, 0, len(bindings))
	for _, item := range bindings {
		results = append(results, bindingLine(item.command, lookup(item.command), nil))
	}
	return results, nil
}

// CheckBindingAnswers asks each found binding who it is and reports each independently.
func CheckBindingAnswers(ctx context.Context, adapters []DoctorAdapter, probe BindingProbe, timeoutMs int64, lookup func(string) *string) ([]types.CheckResult, error) {
	bindings, err := bindingPrerequisites(adapters)
	if err != nil {
		return nil, err
	}
	results := make([]types.CheckResult, len(bindings))
	var wait sync.WaitGroup
	for index, item := range bindings {
		wait.Add(1)
		go func() {
			defer wait.Done()
			found := lookup(item.command)
			if found == nil || *found == "" {
				results[index] = bindingLine(item.command, found, nil)
				return
			}
			identity, probeErr := probe.Probe(ctx, item.binding.Value, timeoutMs)
			answer := &bindingAnswer{answering: probeErr == nil}
			if probeErr != nil {
				answer.text = "not answering: " + probeErr.Error()
			} else {
				name, version := "an unnamed agent", "with no version"
				if identity.Name != nil {
					name = *identity.Name
				}
				if identity.Version != nil {
					version = *identity.Version
				}
				answer.text = "answers as " + name + " " + version + " on ACP protocol " + intString(identity.ProtocolVersion)
			}
			results[index] = bindingLine(item.command, found, answer)
		}()
	}
	wait.Wait()
	return results, nil
}

// CheckServerAnswers asks each enabled adapter server who it is.
func CheckServerAnswers(ctx context.Context, adapters []DoctorAdapter, session any) []types.CheckResult {
	indices := make([]int, 0, len(adapters))
	for index, adapter := range adapters {
		if adapter.Server != nil {
			indices = append(indices, index)
		}
	}
	results := make([]types.CheckResult, len(indices))
	var wait sync.WaitGroup
	for resultIndex, adapterIndex := range indices {
		adapter := adapters[adapterIndex]
		wait.Add(1)
		go func() {
			defer wait.Done()
			id, label := "server-"+adapter.ID, adapter.ID+" server"
			identity, err := adapter.Server.Probe(ctx, session)
			if err != nil {
				results[resultIndex] = types.CheckResult{ID: id, Label: label, Status: types.CheckStatusFail, Detail: "orchd could not start " + adapter.ID + "'s server: " + err.Error()}
				return
			}
			name, version := "", ""
			if identity.Name != nil {
				name = *identity.Name
			}
			if identity.Version != nil {
				version = *identity.Version
			}
			results[resultIndex] = types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: name + " " + version + " serves its API to orchd"}
		}()
	}
	wait.Wait()
	return results
}

// BinaryStatus reports whether each named executable is on PATH.
func BinaryStatus(ids []string, lookup func(string) *string) types.BinaryStatus {
	status := make(types.BinaryStatus, len(ids))
	for _, id := range ids {
		status[id] = lookup(id) != nil
	}
	return status
}

// CheckBins reports whether every required executable is present.
func CheckBins(bins types.BinaryStatus, ids []string) types.CheckResult {
	missing := make([]string, 0)
	for _, id := range ids {
		if !bins[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		detail := "no adapters enabled"
		if len(ids) > 0 {
			verb := "are"
			if len(ids) == 1 {
				verb = "is"
			}
			detail = strings.Join(ids, " and ") + " " + verb + " on PATH"
		}
		return types.CheckResult{ID: "bins", Label: "Required binaries", Status: types.CheckStatusOk, Detail: detail}
	}
	verb := "are"
	if len(missing) == 1 {
		verb = "is"
	}
	return types.CheckResult{ID: "bins", Label: "Required binaries", Status: types.CheckStatusFail, Detail: strings.Join(missing, " and ") + " " + verb + " not on PATH"}
}

// CheckSingleInstall reports whether one orch install is on PATH.
func CheckSingleInstall(installs []string) types.CheckResult {
	if len(installs) <= 1 {
		detail := "orch is not on PATH"
		if len(installs) == 1 {
			detail = "orch is installed once, in " + installs[0]
		}
		return types.CheckResult{ID: "orch-install", Label: "One orch install", Status: types.CheckStatusOk, Detail: detail}
	}
	return types.CheckResult{ID: "orch-install", Label: "One orch install", Status: types.CheckStatusFail, Detail: "orch is installed " + intString(int64(len(installs))) + " times, in " + strings.Join(installs, ", ") + ". Remove every install but the one bun run build:orch:dev writes, with npm uninstall -g @bryance/orch on the system that holds it."}
}

// OrchInstalls finds the directories containing orch executables on PATH.
func OrchInstalls(paths []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(paths))
	for _, path := range paths {
		dir := filepath.Dir(path)
		if !seen[dir] {
			seen[dir] = true
			result = append(result, dir)
		}
	}
	return result
}

// BinaryPaths returns executable candidates in PATH order.
func BinaryPaths(name, pathValue string) []string {
	var result []string
	for _, dir := range filepath.SplitList(pathValue) {
		candidate := filepath.Join(dir, name)
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() && (info.Mode().Perm()&0o111 != 0) {
			result = append(result, candidate)
		}
	}
	return result
}

func intString(value int64) string { return strconv.FormatInt(value, 10) }
