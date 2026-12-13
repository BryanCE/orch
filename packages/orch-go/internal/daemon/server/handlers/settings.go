// orchd reads and writes settings for every client, here or on a linked host. A client sends the
// text it read and the text it made; orchd takes the keys that changed, rules on them, and applies
// them to the file as it is now. A write names a host: this orchd forwards it there, ruled on here.
package handlers

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func governanceOfSettingsRead(params wire.SettingsReadParams) orchd.Governance {
	return orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
}

func governanceOfSettingsWrite(params wire.SettingsWriteParams) orchd.Governance {
	return orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
}

func governanceOfSkillsInstall(params wire.SkillsInstallParams) orchd.Governance {
	return orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
}

func governanceOfPromptEntries(params wire.PromptEntriesParams) orchd.Governance {
	return orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
}

// requireOperatorForHost refuses anyone but the human: a linked host's settings are the human's to
// read and write, from their own terminal.
func requireOperatorForHost(governance orchd.Governance, host string) error {
	if governance.ActorIsOperator == nil || !*governance.ActorIsOperator {
		return fmt.Errorf("only the human reads or writes %s's settings: run orch settings --host %s in your own terminal.", host, host)
	}
	return nil
}

// readable reports whether the install file loads, so a project file's path can be read from it.
func readable(install types.SettingsManager) bool {
	_, err := install.Current()
	return err == nil
}

// projectManager is the project manager for `directory`, or nil where that directory holds the
// install file.
func projectManager(install types.SettingsManager, directory string) (types.SettingsManager, error) {
	path, err := settings.ProjectFilePath(directory, install)
	if err != nil {
		return nil, err
	}
	if path == nil {
		return nil, nil
	}
	return settings.ProjectSettingsManager(directory, install)
}

// textOrNil is a manager's text for the wire: a file that does not exist reads as null.
func textOrNil(manager types.SettingsManager) *string {
	return manager.Text()
}

// ReadSettings answers the text of the install file and of a project's file, here or on a linked host.
func ReadSettings(ctx context.Context, state *server.DaemonState, params wire.SettingsReadParams, request types.RpcRequestContext) (wire.SettingsReadResult, error) {
	if params.Host != nil {
		if err := RefuseChained(request, *params.Host); err != nil {
			return wire.SettingsReadResult{}, err
		}
		if err := requireOperatorForHost(governanceOfSettingsRead(params), *params.Host); err != nil {
			return wire.SettingsReadResult{}, err
		}
		hostLink, err := state.Hosts.Link(*params.Host)
		if err != nil {
			return wire.SettingsReadResult{}, err
		}
		forwarded := wire.SettingsReadParams{}
		if params.Project != nil {
			forwarded.Project = params.Project
		}
		answer, err := link.Call[wire.SettingsReadResult](ctx, hostLink, "settings-read", forwarded, 0)
		if err != nil {
			return wire.SettingsReadResult{}, err
		}
		answer.Host = params.Host
		return answer, nil
	}
	install := settings.FileSettingsManager(state.Directory)
	// A malformed install file names no project file: the client meets that file's error itself,
	// in the editor's repair screen or in the refusal a read gives.
	var project types.SettingsManager
	if params.Project != nil && readable(install) {
		manager, err := projectManager(install, *params.Project)
		if err != nil {
			return wire.SettingsReadResult{}, err
		}
		project = manager
	}
	result := wire.SettingsReadResult{Host: nil}
	result.Install.File = string(install.File())
	result.Install.Text = textOrNil(install)
	if project != nil && params.Project != nil {
		result.Project = &struct {
			Directory string  `json:"directory"`
			File      string  `json:"file"`
			Text      *string `json:"text"`
		}{Directory: *params.Project, File: string(project.File()), Text: textOrNil(project)}
	}
	return result, nil
}

// ruleOnAgent refuses an agent a key it may not write, or the global file while it works in a project.
func ruleOnAgent(ctx context.Context, state *server.DaemonState, governance orchd.Governance, project *string, keys []string) error {
	var directory *string
	if governance.Actor != nil {
		found, err := server.AgentProjectDirectory(ctx, state, *governance.Actor)
		if err != nil {
			return err
		}
		directory = found
	}
	scope := project
	if directory != nil {
		scope = directory
	}
	view, err := state.Services.SettingsFor(scope)
	if err != nil {
		return err
	}
	input := policy.AgentSettingsInput{Agents: policy.AgentSettings{WritableSettings: view.Settings.Agents.WritableSettings}}
	for _, key := range keys {
		if !policy.AgentMayWriteSetting(input, key) {
			return errors.New(policy.AgentSettingRefusal(input, key))
		}
	}
	inProject := false
	if directory != nil {
		path, err := settings.ProjectFilePath(*directory, settings.FileSettingsManager(state.Directory))
		if err != nil {
			return err
		}
		inProject = path != nil
	}
	if project == nil && inProject {
		key := "<key>"
		if len(keys) > 0 {
			key = keys[0]
		}
		return fmt.Errorf("Without --local, orch settings writes the global file every project inherits, and that file is the user's. An agent writes its own project's file: orch settings %s <value> --local. Or ask the user to run: orch settings %s <value>", key, key)
	}
	return nil
}

// ruleOnWrite rules on who may make this write: the human here, a linked host's orchd that ruled
// on it there, or an agent within what `agents.writable_settings` allows.
func ruleOnWrite(ctx context.Context, state *server.DaemonState, governance orchd.Governance, project *string, request types.RpcRequestContext, keys []string) error {
	if request.Peer != nil {
		guarded := []string{}
		for _, key := range keys {
			if strings.HasPrefix(key, "grants.") || key == "grants" {
				guarded = append(guarded, key)
			}
		}
		if len(guarded) > 0 {
			return fmt.Errorf("%s changes how this host approves grants, which takes its signer's signature here: run orch settings on this host itself.", strings.Join(guarded, ", "))
		}
		return nil
	}
	if governance.ActorIsOperator != nil && *governance.ActorIsOperator {
		return nil
	}
	return ruleOnAgent(ctx, state, governance, project, keys)
}

// InstallSkillsOn installs the packaged skills on this host or on a linked one.
func InstallSkillsOn(ctx context.Context, state *server.DaemonState, params wire.SkillsInstallParams, request types.RpcRequestContext) (wire.SkillsInstallResult, error) {
	if params.Host != nil {
		if err := RefuseChained(request, *params.Host); err != nil {
			return wire.SkillsInstallResult{}, err
		}
		if err := requireOperatorForHost(governanceOfSkillsInstall(params), *params.Host); err != nil {
			return wire.SkillsInstallResult{}, err
		}
		hostLink, err := state.Hosts.Link(*params.Host)
		if err != nil {
			return wire.SkillsInstallResult{}, err
		}
		answer, err := link.Call[wire.SkillsInstallResult](ctx, hostLink, "skills-install", wire.SkillsInstallParams{Host: nil, Store: params.Store, Link: params.Link}, 0)
		if err != nil {
			return wire.SkillsInstallResult{}, err
		}
		answer.Host = params.Host
		return answer, nil
	}
	placements, err := setup.InstallSkills(os.Getenv, setup.SkillRoots{Store: params.Store, Link: params.Link}, state.PackageRoot())
	if err != nil {
		return wire.SkillsInstallResult{}, err
	}
	placed := []string{}
	for _, placement := range placements {
		placed = append(placed, setup.DescribeSkillPlacement(placement))
	}
	return wire.SkillsInstallResult{Host: nil, Placed: placed}, nil
}

// ChangePromptEntriesOn lists or changes the appended system prompt entries, here or on a linked host.
func ChangePromptEntriesOn(ctx context.Context, state *server.DaemonState, params wire.PromptEntriesParams, request types.RpcRequestContext) (wire.PromptEntriesResult, error) {
	if params.Host != nil {
		if err := RefuseChained(request, *params.Host); err != nil {
			return wire.PromptEntriesResult{}, err
		}
		if err := requireOperatorForHost(governanceOfPromptEntries(params), *params.Host); err != nil {
			return wire.PromptEntriesResult{}, err
		}
		hostLink, err := state.Hosts.Link(*params.Host)
		if err != nil {
			return wire.PromptEntriesResult{}, err
		}
		answer, err := link.Call[wire.PromptEntriesResult](ctx, hostLink, "prompt-entries", wire.PromptEntriesParams{Host: nil, Project: params.Project, Change: params.Change}, 0)
		if err != nil {
			return wire.PromptEntriesResult{}, err
		}
		answer.Host = params.Host
		return answer, nil
	}
	install := settings.FileSettingsManager(state.Directory)
	var target types.SettingsManager = install
	if params.Project != nil {
		manager, err := projectManager(install, *params.Project)
		if err != nil {
			return wire.PromptEntriesResult{}, err
		}
		target = manager
	}
	if target == nil {
		project := ""
		if params.Project != nil {
			project = *params.Project
		}
		return wire.PromptEntriesResult{}, fmt.Errorf("%s is the directory that holds %s, so it has no local file. Drop --local.", project, install.File())
	}
	change := params.Change
	kind, err := change.Kind()
	if err != nil {
		return wire.PromptEntriesResult{}, err
	}
	if kind != orchd.PromptChangeKindList {
		if err := ruleOnWrite(ctx, state, governanceOfPromptEntries(params), params.Project, request, []string{settings.APPEND_SYSTEM_KEY}); err != nil {
			return wire.PromptEntriesResult{}, err
		}
	}
	var listed settings.PromptEntries
	var changeErr error
	switch kind {
	case orchd.PromptChangeKindList:
		listed, changeErr = settings.PromptEntriesFor(target)
	case orchd.PromptChangeKindAdd:
		variant, err := change.AsAdd()
		if err != nil {
			return wire.PromptEntriesResult{}, err
		}
		entry := settings.PromptEntryFromText(variant.Entry)
		if entry == nil {
			return wire.PromptEntriesResult{}, errors.New("add needs the text of an entry")
		}
		listed, changeErr = settings.AddPromptEntry(target, *entry)
	case orchd.PromptChangeKindRemove:
		variant, err := change.AsRemove()
		if err != nil {
			return wire.PromptEntriesResult{}, err
		}
		listed, changeErr = settings.RemovePromptEntry(target, int(variant.Position))
	case orchd.PromptChangeKindClear:
		listed, changeErr = settings.ClearPromptEntries(ctx, target)
	case orchd.PromptChangeKindSet:
		variant, err := change.AsSet()
		if err != nil {
			return wire.PromptEntriesResult{}, err
		}
		base := filepath.Dir(string(target.File()))
		if variant.Base != nil {
			base = *variant.Base
		}
		changeErr = settings.WriteAppendSystemPromptFrom(ctx, target, variant.Value, base, os.Getenv)
		if changeErr == nil {
			listed, changeErr = settings.PromptEntriesFor(target)
		}
	}
	if changeErr != nil {
		return wire.PromptEntriesResult{}, changeErr
	}
	if kind != orchd.PromptChangeKindList {
		if _, err := SyncHarnessFiles(ctx, state); err != nil {
			return wire.PromptEntriesResult{}, err
		}
	}
	result := wire.PromptEntriesResult{Host: nil}
	result.File.Kind = orchd.PromptEntriesResultFileKind(listed.File.PromptFileKind())
	result.File.Path = string(listed.File.PromptFilePath())
	result.Entries = make([]string, 0, len(listed.Entries))
	for _, entry := range listed.Entries {
		result.Entries = append(result.Entries, string(entry))
	}
	return result, nil
}

// WriteSettings rules on a client's edit and applies the keys that changed to the file as it is now.
func WriteSettings(ctx context.Context, state *server.DaemonState, params wire.SettingsWriteParams, request types.RpcRequestContext) (wire.SettingsWriteResult, error) {
	if params.Host != nil {
		if err := RefuseChained(request, *params.Host); err != nil {
			return wire.SettingsWriteResult{}, err
		}
		if err := requireOperatorForHost(governanceOfSettingsWrite(params), *params.Host); err != nil {
			return wire.SettingsWriteResult{}, err
		}
		hostLink, err := state.Hosts.Link(*params.Host)
		if err != nil {
			return wire.SettingsWriteResult{}, err
		}
		answer, err := link.Call[wire.SettingsWriteResult](ctx, hostLink, "settings-write", wire.SettingsWriteParams{Host: nil, Project: params.Project, Base: params.Base, Next: params.Next}, 0)
		if err != nil {
			return wire.SettingsWriteResult{}, err
		}
		answer.Host = params.Host
		return answer, nil
	}
	install := settings.FileSettingsManager(state.Directory)
	var target types.SettingsManager = install
	if params.Project != nil {
		manager, err := projectManager(install, *params.Project)
		if err != nil {
			return wire.SettingsWriteResult{}, err
		}
		target = manager
	}
	if target == nil {
		project := ""
		if params.Project != nil {
			project = *params.Project
		}
		return wire.SettingsWriteResult{}, fmt.Errorf("%s is the directory that holds %s, so it has no local file. Drop --local.", project, install.File())
	}
	edits, err := settings.SettingsEdits(string(target.File()), params.Base, params.Next)
	if err != nil {
		return wire.SettingsWriteResult{}, err
	}
	if err := ruleOnWrite(ctx, state, governanceOfSettingsWrite(params), params.Project, request, settings.EditedKeys(edits)); err != nil {
		return wire.SettingsWriteResult{}, err
	}
	if err := settings.ApplySettingsRepairs(ctx, target, edits); err != nil {
		return wire.SettingsWriteResult{}, err
	}
	written, err := SyncHarnessFiles(ctx, state)
	if err != nil {
		return wire.SettingsWriteResult{}, err
	}
	text := ""
	if current := target.Text(); current != nil {
		text = *current
	}
	return wire.SettingsWriteResult{Host: nil, File: string(target.File()), Text: text, Rewrote: written.Written}, nil
}
