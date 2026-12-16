package spawn

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// SpawnFlags are the launch flags an invocation carries.
type SpawnFlags struct {
	BackendFlag  orchd.Optional[string]
	ThinkingFlag orchd.Optional[string]
	// At is where the invocation was parsed, so a refusal prints the spec's usage.
	At   cli.CommandAt
	JSON bool
	Form orchd.Optional[orchd.FormId]
	// Tab is the tab `--tab` named, or unset for a generated label.
	Tab orchd.Optional[string]
	// Cwd is the directory the agent starts in: the spawner's own unless `--dir` names another.
	Cwd string
	// Host is a host from settings.hosts to run the agents on, or unset for this machine.
	Host orchd.Optional[string]
	// DirFlag is what --dir said, or unset when it said nothing.
	DirFlag  orchd.Optional[string]
	Space    orchd.Optional[string]
	Worktree WorktreeFlags
	// PromptFlags is the initial task each agent starts on.
	PromptFlags []string
	// PromptFiles are the paths the initial tasks are read from, or "-" for stdin.
	PromptFiles []string
	// ModelFlags are the models to pin, one for all agents or one per agent.
	ModelFlags []string
	// HarnessFlags are the harnesses to launch, one for all agents or one per agent.
	HarnessFlags []string
	// WithPaths is where the agents' context lives; each `--with` adds one, `<name>=<path>` for one agent. Orch checks each exists and never reads it.
	WithPaths []string
	// ReadOnly is `--read-only`: every agent keeps only the tools that read.
	ReadOnly bool
	// OutDirs is `--out`: where a read-only agent may write, one for all or one per agent.
	OutDirs []string
	// Lane is `--lane`: the queue lane every agent drains, or unset for no lane.
	Lane       orchd.Optional[string]
	TasksFile  orchd.Optional[string]
	Positional []string
}

// WorktreeFlags is what the worktree flags of `spawn` and `tile` said.
type WorktreeFlags struct {
	Wanted   bool                   `json:"wanted"`
	Provider orchd.Optional[string] `json:"provider"`
}

// WorktreeFlagsOf reads what the worktree flags said from parsed flags.
func WorktreeFlagsOf(flags cli.ParsedFlags) WorktreeFlags {
	return WorktreeFlags{Wanted: flags.Has("--worktree"), Provider: orchd.Maybe(flags.Value("--worktree-provider"))}
}

// worktreeIntent is the worktree an invocation asks orchd to make.
type worktreeIntent struct {
	Provider types.WorktreeProviderId `json:"provider"`
}

func usage(at cli.CommandAt, reason string) error {
	return cli.UsageErrorFor(at.Command, at.Path, reason)
}

func commandAt(invocation cli.Invocation) cli.CommandAt {
	return cli.CommandAt{Command: invocation.Command, Path: invocation.Path}
}

// ResolveWorktreeIntent says whether a worktree is wanted. Naming a provider asks for a worktree; `defaults.worktree` asks for one on every launch.
// orchd makes it, with its own worktree settings.
func ResolveWorktreeIntent(at cli.CommandAt, flags WorktreeFlags, settings types.OrchSettings) (*worktreeIntent, error) {
	if flags.Provider.Set && !types.WorktreeProviderId(flags.Provider.Value).Valid() {
		providers := []string{string(orchd.Git), string(orchd.Worktrunk)}
		return nil, usage(at, "--worktree-provider takes one of "+strings.Join(providers, ", "))
	}
	if !flags.Wanted && !flags.Provider.Set && !settings.Defaults.Worktree {
		return nil, nil
	}
	if flags.Provider.Set {
		return &worktreeIntent{Provider: types.WorktreeProviderId(flags.Provider.Value)}, nil
	}
	return &worktreeIntent{Provider: settings.Worktrees.Provider}, nil
}

// FormFlag returns the `--form` an invocation names, unset when it names none.
func FormFlag(invocation cli.Invocation) (orchd.Optional[orchd.FormId], error) {
	form, given := invocation.Flags.Value("--form")
	if !given {
		return orchd.Optional[orchd.FormId]{}, nil
	}
	if !types.IsFormId(form) {
		forms := make([]string, len(orchd.FormIdValues))
		for i, id := range orchd.FormIdValues {
			forms[i] = string(id)
		}
		return orchd.Optional[orchd.FormId]{}, usage(commandAt(invocation), "--form takes one of "+strings.Join(forms, ", "))
	}
	return orchd.Some(orchd.FormId(form)), nil
}

// laneFlag returns the `--lane` an invocation names, unset when it names none.
func laneFlag(invocation cli.Invocation) (orchd.Optional[string], error) {
	lane, given := invocation.Flags.Value("--lane")
	if !given {
		return orchd.Optional[string]{}, nil
	}
	parsed, ok := protocol.ParseLane(lane)
	if !ok {
		return orchd.Optional[string]{}, usage(commandAt(invocation), "--lane takes a name: non-blank, no space at either end")
	}
	return orchd.Some(string(parsed)), nil
}

// ParseSpawnFlags parses the argv of `orch spawn`.
func ParseSpawnFlags(args []string) (SpawnFlags, error) {
	invocation, err := commands.ParseCommand("spawn", args)
	if err != nil {
		return SpawnFlags{}, err
	}
	return SpawnFlagsOf(invocation)
}

// SpawnFlagsOf returns the launch flags an invocation carries. A command that declares fewer of them than `spawn`
// gets the rest as unset.
func SpawnFlagsOf(invocation cli.Invocation) (SpawnFlags, error) {
	flags := invocation.Flags
	form, err := FormFlag(invocation)
	if err != nil {
		return SpawnFlags{}, err
	}
	lane, err := laneFlag(invocation)
	if err != nil {
		return SpawnFlags{}, err
	}
	agent := commands.AgentFlags(flags)
	cwd := ""
	if dir, given := flags.Value("--dir"); given {
		cwd = dir
	} else if cwd, err = os.Getwd(); err != nil {
		return SpawnFlags{}, err
	}
	return SpawnFlags{
		BackendFlag:  agent.BackendFlag,
		ThinkingFlag: agent.ThinkingFlag,
		At:           commandAt(invocation),
		JSON:         flags.Has("--json"),
		Form:         form,
		Tab:          orchd.Maybe(flags.Value("--tab")),
		Cwd:          cwd,
		Host:         orchd.Maybe(flags.Value("--host")),
		DirFlag:      orchd.Maybe(flags.Value("--dir")),
		Space:        orchd.Maybe(flags.Value("--space")),
		Worktree:     WorktreeFlagsOf(flags),
		PromptFlags:  append([]string{}, flags.Values("--prompt")...),
		PromptFiles:  append([]string{}, flags.Values("--file")...),
		ModelFlags:   append([]string{}, flags.Values("--model")...),
		HarnessFlags: append([]string{}, flags.Values("--harness")...),
		WithPaths:    append([]string{}, flags.Values("--with")...),
		ReadOnly:     flags.Has("--read-only"),
		OutDirs:      append([]string{}, flags.Values("--out")...),
		Lane:         lane,
		TasksFile:    orchd.Maybe(flags.Value("--tasks")),
		Positional:   append([]string{}, invocation.Positional...),
	}, nil
}

// spawnParams is the launch orchd is asked for, minus the credential the call carries.
type spawnParams = wire.SpawnParams

// SpawnRequest is what `orch spawn` asks orchd for, and how it reports.
type SpawnRequest struct {
	JSON   bool
	Params spawnParams
}

// perAgent is "one value for every agent, or exactly one per agent." Zero values yields a row of absent values.
func perAgent[T orchd.Scalar](at cli.CommandAt, flag string, values []T, n int) ([]orchd.Optional[T], error) {
	out := make([]orchd.Optional[T], n)
	switch {
	case len(values) == 0:
		return out, nil
	case len(values) == 1:
		for i := range out {
			out[i] = orchd.Some(values[0])
		}
		return out, nil
	case len(values) == n:
		for i := range out {
			out[i] = orchd.Some(values[i])
		}
		return out, nil
	}
	return nil, usage(at, fmt.Sprintf("%s accepts one value for all agents or exactly %d values", flag, n))
}

func count(flags []bool) int {
	total := 0
	for _, set := range flags {
		if set {
			total++
		}
	}
	return total
}

// resolveSpawnPrompts returns one task per agent, from `--tasks`, or one `--file`, or the `--prompt` values.
func resolveSpawnPrompts(flags SpawnFlags, n int) ([]orchd.Optional[string], error) {
	if count([]bool{flags.TasksFile.Set, len(flags.PromptFiles) > 0, len(flags.PromptFlags) > 0}) > 1 {
		return nil, usage(flags.At, "give the task as --prompt, --file or --tasks, not more than one")
	}
	if flags.TasksFile.Set {
		return taskPromptsFromFile(flags.TasksFile.Value, n)
	}
	if len(flags.PromptFiles) > 0 {
		return readPromptFiles(flags, n)
	}
	return perAgent(flags.At, "--prompt", flags.PromptFlags, n)
}

// taskPromptsFromFile returns one task per agent from a `--tasks` file.
func taskPromptsFromFile(source string, n int) ([]orchd.Optional[string], error) {
	tasks, err := readTasksFile(source, n)
	if err != nil {
		return nil, err
	}
	out := make([]orchd.Optional[string], len(tasks))
	for i := range tasks {
		out[i] = orchd.Some(tasks[i])
	}
	return out, nil
}

// readPromptFiles returns each agent's prompt from its `--file`, reading each named file once.
func readPromptFiles(flags SpawnFlags, n int) ([]orchd.Optional[string], error) {
	stdin := 0
	for _, file := range flags.PromptFiles {
		if file == "-" {
			stdin++
		}
	}
	if stdin > 1 {
		return nil, usage(flags.At, "--file - reads stdin once; name it at most once")
	}
	files, err := perAgent(flags.At, "--file", flags.PromptFiles, n)
	if err != nil {
		return nil, err
	}
	cache := map[string]string{}
	out := make([]orchd.Optional[string], len(files))
	for i, file := range files {
		if !file.Set {
			continue
		}
		text, cached := cache[file.Value]
		if !cached {
			read, err := commands.ReadPromptFile(file.Value)
			if err != nil {
				return nil, err
			}
			text = read
			cache[file.Value] = text
		}
		out[i] = orchd.Some(text)
	}
	return out, nil
}

func readTasksFile(source string, n int) ([]string, error) {
	body, err := os.ReadFile(source)
	if err != nil {
		return nil, refusal.Die("could not read tasks file: " + err.Error())
	}
	notStrings := refusal.Die(fmt.Sprintf("--tasks must be a JSON array of exactly %d strings", n))
	var items []*string
	var syntax *json.SyntaxError
	err = json.Unmarshal(body, &items)
	if errors.As(err, &syntax) {
		return nil, refusal.Die("could not read tasks file: " + err.Error())
	}
	if err != nil || len(items) != n {
		return nil, notStrings
	}
	tasks := make([]string, n)
	for i, text := range items {
		if text == nil {
			return nil, notStrings
		}
		tasks[i] = *text
	}
	return tasks, nil
}

// referencesByAgent returns each agent's `--with` references: every bare path, then every `<name>=<path>` bound to that name.
func referencesByAgent(withPaths []string, names []string) ([][]types.ContextReference, error) {
	shared := []types.ContextReference{}
	bound := make(map[string][]types.ContextReference, len(names))
	for _, name := range names {
		bound[name] = []types.ContextReference{}
	}
	for _, value := range withPaths {
		separator := strings.IndexByte(value, '=')
		name := ""
		isBound := false
		if separator != -1 {
			name = value[:separator]
			_, isBound = bound[name]
		}
		if !isBound {
			reference, err := commands.ContextReference(value)
			if err != nil {
				return nil, err
			}
			shared = append(shared, reference)
			continue
		}
		reference, err := commands.ContextReference(value[separator+1:])
		if err != nil {
			return nil, err
		}
		bound[name] = append(bound[name], reference)
	}
	out := make([][]types.ContextReference, len(names))
	for i, name := range names {
		out[i] = append(append([]types.ContextReference{}, shared...), bound[name]...)
	}
	return out, nil
}

// launchAgent is the harness and tuning one launch runs on.
type launchAgent struct {
	Harness  types.AdapterId     `json:"harness"`
	Model    string              `json:"model"`
	Thinking orchd.ThinkingLevel `json:"thinking"`
}

// ResolveLaunchAgent returns the harness and tuning one launch runs on: its flags, else the configured defaults. orchd
// admits the model.
func ResolveLaunchAgent(flags types.AgentFlags, settings types.OrchSettings) (launchAgent, error) {
	harness, err := commands.PickAdapter(flags, settings)
	if err != nil {
		return launchAgent{}, err
	}
	tuning, err := session.ResolveTuningOrDie(flags, settings, harness, nil)
	if err != nil {
		return launchAgent{}, err
	}
	return launchAgent{Harness: harness, Model: tuning.Model, Thinking: tuning.Thinking}, nil
}

// resolveSpawnAdapters returns one harness per agent.
func resolveSpawnAdapters(flags SpawnFlags, settings types.OrchSettings, n int) ([]types.AdapterId, error) {
	harnesses, err := perAgent(flags.At, "--harness", flags.HarnessFlags, n)
	if err != nil {
		return nil, err
	}
	out := make([]types.AdapterId, len(harnesses))
	for i, harness := range harnesses {
		adapter, err := commands.PickAdapter(types.AgentFlags{AdapterFlag: harness}, settings)
		if err != nil {
			return nil, err
		}
		out[i] = adapter
	}
	return out, nil
}

// readOnlyFor returns what `--read-only` and `--out` ask of one agent: nil for an ordinary agent, else its output
// directory as an absolute path taken from the directory the agents start in, or none.
func readOnlyFor(flags SpawnFlags, out orchd.Optional[string]) (*orchd.ReadOnlySpawn, error) {
	if !flags.ReadOnly {
		return nil, nil
	}
	if !out.Set {
		return &orchd.ReadOnlySpawn{}, nil
	}
	resolved := filepath.Clean(out.Value)
	if !filepath.IsAbs(resolved) {
		absolute, err := filepath.Abs(filepath.Join(flags.Cwd, out.Value))
		if err != nil {
			return nil, err
		}
		resolved = absolute
	}
	return &orchd.ReadOnlySpawn{Out: orchd.Some(resolved)}, nil
}

type agentPlanInput struct {
	name     string
	adapter  types.AdapterId
	model    orchd.Optional[string]
	prompt   orchd.Optional[string]
	readOnly *orchd.ReadOnlySpawn
}

// planAgent returns one agent's launch, with its model resolved against its own harness.
func planAgent(flags SpawnFlags, settings types.OrchSettings, agent agentPlanInput) (orchd.SpawnAgent, error) {
	tuning, err := session.ResolveTuningOrDie(types.AgentFlags{BackendFlag: flags.BackendFlag, ThinkingFlag: flags.ThinkingFlag, ModelFlag: agent.model}, settings, agent.adapter, nil)
	if err != nil {
		return orchd.SpawnAgent{}, err
	}
	return orchd.SpawnAgent{Name: agent.name, Harness: agent.adapter, Model: tuning.Model, Thinking: tuning.Thinking, Prompt: agent.prompt, ReadOnly: agent.readOnly}, nil
}

// checkSpawnHostFlags refuses the flags that `--host` cannot honour on that host.
func checkSpawnHostFlags(flags SpawnFlags) error {
	if !flags.Host.Set {
		return nil
	}
	if !flags.DirFlag.Set {
		return usage(flags.At, "--host needs --dir <path on that host>: this machine's directory names nothing there")
	}
	if flags.BackendFlag.Set {
		return usage(flags.At, "--host runs the agents with no plexer on that host; drop --plexer")
	}
	if flags.Worktree.Wanted || flags.Worktree.Provider.Set {
		return usage(flags.At, "--host cannot make a worktree on that host yet; drop --worktree")
	}
	return nil
}

// spawnPromptsWithReferences returns each agent's task with its `--with` references added.
func spawnPromptsWithReferences(flags SpawnFlags, n int, references [][]types.ContextReference) ([]orchd.Optional[string], error) {
	raw, err := resolveSpawnPrompts(flags, n)
	if err != nil {
		return nil, err
	}
	prompts := make([]orchd.Optional[string], len(raw))
	for i, prompt := range raw {
		if !prompt.Set {
			continue
		}
		prompts[i] = orchd.Some(workerprompt.TaskWithReferences(prompt.Value, references[i]))
	}
	return prompts, nil
}

// planSpawnAgents returns each named agent's launch, from its adapter, model, prompt and `--out`.
func planSpawnAgents(flags SpawnFlags, settings types.OrchSettings, names []string, prompts []orchd.Optional[string]) ([]orchd.SpawnAgent, error) {
	n := len(names)
	adapters, err := resolveSpawnAdapters(flags, settings, n)
	if err != nil {
		return nil, err
	}
	models, err := perAgent(flags.At, "--model", flags.ModelFlags, n)
	if err != nil {
		return nil, err
	}
	outs, err := perAgent(flags.At, "--out", flags.OutDirs, n)
	if err != nil {
		return nil, err
	}
	agents := make([]orchd.SpawnAgent, len(names))
	for index, name := range names {
		if index >= len(adapters) || index >= len(prompts) {
			return nil, refusal.Die("could not resolve spawn agent plan")
		}
		readOnly, err := readOnlyFor(flags, outs[index])
		if err != nil {
			return nil, err
		}
		agents[index], err = planAgent(flags, settings, agentPlanInput{name: name, adapter: adapters[index], model: models[index], prompt: prompts[index], readOnly: readOnly})
		if err != nil {
			return nil, err
		}
	}
	return agents, nil
}

// ResolveSpawnSettings returns what `orch spawn` asks orchd for, from its flags and the settings.
func ResolveSpawnSettings(flags SpawnFlags, settings types.OrchSettings) (SpawnRequest, error) {
	if err := checkSpawnHostFlags(flags); err != nil {
		return SpawnRequest{}, err
	}
	if !flags.ReadOnly && len(flags.OutDirs) > 0 {
		return SpawnRequest{}, usage(flags.At, "--out names where a read-only agent may write; add --read-only")
	}
	var worktree *worktreeIntent
	if !flags.Host.Set {
		intent, err := ResolveWorktreeIntent(flags.At, flags.Worktree, settings)
		if err != nil {
			return SpawnRequest{}, err
		}
		worktree = intent
	}
	names, err := ResolveSpawnNames(flags.At, flags.Positional)
	if err != nil {
		return SpawnRequest{}, err
	}
	references, err := referencesByAgent(flags.WithPaths, names)
	if err != nil {
		return SpawnRequest{}, err
	}
	prompts, err := spawnPromptsWithReferences(flags, len(names), references)
	if err != nil {
		return SpawnRequest{}, err
	}
	agents, err := planSpawnAgents(flags, settings, names, prompts)
	if err != nil {
		return SpawnRequest{}, err
	}
	params := spawnParams{
		Agents: agents,
		Plexer: flags.BackendFlag,
		Cwd:    flags.Cwd,
		Tab:    flags.Tab,
		Space:  flags.Space,
		Host:   flags.Host,
		Form:   flags.Form,
		Lane:   flags.Lane,
	}
	if worktree != nil {
		params.Worktree = &orchd.SpawnWorktree{Provider: worktree.Provider}
	}
	return SpawnRequest{JSON: flags.JSON, Params: params}, nil
}
