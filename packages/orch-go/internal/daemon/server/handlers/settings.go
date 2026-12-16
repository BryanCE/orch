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

	"github.com/BryanCE/orch/packages/orch-go/internal/assets"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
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
	if !governance.ActorIsOperator.Set || !governance.ActorIsOperator.Value {
		return fmt.Errorf("only the human reads or writes %s's settings: run orch settings --host %s in your own terminal.", host, host)
	}
	return nil
}

// readable reports whether the global file loads, so a project file's path can be read from it.
func readable(global types.SettingsManager) bool {
	_, err := global.Current()
	return err == nil
}

// editTarget is the manager an edit goes through: the global file's for no project, else project's file.
func editTarget(state *server.DaemonState, project orchd.Optional[string]) (types.SettingsManager, error) {
	handler := state.Services.SettingsHandler
	if !project.Set {
		return handler.EditGlobal(), nil
	}
	target, err := handler.EditProject(project.Value)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, fmt.Errorf("%s is the directory that holds %s, so it has no local file. Drop --local.", project.Value, state.Services.Settings.File())
	}
	return target, nil
}

// ReadSettings answers the text of the global file and of a project's file, here or on a linked host.
func ReadSettings(ctx context.Context, state *server.DaemonState, params wire.SettingsReadParams, request types.RpcRequestContext) (wire.SettingsReadResult, error) {
	if params.Host != "" {
		if err := requireOperatorForHost(governanceOfSettingsRead(params), params.Host); err != nil {
			return wire.SettingsReadResult{}, err
		}
		forwarded := wire.SettingsReadParams{}
		if params.Project != "" {
			forwarded.Project = params.Project
		}
		answer, err := forwardTo(ctx, state, request, params.Host, wire.SettingsReadCall(forwarded))
		if err != nil {
			return wire.SettingsReadResult{}, err
		}
		answer.Host = orchd.Some(params.Host)
		return answer, nil
	}
	handler := state.Services.SettingsHandler
	global := handler.EditGlobal()
	// A malformed global file names no project file: the client meets that file's error itself,
	// in the editor's repair screen or in the refusal a read gives.
	var project types.SettingsManager
	if params.Project != "" && readable(global) {
		manager, err := handler.EditProject(params.Project)
		if err != nil {
			return wire.SettingsReadResult{}, err
		}
		project = manager
	}
	result := wire.SettingsReadResult{}
	result.Global.File = string(global.File())
	globalText, err := global.Text()
	if err != nil {
		return wire.SettingsReadResult{}, err
	}
	result.Global.Text = globalText
	if project != nil && params.Project != "" {
		projectText, err := project.Text()
		if err != nil {
			return wire.SettingsReadResult{}, err
		}
		result.Project = &struct {
			Directory string                 `json:"directory"`
			File      string                 `json:"file"`
			Text      orchd.Optional[string] `json:"text"`
		}{Directory: params.Project, File: string(project.File()), Text: projectText}
	}
	return result, nil
}

// ruleOnAgent refuses an agent a key it may not write, or the global file while it works in a project.
func ruleOnAgent(ctx context.Context, state *server.DaemonState, governance orchd.Governance, project orchd.Optional[string], keys []string) error {
	var directory orchd.Optional[string]
	if governance.Actor != "" {
		found, err := server.AgentProjectDirectory(ctx, state, types.AgentId(governance.Actor))
		if err != nil {
			return err
		}
		directory = found
	}
	scope := project
	if directory.Set {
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
	inProject := directory.Set && view.File.Set
	if !project.Set && inProject {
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
func ruleOnWrite(ctx context.Context, state *server.DaemonState, governance orchd.Governance, project orchd.Optional[string], request types.RpcRequestContext, keys []string) error {
	if request.Peer.Set {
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
	if governance.ActorIsOperator.Set && governance.ActorIsOperator.Value {
		return nil
	}
	return ruleOnAgent(ctx, state, governance, project, keys)
}

// InstallSkillsOn installs the packaged skills on this host or on a linked one.
func InstallSkillsOn(ctx context.Context, state *server.DaemonState, params wire.SkillsInstallParams, request types.RpcRequestContext) (wire.SkillsInstallResult, error) {
	if params.Host.Set {
		if err := requireOperatorForHost(governanceOfSkillsInstall(params), params.Host.Value); err != nil {
			return wire.SkillsInstallResult{}, err
		}
		answer, err := forwardTo(ctx, state, request, params.Host.Value, wire.SkillsInstallCall(wire.SkillsInstallParams{Store: params.Store, Link: params.Link}))
		if err != nil {
			return wire.SkillsInstallResult{}, err
		}
		answer.Host = params.Host
		return answer, nil
	}
	placements, err := setup.InstallSkills(os.Getenv, setup.SkillRoots{Store: params.Store, Link: params.Link}, assets.Files)
	if err != nil {
		return wire.SkillsInstallResult{}, err
	}
	placed := []string{}
	for _, placement := range placements {
		placed = append(placed, setup.DescribeSkillPlacement(placement))
	}
	return wire.SkillsInstallResult{Placed: placed}, nil
}

// ChangePromptEntriesOn lists or changes the appended system prompt entries, here or on a linked host.
func ChangePromptEntriesOn(ctx context.Context, state *server.DaemonState, params wire.PromptEntriesParams, request types.RpcRequestContext) (wire.PromptEntriesResult, error) {
	if params.Host.Set {
		return forwardPromptEntries(ctx, state, params, request)
	}
	target, err := editTarget(state, params.Project)
	if err != nil {
		return wire.PromptEntriesResult{}, err
	}
	kind, err := params.Change.Kind()
	if err != nil {
		return wire.PromptEntriesResult{}, err
	}
	if kind != orchd.PromptChangeKindList {
		if err := ruleOnWrite(ctx, state, governanceOfPromptEntries(params), params.Project, request, []string{settings.APPEND_SYSTEM_KEY}); err != nil {
			return wire.PromptEntriesResult{}, err
		}
	}
	listed, err := applyPromptChange(ctx, state, target, params.Change, kind)
	if err != nil {
		return wire.PromptEntriesResult{}, err
	}
	if kind != orchd.PromptChangeKindList {
		if _, err := SyncHarnessFiles(ctx, state); err != nil {
			return wire.PromptEntriesResult{}, err
		}
	}
	return promptEntriesResultOf(listed), nil
}

// forwardPromptEntries sends a prompt entries change to the linked host it names.
func forwardPromptEntries(ctx context.Context, state *server.DaemonState, params wire.PromptEntriesParams, request types.RpcRequestContext) (wire.PromptEntriesResult, error) {
	if err := requireOperatorForHost(governanceOfPromptEntries(params), params.Host.Value); err != nil {
		return wire.PromptEntriesResult{}, err
	}
	answer, err := forwardTo(ctx, state, request, params.Host.Value, wire.PromptEntriesCall(wire.PromptEntriesParams{Project: params.Project, Change: params.Change}))
	if err != nil {
		return wire.PromptEntriesResult{}, err
	}
	answer.Host = params.Host
	return answer, nil
}

// applyPromptChange applies one prompt entries change to target and lists the entries after it.
func applyPromptChange(ctx context.Context, state *server.DaemonState, target types.SettingsManager, change orchd.PromptChange, kind orchd.PromptChangeKind) (settings.PromptEntries, error) {
	switch kind {
	case orchd.PromptChangeKindList:
		return settings.PromptEntriesFor(state.Registry, target)
	case orchd.PromptChangeKindAdd:
		variant, err := change.AsAdd()
		if err != nil {
			return settings.PromptEntries{}, err
		}
		entry := settings.PromptEntryFromText(variant.Entry)
		if entry == nil {
			return settings.PromptEntries{}, errors.New("add needs the text of an entry")
		}
		return settings.AddPromptEntry(state.Registry, target, *entry)
	case orchd.PromptChangeKindRemove:
		variant, err := change.AsRemove()
		if err != nil {
			return settings.PromptEntries{}, err
		}
		return settings.RemovePromptEntry(state.Registry, target, int(variant.Position))
	case orchd.PromptChangeKindClear:
		return settings.ClearPromptEntries(state.Registry, ctx, target)
	case orchd.PromptChangeKindSet:
		return setAppendSystemPrompt(ctx, state, target, change)
	}
	return settings.PromptEntries{}, nil
}

// setAppendSystemPrompt replaces the appended system prompt with a set change's value and lists the
// entries after it.
func setAppendSystemPrompt(ctx context.Context, state *server.DaemonState, target types.SettingsManager, change orchd.PromptChange) (settings.PromptEntries, error) {
	variant, err := change.AsSet()
	if err != nil {
		return settings.PromptEntries{}, err
	}
	base := filepath.Dir(string(target.File()))
	if variant.Base.Set {
		base = variant.Base.Value
	}
	if err := settings.WriteAppendSystemPromptFrom(state.Registry, ctx, target, variant.Value, base, os.Getenv); err != nil {
		return settings.PromptEntries{}, err
	}
	return settings.PromptEntriesFor(state.Registry, target)
}

// promptEntriesResultOf is the wire answer for listed prompt entries.
func promptEntriesResultOf(listed settings.PromptEntries) wire.PromptEntriesResult {
	result := wire.PromptEntriesResult{}
	result.File.Kind = orchd.PromptEntriesResultFileKind(listed.File.PromptFileKind())
	result.File.Path = string(listed.File.PromptFilePath())
	result.Entries = make([]string, 0, len(listed.Entries))
	for _, entry := range listed.Entries {
		result.Entries = append(result.Entries, string(entry))
	}
	return result
}

// WriteSettings rules on a client's edit and applies the keys that changed to the file as it is now.
func WriteSettings(ctx context.Context, state *server.DaemonState, params wire.SettingsWriteParams, request types.RpcRequestContext) (wire.SettingsWriteResult, error) {
	if params.Host.Set {
		if err := requireOperatorForHost(governanceOfSettingsWrite(params), params.Host.Value); err != nil {
			return wire.SettingsWriteResult{}, err
		}
		answer, err := forwardTo(ctx, state, request, params.Host.Value, wire.SettingsWriteCall(wire.SettingsWriteParams{Project: params.Project, Base: params.Base, Next: params.Next}))
		if err != nil {
			return wire.SettingsWriteResult{}, err
		}
		answer.Host = params.Host
		return answer, nil
	}
	target, err := editTarget(state, params.Project)
	if err != nil {
		return wire.SettingsWriteResult{}, err
	}
	edits, err := settings.SettingsEdits(string(target.File()), params.Base, params.Next)
	if err != nil {
		return wire.SettingsWriteResult{}, err
	}
	if err := ruleOnWrite(ctx, state, governanceOfSettingsWrite(params), params.Project, request, settings.EditedKeys(state.Registry, edits)); err != nil {
		return wire.SettingsWriteResult{}, err
	}
	if err := settings.ApplySettingsRepairs(state.Registry, ctx, target, edits); err != nil {
		return wire.SettingsWriteResult{}, err
	}
	written, err := SyncHarnessFiles(ctx, state)
	if err != nil {
		return wire.SettingsWriteResult{}, err
	}
	current, err := target.Text()
	if err != nil {
		return wire.SettingsWriteResult{}, err
	}
	text := ""
	if current.Set {
		text = current.Value
	}
	return wire.SettingsWriteResult{File: string(target.File()), Text: text, Rewrote: written.Written}, nil
}
