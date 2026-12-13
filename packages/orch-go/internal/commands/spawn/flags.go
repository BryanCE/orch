package spawn

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// SpawnFlags are the launch flags an invocation carries.
type SpawnFlags struct {
	BackendFlag  *string
	ThinkingFlag *string
	// At is where the invocation was parsed, so a refusal prints the spec's usage.
	At   cli.CommandAt
	JSON bool
	Form *types.FormId
	// Tab is the tab `--tab` named, or nil for a generated label.
	Tab *string
	// Cwd is the directory the agent starts in: the spawner's own unless `--dir` names another.
	Cwd string
	// Host is a host from settings.hosts to run the agents on, or nil for this machine.
	Host *string
	// DirFlag is what --dir said, or nil when it said nothing.
	DirFlag  *string
	Space    *string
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
	// Lane is `--lane`: the queue lane every agent drains, or nil for no lane.
	Lane       *types.Lane
	TasksFile  *string
	Positional []string
}

// WorktreeFlags is what the worktree flags of `spawn` and `tile` said.
type WorktreeFlags struct {
	Wanted   bool
	Provider *string
}

// WorktreeFlagsOf reads what the worktree flags said from parsed flags.
func WorktreeFlagsOf(flags cli.ParsedFlags) WorktreeFlags {
	return WorktreeFlags{Wanted: flags.Has("--worktree"), Provider: flags.Value("--worktree-provider")}
}

// WorktreeIntent is the worktree an invocation asks orchd to make.
type WorktreeIntent struct {
	Provider types.WorktreeProviderId
}

func usage(at cli.CommandAt, reason string) error {
	return cli.UsageErrorFor(at.Command, at.Path, &reason)
}

func commandAt(invocation cli.Invocation) cli.CommandAt {
	return cli.CommandAt{Command: invocation.Command, Path: invocation.Path}
}

// ResolveWorktreeIntent says whether a worktree is wanted. Naming a provider asks for a worktree; `defaults.worktree` asks for one on every launch.
// orchd makes it, with its own worktree settings.
func ResolveWorktreeIntent(at cli.CommandAt, flags WorktreeFlags, settings types.OrchSettings) (*WorktreeIntent, error) {
	if flags.Provider != nil && !types.IsWorktreeProviderId(*flags.Provider) {
		providers := make([]string, len(types.WorktreeProviderIds))
		for i, id := range types.WorktreeProviderIds {
			providers[i] = string(id)
		}
		return nil, usage(at, "--worktree-provider takes one of "+strings.Join(providers, ", "))
	}
	if !flags.Wanted && flags.Provider == nil && !settings.Defaults.Worktree {
		return nil, nil
	}
	if flags.Provider != nil {
		return &WorktreeIntent{Provider: types.WorktreeProviderId(*flags.Provider)}, nil
	}
	return &WorktreeIntent{Provider: settings.Worktrees.Provider}, nil
}

// FormFlag returns the `--form` an invocation names, nil when it names none.
func FormFlag(invocation cli.Invocation) (*types.FormId, error) {
	form := invocation.Flags.Value("--form")
	if form == nil {
		return nil, nil
	}
	if !types.IsFormId(*form) {
		forms := make([]string, len(types.FormIds))
		for i, id := range types.FormIds {
			forms[i] = string(id)
		}
		return nil, usage(commandAt(invocation), "--form takes one of "+strings.Join(forms, ", "))
	}
	id := types.FormId(*form)
	return &id, nil
}

func isJsSpace(r rune) bool {
	return (unicode.IsSpace(r) && r != 0x85) || r == 0xFEFF
}

// isLane reports whether a name is a queue lane as people choose it: non-blank, no space at either end.
func isLane(name string) bool {
	runes := []rune(name)
	if len(runes) == 0 || isJsSpace(runes[0]) || isJsSpace(runes[len(runes)-1]) {
		return false
	}
	for _, r := range runes[1:] {
		if r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029 {
			return false
		}
	}
	return true
}

// laneFlag returns the `--lane` an invocation names, nil when it names none.
func laneFlag(invocation cli.Invocation) (*types.Lane, error) {
	lane := invocation.Flags.Value("--lane")
	if lane == nil {
		return nil, nil
	}
	if !isLane(*lane) {
		return nil, usage(commandAt(invocation), "--lane takes a name: non-blank, no space at either end")
	}
	parsed := types.Lane(*lane)
	return &parsed, nil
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
	if dir := flags.Value("--dir"); dir != nil {
		cwd = *dir
	} else if cwd, err = os.Getwd(); err != nil {
		return SpawnFlags{}, err
	}
	return SpawnFlags{
		BackendFlag:  agent.BackendFlag,
		ThinkingFlag: agent.ThinkingFlag,
		At:           commandAt(invocation),
		JSON:         flags.Has("--json"),
		Form:         form,
		Tab:          flags.Value("--tab"),
		Cwd:          cwd,
		Host:         flags.Value("--host"),
		DirFlag:      flags.Value("--dir"),
		Space:        flags.Value("--space"),
		Worktree:     WorktreeFlagsOf(flags),
		PromptFlags:  append([]string{}, flags.Values("--prompt")...),
		PromptFiles:  append([]string{}, flags.Values("--file")...),
		ModelFlags:   append([]string{}, flags.Values("--model")...),
		HarnessFlags: append([]string{}, flags.Values("--harness")...),
		WithPaths:    append([]string{}, flags.Values("--with")...),
		ReadOnly:     flags.Has("--read-only"),
		OutDirs:      append([]string{}, flags.Values("--out")...),
		Lane:         lane,
		TasksFile:    flags.Value("--tasks"),
		Positional:   append([]string{}, invocation.Positional...),
	}, nil
}

// SpawnParams is the launch orchd is asked for, minus the credential the call carries.
type SpawnParams = wire.SpawnParams

// SpawnRequest is what `orch spawn` asks orchd for, and how it reports.
type SpawnRequest struct {
	JSON   bool
	Params SpawnParams
}

// perAgent is "one value for every agent, or exactly one per agent." Zero values yields a row of nil.
func perAgent[T any](at cli.CommandAt, flag string, values []T, n int) ([]*T, error) {
	out := make([]*T, n)
	switch {
	case len(values) == 0:
		return out, nil
	case len(values) == 1:
		for i := range out {
			value := values[0]
			out[i] = &value
		}
		return out, nil
	case len(values) == n:
		for i := range out {
			value := values[i]
			out[i] = &value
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
func resolveSpawnPrompts(flags SpawnFlags, n int) ([]*string, error) {
	if count([]bool{flags.TasksFile != nil, len(flags.PromptFiles) > 0, len(flags.PromptFlags) > 0}) > 1 {
		return nil, usage(flags.At, "give the task as --prompt, --file or --tasks, not more than one")
	}
	if flags.TasksFile != nil {
		tasks, err := readTasksFile(*flags.TasksFile, n)
		if err != nil {
			return nil, err
		}
		out := make([]*string, len(tasks))
		for i := range tasks {
			out[i] = &tasks[i]
		}
		return out, nil
	}
	if len(flags.PromptFiles) > 0 {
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
		out := make([]*string, len(files))
		for i, file := range files {
			if file == nil {
				continue
			}
			text, cached := cache[*file]
			if !cached {
				read, err := commands.ReadPromptFile(*file)
				if err != nil {
					return nil, err
				}
				text = read
				cache[*file] = text
			}
			out[i] = &text
		}
		return out, nil
	}
	return perAgent(flags.At, "--prompt", flags.PromptFlags, n)
}

func readTasksFile(source string, n int) ([]string, error) {
	body, err := os.ReadFile(source)
	if err != nil {
		return nil, commands.Die("could not read tasks file: " + util.ErrorMessage(err))
	}
	var parsed any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, commands.Die("could not read tasks file: " + err.Error())
	}
	items, ok := parsed.([]any)
	tasks := make([]string, 0, len(items))
	for _, item := range items {
		text, isText := item.(string)
		if !isText {
			ok = false
			break
		}
		tasks = append(tasks, text)
	}
	if !ok || len(items) != n {
		return nil, commands.Die(fmt.Sprintf("--tasks must be a JSON array of exactly %d strings", n))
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

// LaunchAgent is the harness and tuning one launch runs on.
type LaunchAgent struct {
	Harness  types.AdapterId
	Model    string
	Thinking orchd.ThinkingLevel
}

// ResolveLaunchAgent returns the harness and tuning one launch runs on: its flags, else the configured defaults. orchd
// admits the model.
func ResolveLaunchAgent(flags types.AgentFlags, settings types.OrchSettings) (LaunchAgent, error) {
	harness, err := commands.PickAdapter(flags, settings)
	if err != nil {
		return LaunchAgent{}, err
	}
	tuning, err := session.ResolveTuningOrDie(flags, settings, harness, nil)
	if err != nil {
		return LaunchAgent{}, err
	}
	return LaunchAgent{Harness: harness, Model: tuning.Model, Thinking: tuning.Thinking}, nil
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
func readOnlyFor(flags SpawnFlags, out *string) (*orchd.ReadOnlySpawn, error) {
	if !flags.ReadOnly {
		return nil, nil
	}
	if out == nil {
		return &orchd.ReadOnlySpawn{Out: nil}, nil
	}
	resolved := filepath.Clean(*out)
	if !filepath.IsAbs(resolved) {
		absolute, err := filepath.Abs(filepath.Join(flags.Cwd, *out))
		if err != nil {
			return nil, err
		}
		resolved = absolute
	}
	return &orchd.ReadOnlySpawn{Out: &resolved}, nil
}

type agentPlanInput struct {
	name     string
	adapter  types.AdapterId
	model    *string
	prompt   *string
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

// ResolveSpawnSettings returns what `orch spawn` asks orchd for, from its flags and the settings.
func ResolveSpawnSettings(flags SpawnFlags, settings types.OrchSettings) (SpawnRequest, error) {
	if flags.Host != nil {
		if flags.DirFlag == nil {
			return SpawnRequest{}, usage(flags.At, "--host needs --dir <path on that host>: this machine's directory names nothing there")
		}
		if flags.BackendFlag != nil {
			return SpawnRequest{}, usage(flags.At, "--host runs the agents with no plexer on that host; drop --plexer")
		}
		if flags.Worktree.Wanted || flags.Worktree.Provider != nil {
			return SpawnRequest{}, usage(flags.At, "--host cannot make a worktree on that host yet; drop --worktree")
		}
	}
	if !flags.ReadOnly && len(flags.OutDirs) > 0 {
		return SpawnRequest{}, usage(flags.At, "--out names where a read-only agent may write; add --read-only")
	}
	var worktree *WorktreeIntent
	if flags.Host == nil {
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
	n := len(names)
	references, err := referencesByAgent(flags.WithPaths, names)
	if err != nil {
		return SpawnRequest{}, err
	}
	raw, err := resolveSpawnPrompts(flags, n)
	if err != nil {
		return SpawnRequest{}, err
	}
	prompts := make([]*string, len(raw))
	for i, prompt := range raw {
		if prompt == nil {
			continue
		}
		task := workerprompt.TaskWithReferences(*prompt, references[i])
		prompts[i] = &task
	}
	adapters, err := resolveSpawnAdapters(flags, settings, n)
	if err != nil {
		return SpawnRequest{}, err
	}
	models, err := perAgent(flags.At, "--model", flags.ModelFlags, n)
	if err != nil {
		return SpawnRequest{}, err
	}
	outs, err := perAgent(flags.At, "--out", flags.OutDirs, n)
	if err != nil {
		return SpawnRequest{}, err
	}
	agents := make([]orchd.SpawnAgent, len(names))
	for index, name := range names {
		if index >= len(adapters) || index >= len(prompts) {
			return SpawnRequest{}, commands.Die("could not resolve spawn agent plan")
		}
		readOnly, err := readOnlyFor(flags, outs[index])
		if err != nil {
			return SpawnRequest{}, err
		}
		agents[index], err = planAgent(flags, settings, agentPlanInput{name: name, adapter: adapters[index], model: models[index], prompt: prompts[index], readOnly: readOnly})
		if err != nil {
			return SpawnRequest{}, err
		}
	}
	params := SpawnParams{
		Agents: agents,
		Plexer: flags.BackendFlag,
		Cwd:    flags.Cwd,
		Tab:    flags.Tab,
		Space:  flags.Space,
		Host:   flags.Host,
	}
	if flags.Form != nil {
		form := orchd.FormId(*flags.Form)
		params.Form = &form
	}
	if worktree != nil {
		params.Worktree = &orchd.SpawnWorktree{Provider: orchd.WorktreeProvider(worktree.Provider)}
	}
	if flags.Lane != nil {
		lane := string(*flags.Lane)
		params.Lane = &lane
	}
	return SpawnRequest{JSON: flags.JSON, Params: params}, nil
}
