package doctor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/acp"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// bindingProbe asks one ACP binding who it is.
type bindingProbe interface {
	Probe(context.Context, types.AcpRole, int64) (bindingIdentity, error)
}

// bindingIdentity is the identity returned by an ACP binding.
type bindingIdentity struct {
	Name            orchd.Optional[string]
	Version         orchd.Optional[string]
	ProtocolVersion int64
}

// doctorAdapter contains the adapter facts the binary checks consume.
type doctorAdapter struct {
	ID      types.AdapterId
	Binding *bindingDefinition
	Server  serverProbe
}

// bindingDefinition identifies an ACP binding and its probe role.
type bindingDefinition struct {
	Argv  []string
	Value types.AcpRole
}

// serverProbe starts and asks an adapter server who it is.
type serverProbe interface {
	Probe(context.Context, types.SessionOpenContext) (bindingIdentity, error)
}

// identityOfProbe is what a binding said about itself, as doctor reports it.
func identityOfProbe(probe acp.AcpAgentProbe) bindingIdentity {
	return bindingIdentity{Name: probe.Name, Version: probe.Version, ProtocolVersion: probe.ProtocolVersion}
}

// pipesBindingProbe starts a binding on pipes and asks it to initialize.
type pipesBindingProbe struct {
	pipes types.PipesProvider
}

// PipesBindingProbe is how doctor starts an ACP binding on these pipes to ask who it is.
func PipesBindingProbe(pipes types.PipesProvider) pipesBindingProbe {
	return pipesBindingProbe{pipes: pipes}
}

// Probe starts the binding's ACP agent, asks it to initialize and kills it. It fails when no reply
// comes within timeoutMs. The binding is the adapter's ACP role.
func (p pipesBindingProbe) Probe(ctx context.Context, role types.AcpRole, timeoutMs int64) (bindingIdentity, error) {
	probe, err := server.ProbeBinding(ctx, p.pipes, role, timeoutMs)
	if err != nil {
		return bindingIdentity{}, err
	}
	return identityOfProbe(probe), nil
}

func bindingLine(command string, found *string, answer *bindingAnswer) types.CheckResult {
	id, label := "binding-"+command, command+" binding"
	if found == nil || *found == "" {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: command + " is not on PATH; other harness forms remain available"}}
	}
	if answer == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: command + " found at " + *found}}
	}
	status := types.CheckStatusWarn
	if answer.answering {
		status = types.CheckStatusOk
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: status, Detail: command + " found at " + *found + "; " + answer.text}}
}

type bindingAnswer struct {
	answering bool
	text      string
}

func bindingPrerequisites(adapters []doctorAdapter) ([]struct {
	command string
	binding bindingDefinition
}, error) {
	seen := map[string]bool{}
	var result []struct {
		command string
		binding bindingDefinition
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
				binding bindingDefinition
			}{command, *adapter.Binding})
		}
	}
	return result, nil
}

// CheckBindingPrerequisites reports optional ACP binding executables independently of their harnesses.
func CheckBindingPrerequisites(adapters []doctorAdapter, lookup func(string) *string) ([]types.CheckResult, error) {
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

// checkBindingAnswers asks each found binding who it is and reports each independently.
func checkBindingAnswers(ctx context.Context, adapters []doctorAdapter, probe bindingProbe, timeoutMs int64, lookup func(string) *string) ([]types.CheckResult, error) {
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
				if identity.Name.Set {
					name = identity.Name.Value
				}
				if identity.Version.Set {
					version = identity.Version.Value
				}
				answer.text = "answers as " + name + " " + version + " on ACP protocol " + intString(identity.ProtocolVersion)
			}
			results[index] = bindingLine(item.command, found, answer)
		}()
	}
	wait.Wait()
	return results, nil
}

// checkServerAnswers asks each enabled adapter server who it is.
func checkServerAnswers(ctx context.Context, adapters []doctorAdapter, session types.SessionOpenContext) []types.CheckResult {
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
			id, label := "server-"+string(adapter.ID), string(adapter.ID)+" server"
			identity, err := adapter.Server.Probe(ctx, session)
			if err != nil {
				results[resultIndex] = types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: "orchd could not start " + string(adapter.ID) + "'s server: " + err.Error()}}
				return
			}
			name, version := "", ""
			if identity.Name.Set {
				name = identity.Name.Value
			}
			if identity.Version.Set {
				version = identity.Version.Value
			}
			results[resultIndex] = types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: name + " " + version + " serves its API to orchd"}}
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

// checkBins reports whether every required executable is present.
func checkBins(bins types.BinaryStatus, ids []string) types.CheckResult {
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
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "bins", Label: "Required binaries", Status: types.CheckStatusOk, Detail: detail}}
	}
	verb := "are"
	if len(missing) == 1 {
		verb = "is"
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "bins", Label: "Required binaries", Status: types.CheckStatusFail, Detail: strings.Join(missing, " and ") + " " + verb + " not on PATH"}}
}

// checkSingleInstall reports whether one orch install is on PATH.
func checkSingleInstall(installs []string) types.CheckResult {
	if len(installs) <= 1 {
		detail := "orch is not on PATH"
		if len(installs) == 1 {
			detail = "orch is installed once, in " + installs[0]
		}
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orch-install", Label: "One orch install", Status: types.CheckStatusOk, Detail: detail}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orch-install", Label: "One orch install", Status: types.CheckStatusFail, Detail: "orch is installed " + intString(int64(len(installs))) + " times, in " + strings.Join(installs, ", ") + ". Remove every install but the one bun run build:orch:dev writes, with npm uninstall -g @bryance/orch on the system that holds it."}}
}

// orchInstalls finds the directories containing orch executables on PATH.
func orchInstalls(paths []string) []string {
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

// binaryPaths returns executable candidates in PATH order.
func binaryPaths(name, pathValue string) []string {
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
