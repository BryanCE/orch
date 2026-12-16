// Package workerprompt composes instructions for workers.
package workerprompt

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const contextReferencesLead = "Context for this task lives at the paths below. Open a path only when the task needs it; do not read them all up front."

// workerHeaderLead is the sentence every worker header opens with.
const workerHeaderLead = "[orch worker] You work for a lead orch. Keep working to the end of the task; every question goes to the orch, not to a person."

// placeContext is the cwd and worktree branch a worker header names; a worker with no place names neither.
type placeContext struct {
	Cwd            string `json:"cwd,omitempty"`
	WorktreeBranch string `json:"worktreeBranch,omitempty"`
}

// WorkerPlaceContext returns the cwd and worktree branch for a worker header.
func WorkerPlaceContext(place *placement.WorkerPlace) placeContext {
	if place == nil {
		return placeContext{}
	}
	context := placeContext{Cwd: place.Environment.Cwd}
	if place.Environment.Branch.Set {
		context.WorktreeBranch = place.Environment.Branch.Value
	}
	return context
}

// WorkerRules returns the rules this machine puts in every worker header, whoever launched the worker.
func WorkerRules(settings types.OrchSettings) types.WorkerRules {
	peer := settings.Fleet.WorkerPeerTools
	gated := append([]string{}, settings.GatedCommands...)
	verify := append([]string{}, settings.Workers.VerifyCommands...)
	return types.WorkerRules{GatedCommands: gated, VerifyCommands: verify, WorkerPeerTools: orchd.Some(peer)}
}

func readOnlyClause(readOnly types.ReadOnly) string {
	clause := " You are read-only: you have the tools that read files, and no shell."
	if !readOnly.Out.Set {
		return clause + " You change no file. Your final reply is your result."
	}
	return clause + " You write files only inside " + readOnly.Out.Value + "."
}

func verifyCommandsClause(getenv func(string) string, commands []string, cwd string) string {
	if len(commands) == 0 {
		return " Run the tests and typechecks this repository already has."
	}
	if cwd != "" {
		var distro *string
		if value := getenv("WSL_DISTRO_NAME"); value != "" {
			distro = &value
		}
		mapped := make([]string, len(commands))
		for i, command := range commands {
			mapped[i] = policy.CommandIn(command, cwd, distro)
		}
		commands = mapped
	}
	clause := " Verify with, over only the files you edited: " + strings.Join(commands, ", ") + "."
	if cwd != "" {
		clause += " Work only inside " + cwd + "."
	}
	return clause
}

func worktreeClause(branch string) string {
	if branch == "" {
		return ""
	}
	return " You run in your own git worktree on branch " + branch + ". Commit your work to that branch before you report: review reads commits and nothing else."
}

func spawnClause(may bool) string {
	if may {
		return " You may `orch spawn`; your children may not."
	}
	return " Never spawn subagents."
}
func gatedClause(commands []string) string {
	if len(commands) == 0 {
		return ""
	}
	return " These commands need the human's approval: " + strings.Join(commands, ", ") + ". A run is refused with a request id; report that id to the orch and run the exact command again only once it is approved."
}
func appendedClause(entries []types.PromptEntry) string {
	if len(entries) == 0 {
		return ""
	}
	values := make([]string, len(entries))
	for i, e := range entries {
		values[i] = string(e)
	}
	return "\n" + strings.Join(values, "\n")
}
func echoes(extension *types.ExtensionRole) bool {
	if extension == nil || extension.Hooks == nil {
		return false
	}
	for _, report := range extension.Hooks.Reports {
		if report == types.HookReportPrompt {
			return true
		}
	}
	return false
}
func askClause(extension *types.ExtensionRole) string {
	if extension != nil && extension.Bridge != nil {
		for _, take := range extension.Bridge.Takes {
			if take == "answer" {
				if extension.Bridge.Asks == types.BridgeAskModeTool {
					return " For any decision you cannot make yourself, call orch_ask and wait for the orch. NEVER use ask-user/question tools."
				}
				return " For any decision you cannot make yourself, end your turn with the question as your last line, and the orch answers it as your next prompt. NEVER use ask-user/question tools."
			}
		}
	}
	if echoes(extension) {
		return " For any decision you cannot make yourself, end your turn with the question as your last line, and the orch answers it as your next prompt. NEVER use ask-user/question tools."
	}
	return ""
}

// buildSpawnerClause tells the worker how to end its turn, by whether its spawner can receive replies.
func buildSpawnerClause(extension *types.ExtensionRole, c types.WorkerHeaderContext) string {
	if extension != nil && extension.Bridge != nil && c.SpawnerRepliable.Set && c.SpawnerRepliable.Value {
		spawner := " End your turn with your final report as your last reply; orch delivers it to the orch."
		if extension.Bridge.Asks == types.BridgeAskModeTool && (c.MaySpawn || c.WorkerPeerTools.Set && c.WorkerPeerTools.Value) {
			spawner += " Use orch_send target \"spawner\" (or its name) only for a question, blocker, or finding the orch needs before the task ends. Never relay through siblings."
		}
		return spawner
	}
	if !c.SpawnerRepliable.Set || !c.SpawnerRepliable.Value {
		return " finish, write your result, END the turn - orch collects your final reply as your result; NEVER route a report through another agent."
	}
	return ""
}

func workerRulesHeader(getenv func(string) string, extension *types.ExtensionRole, c types.WorkerHeaderContext) string {
	lead := workerHeaderLead
	ask := askClause(extension)
	spawner := buildSpawnerClause(extension, c)
	if c.ReadOnly != nil {
		return lead + readOnlyClause(*c.ReadOnly) + " Every orch verb (spawn, dispatch, close, reset, status) stays forbidden. Do the work yourself. A slice too big for one agent is reported back, not split by you. Never spawn subagents." + ask + spawner
	}
	verify := []string{}
	if c.VerifyCommands != nil {
		verify = c.VerifyCommands
	}
	out := lead + " Verify the files you edited before you report; a task that edits no file runs no verify command. Every orch verb (spawn, dispatch, close, reset, status) stays forbidden. Do the work yourself. A slice too big for one agent is reported back, not split by you." + verifyCommandsClause(getenv, verify, c.Cwd) + worktreeClause(c.WorktreeBranch) + spawnClause(c.MaySpawn) + ask + spawner + gatedClause(c.GatedCommands)
	return out
}

// WorkerHeaderFor composes the worker header, then the user's own entries for every agent.
func WorkerHeaderFor(getenv func(string) string, extension *types.ExtensionRole, context types.WorkerHeaderContext) string {
	return workerRulesHeader(getenv, extension, context) + appendedClause(context.AppendedEntries)
}

// StripWorkerHeader strips the composed worker header (base + any clauses) from a dispatched task's text.
func StripWorkerHeader(task string) string {
	lead := workerHeaderLead
	if !strings.HasPrefix(task, lead) {
		return task
	}
	i := strings.Index(task, "\n\n")
	if i < 0 {
		return ""
	}
	return task[i+2:]
}

func contextReferenceLine(reference types.ContextReference) string {
	if reference.Kind == types.ContextReferenceDirectory {
		return "- " + reference.Path + " (directory: list it, then open only the files that apply)"
	}
	return "- " + reference.Path
}

// TaskWithReferences adds the task's context references ahead of its instructions.
func TaskWithReferences(instructions string, references []types.ContextReference) string {
	if len(references) == 0 {
		return instructions
	}
	lines := make([]string, len(references))
	for i, r := range references {
		lines[i] = contextReferenceLine(r)
	}
	return contextReferencesLead + "\n" + strings.Join(lines, "\n") + "\n\n" + instructions
}

const taskMax = 200

func instructionsFirst(task string) string {
	if !strings.HasPrefix(task, contextReferencesLead) {
		return task
	}
	i := strings.Index(task, "\n\n")
	if i < 0 {
		return task
	}
	block, rest := task[:i], task[i+2:]
	if rest == "" {
		return task
	}
	return rest + "\n\n" + block
}

// PrepareWorkerTask normalizes a dispatched task before storing it: strip the header, put the instructions first, then truncate.
func PrepareWorkerTask(task string) string {
	return text.Truncate(instructionsFirst(StripWorkerHeader(task)), taskMax)
}

// WorkerPrompt adds the worker header unless the prompt is raw.
func WorkerPrompt(getenv func(string) string, prompt string, raw bool, extension *types.ExtensionRole, context types.WorkerHeaderContext) string {
	if raw {
		return prompt
	}
	return WorkerHeaderFor(getenv, extension, context) + "\n\n" + prompt
}
