package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtimes"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/fileschema"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// settingWriter writes one value to the setting it is declared for, through the manager. It returns
// the error a TypeScript writer would throw.
type settingWriter func(ctx context.Context, manager types.SettingsManager, value any) error

// settingClearer clears one setting through the manager.
type settingClearer func(ctx context.Context, manager types.SettingsManager) error

// settingRow is one declared setting: its spec, and the error-returning writer and clearer behind the
// spec's Write and Clear. A read-only setting has no writer and no clearer.
type settingRow struct {
	spec  types.SettingSpec
	write settingWriter
	clear settingClearer
}

// settingHelp is one declared setting's key and its one-line help, in display order.
type settingHelp struct {
	key  string
	help string
}

func choicesFor(key string, node JsonSchemaNode) ([]string, error) {
	if node.Enum == nil {
		return nil, fmt.Errorf("settings schema has no string choices for %s", key)
	}
	choices := make([]string, 0, len(node.Enum))
	for _, value := range node.Enum {
		if value == nil || value.Kind != schema.String {
			return nil, fmt.Errorf("settings schema has no string choices for %s", key)
		}
		choices = append(choices, value.Str)
	}
	return choices, nil
}

var modelKeys = []string{"defaults.models", "models.allowed", "models.preferred"}

// namedKind is the kind a key declares by name, because its schema shape alone does not say how to
// edit it. The bool is false when the key declares no name.
func namedKind(key string) (types.SettingKind, bool) {
	switch {
	case slices.Contains(modelKeys, key):
		return types.SettingKind{Kind: types.SettingKindModels}, true
	case key == "workers.compact_at_tokens":
		return types.SettingKind{Kind: types.SettingKindCompaction}, true
	case key == "council.models":
		return types.SettingKind{Kind: types.SettingKindLineup}, true
	case key == APPEND_SYSTEM_KEY:
		return types.SettingKind{Kind: types.SettingKindPrompt}, true
	case key != "notify":
		return types.SettingKind{}, false
	}
	// Sinks are checked off a list; the ones that carry a value declare the field to ask for.
	fields := make(map[string]types.SettingField, len(NOTIFY_SINK_FIELD))
	for id, name := range NOTIFY_SINK_FIELD {
		fields[id] = types.SettingField{Name: name}
	}
	states := make([]string, 0, len(agentstate.AgentStates))
	for _, state := range agentstate.AgentStates {
		states = append(states, string(state))
	}
	return types.SettingKind{
		Kind:          types.SettingKindSinks,
		Choices:       NOTIFY_IDS,
		Fields:        fields,
		States:        states,
		DefaultStates: NOTIFY_DEFAULT_ON,
	}, true
}

func numberKind(node JsonSchemaNode) types.SettingKind {
	whole := node.Type != nil && *node.Type == "integer"
	least := node.Minimum
	if least == nil && whole && node.ExclusiveMinimum != nil {
		next := *node.ExclusiveMinimum + 1
		least = &next
	}
	kind := types.SettingKind{Kind: types.SettingKindNumber, Whole: &whole, Min: least, Max: node.Maximum}
	if node.Nullable {
		none := true
		kind.None = &none
	}
	return kind
}

func kindFor(key string) (types.SettingKind, error) {
	if named, ok := namedKind(key); ok {
		return named, nil
	}
	node, err := SchemaNode(key)
	if err != nil {
		return types.SettingKind{}, err
	}
	if node.Enum != nil {
		choices, err := choicesFor(key, *node)
		if err != nil {
			return types.SettingKind{}, err
		}
		return types.SettingKind{Kind: types.SettingKindChoice, Choices: choices}, nil
	}
	nodeType := ""
	if node.Type != nil {
		nodeType = *node.Type
	}
	switch {
	case nodeType == "boolean":
		return types.SettingKind{Kind: types.SettingKindBoolean}, nil
	case nodeType == "integer" || nodeType == "number":
		return numberKind(*node), nil
	case nodeType == "array":
		if item := jsonSchemaNode(node.Items); item != nil && item.Enum != nil {
			choices, err := choicesFor(key, *item)
			if err != nil {
				return types.SettingKind{}, err
			}
			return types.SettingKind{Kind: types.SettingKindMulti, Choices: choices}, nil
		}
		return types.SettingKind{Kind: types.SettingKindList}, nil
	case nodeType == "string":
		return types.SettingKind{Kind: types.SettingKindText}, nil
	}
	return types.SettingKind{Kind: types.SettingKindList}, nil
}

// readAt reads the value at a dotted key path. A missing segment reads as nil, the TypeScript undefined.
func readAt(settings types.OrchSettings, key string) any {
	// OrchSettings holds only JSON values, so a marshal failure is a bug in the settings type.
	data, err := json.Marshal(settings)
	if err != nil {
		panic(err)
	}
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		panic(err)
	}
	segments := strings.Split(key, ".")
	path := make([]any, 0, len(segments))
	for _, segment := range segments {
		path = append(path, segment)
	}
	return util.ValueAtPath(root, path)
}

// jsonShaped is value as the JSON it marshals to, the shape a settings writer reads: a typed Go value
// arrives as the maps and lists a settings file holds.
func jsonShaped(value any) (any, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var shaped any
	if err := json.Unmarshal(data, &shaped); err != nil {
		return nil, err
	}
	return shaped, nil
}

// jsonText is a value as JSON text, the form the errors quote names in.
func jsonText(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(data)
}

func writeDefaultAdapter(ctx context.Context, manager types.SettingsManager, value any) error {
	text, ok := value.(string)
	if !ok || !shared.IsAdapterId(text) {
		return errors.New("defaults.adapter must be a known adapter id")
	}
	return WriteSettingsDefault(ctx, manager, "adapter", text)
}

func writeDefaultBackend(ctx context.Context, manager types.SettingsManager, value any) error {
	text, ok := value.(string)
	if !ok || !shared.IsBackendId(text) {
		return errors.New("defaults.backend must be a known backend id")
	}
	return WriteSettingsDefault(ctx, manager, "backend", text)
}

// notifyEntry checks one picked sink against the schema that owns its shape.
func notifyEntry(candidate any) (types.NotifyEntry, error) {
	record, ok := candidate.(map[string]any)
	if !ok {
		return types.NotifyEntry{}, fmt.Errorf("each notify sink is an object with an id; choose from %s", strings.Join(NOTIFY_IDS, ", "))
	}
	shown := "undefined"
	raw, present := record["id"]
	if present {
		shown = jsonText(raw)
	}
	id, isText := raw.(string)
	if !isText || !slices.Contains(NOTIFY_IDS, id) {
		return types.NotifyEntry{}, fmt.Errorf("unknown notify sink %s; choose from %s", shown, strings.Join(NOTIFY_IDS, ", "))
	}
	field, hasField := NOTIFY_SINK_FIELD[id]
	var carried any
	if hasField {
		carried = util.ValueAtPath(candidate, []any{field})
		if carried == nil || carried == "" {
			return types.NotifyEntry{}, fmt.Errorf("the %s sink needs a %s", id, field)
		}
	}
	parsed, err := parseNotifyEntry(candidate)
	if err != nil {
		return types.NotifyEntry{}, fmt.Errorf("%s: %w", id, err)
	}
	return parsed, nil
}

// parseNotifyEntry checks one notify entry against the schema that owns its shape. The file schema
// is the one place the entry's shape is declared, so the entry is checked as the only item of the
// notify list of an otherwise minimal settings root, and only the issues under that item count.
func parseNotifyEntry(candidate any) (types.NotifyEntry, error) {
	root := map[string]any{
		SCHEMA_VERSION_KEY: SETTINGS_SCHEMA,
		"runtime":          string(runtimes.OrchRuntimes[0]),
		"notify":           []any{candidate},
	}
	encoded, err := json.Marshal(root)
	if err != nil {
		return types.NotifyEntry{}, err
	}
	output, err := fileschema.Install(encoded)
	if err != nil {
		var invalid *schema.Error
		if errors.As(err, &invalid) {
			for _, issue := range invalid.Issues {
				path := issue.Path()
				if len(path) >= 2 && path[0] == "notify" && path[1] == 0 {
					return types.NotifyEntry{}, errors.New(issue.Message())
				}
			}
			return types.NotifyEntry{}, errors.New("not a valid sink")
		}
		return types.NotifyEntry{}, err
	}
	var parsed struct {
		Notify []types.NotifyEntry `json:"notify"`
	}
	if err := json.Unmarshal(output, &parsed); err != nil {
		return types.NotifyEntry{}, err
	}
	if len(parsed.Notify) != 1 {
		return types.NotifyEntry{}, errors.New("not a valid sink")
	}
	return parsed.Notify[0], nil
}

func writeNotifySinks(ctx context.Context, manager types.SettingsManager, value any) error {
	list, ok := value.([]any)
	if !ok {
		return errors.New("notify must be a list of sinks")
	}
	entries := make([]types.NotifyEntry, 0, len(list))
	for _, candidate := range list {
		entry, err := notifyEntry(candidate)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	return WriteNotifyEntries(ctx, manager, entries)
}

// WriteNotifyEntries persists whole notify entries - `orch settings notify add`'s writer, and this row's.
// A REPLACE: unchecking a sink and `notify remove` both have to be able to take one away, which setup's
// additive `writeSettingsNotify` cannot say.
func WriteNotifyEntries(ctx context.Context, manager types.SettingsManager, entries []types.NotifyEntry) error {
	copied := append([]types.NotifyEntry{}, entries...)
	return WriteSettingsValue(ctx, manager, "notify", copied)
}

// writeAgentWritableSettings checks the allow list against the registry, so a typo fails here and never
// at an agent's write. The allow list itself and a read-only key are refused: neither is an agent's to change.
func writeAgentWritableSettings(ctx context.Context, manager types.SettingsManager, value any) error {
	list, ok := value.([]any)
	if !ok {
		return fmt.Errorf("%s must be a list of setting keys", policy.WritableSettingsKey)
	}
	keys := make([]string, 0, len(list))
	for _, entry := range list {
		key, isText := entry.(string)
		if !isText {
			return fmt.Errorf("%s must be a list of setting keys", policy.WritableSettingsKey)
		}
		keys = append(keys, key)
	}
	for _, key := range keys {
		if refusal := policy.GuardSettingRefusal(key); refusal != nil {
			return errors.New(*refusal)
		}
		row, found := findSettingRow(key)
		if !found {
			return fmt.Errorf("%s: unknown setting %s", policy.WritableSettingsKey, jsonText(key))
		}
		if row.write == nil {
			return fmt.Errorf("%s: %s is read-only and cannot be allowed", policy.WritableSettingsKey, key)
		}
	}
	return WriteSettingsValue(ctx, manager, policy.WritableSettingsKey, keys)
}

func writerFor(key string) settingWriter {
	switch key {
	case "defaults.adapter":
		return writeDefaultAdapter
	case "defaults.backend":
		return writeDefaultBackend
	case "notify":
		return writeNotifySinks
	case policy.WritableSettingsKey:
		return writeAgentWritableSettings
	case APPEND_SYSTEM_KEY:
		return WriteAppendSystemPrompt
	}
	return nil
}

func readerFor(key string) func(types.OrchSettings) any {
	if key == "notify" {
		return func(settings types.OrchSettings) any { return settings.Notify }
	}
	return nil
}

func clearerFor(key string) settingClearer {
	if key == APPEND_SYSTEM_KEY {
		return func(ctx context.Context, manager types.SettingsManager) error {
			_, err := ClearPromptEntries(ctx, manager)
			return err
		}
	}
	return nil
}

// mustSettingOutcome panics on a failed write. The types.SettingSpec Write and Clear fields return
// nothing, so a direct call that fails panics rather than dropping the error. WriteRegisteredSetting
// and ClearRegisteredSetting return the error instead.
func mustSettingOutcome(err error) {
	if err != nil {
		panic(err)
	}
}

// buildSettingRow declares one setting. A writable setting gets the given writer and clearer, or the
// default ones that write and clear its own key.
func buildSettingRow(key, group, help string, writable bool, writer settingWriter, clearer settingClearer) (settingRow, error) {
	kind, err := kindFor(key)
	if err != nil {
		return settingRow{}, err
	}
	scope := "project"
	if IsInstallOnlyKey(key) {
		scope = "install"
	}
	read := readerFor(key)
	if read == nil {
		read = func(settings types.OrchSettings) any { return readAt(settings, key) }
	}
	row := settingRow{spec: types.SettingSpec{Key: key, Group: group, Help: help, Type: kind, Scope: scope, Read: read}}
	if !writable {
		return row, nil
	}
	if writer == nil {
		writer = func(ctx context.Context, manager types.SettingsManager, value any) error {
			return WriteSettingsValue(ctx, manager, key, value)
		}
	}
	if clearer == nil {
		clearer = func(ctx context.Context, manager types.SettingsManager) error {
			return ClearSettingsValue(ctx, manager, key)
		}
	}
	row.write = writer
	row.clear = clearer
	row.spec.Write = func(manager types.SettingsManager, value any) {
		mustSettingOutcome(writer(context.Background(), manager, value))
	}
	row.spec.Clear = func(manager types.SettingsManager) {
		mustSettingOutcome(clearer(context.Background(), manager))
	}
	return row, nil
}

// formIDList is every form id, joined for the help text.
func formIDList() string {
	ids := make([]string, 0, len(types.FormIds))
	for _, id := range types.FormIds {
		ids = append(ids, string(id))
	}
	return strings.Join(ids, ", ")
}

// settingHelps is every setting orch declares, in display order, with its one-line help.
//
// This list is the ONLY roster. The registry's key list is DERIVED from it, so a setting can no longer
// be declared in one place and documented in another: the two used to be parallel 42-entry lists kept
// in step by hand, and the fallback that papered over a missing entry meant drift shipped silently.
func settingHelps() []settingHelp {
	orchTerm := policy.Term("orch")
	slaveTerm := policy.Term("slave")
	return []settingHelp{
		{"runtime", "JavaScript runtime used to execute orch."},
		{"enabled.adapters", "Harnesses enabled for spawning agents."},
		{"enabled.backends", "Plexers and process backends enabled for spawning agents."},
		{"defaults.adapter", "Harness used when none is specified."},
		{"defaults.backend", "Backend used when none is specified."},
		{"defaults.models", "Default model for each harness."},
		{"defaults.forms", "Default form for each harness: " + formIDList() + "."},
		{"defaults.extensions", "Extension each harness's sessions run, one the harness offers, such as a mod or hooks. Default: the harness's first."},
		{"defaults.thinking", "Default thinking effort for launches."},
		{"defaults.thinking_by_harness", "Per-harness thinking effort overrides."},
		{"defaults.worktree", "Whether launches use worktrees by default."},
		{"fleet.max_depth", "How many levels deep spawning may go. 1 = only a root spawns. Counts levels, not agents."},
		{"fleet.max_agents_per_pack", "Most live agents under one root, root included. Counts agents at every depth."},
		{"fleet.max_agents_per_tab", "Most agents one tab holds. A spawn or tile that would exceed it is refused."},
		{"fleet.max_agents_per_space", "Most live agents in one space, keyed by space name."},
		{"fleet.max_agents_total", "Most live agents running on this host, across every space and pack. Each host's orchd enforces its own; an agent spawned onto another host counts there."},
		{"fleet.min_free_memory_mb", "Least available memory on this host, in MiB, at which a spawn onto it is still allowed. Below it every spawn here is refused until agents close."},
		{"fleet.worker_peer_tools", "Whether workers may use peer tools."},
		{"fleet.cross_space", "Whether workers may cross space boundaries."},
		{"mail.to_spawner", "Where a message up lands: a worker to its lead, and a settled task's result to its enqueuer. prompt types it into the lead's input as it arrives, whoever is in the pane; prompt-unless-focused does the same except while the human is in that pane (a plexer window shows it now) and the lead has orch monitor or orch events open, when it goes there as a MESSAGE line instead; events always goes there and leaves the input alone."},
		{"mail.to_worker", "Where a message down lands: an " + orchTerm + " to its worker. prompt types it into the worker's input, at its next tool-call boundary mid-turn; prompt-unless-focused does the same except while the human is in that pane (a plexer window shows it now) and the worker has orch monitor or orch events open; events publishes it as a MESSAGE line on orch monitor and orch events."},
		{"mail.to_orch", "Where a message between two paired leading " + orchTerm + "s lands. prompt-unless-focused, the default, types it into the other " + orchTerm + "'s input unless the human is in that pane (a plexer window shows it now) and it has orch monitor open, when it goes there as a MESSAGE line instead; prompt always types it in; events always goes to orch monitor."},
		{"models.allowed", "Model allowlist patterns by harness."},
		{"models.preferred", "Model quicklists by harness."},
		{"workers.inherit_mcp", "Whether workers load the user's MCP servers and connectors. Off, the default, launches them with none, so no MCP tool definition costs tokens. A harness with no switch for it loads them anyway. The next worker launch takes a change."},
		{"workers.inherit_skills", "Whether workers load the user's skills. Off, the default, launches them with no skill list in context, so no skill description costs tokens. A harness with no switch for it loads them anyway. The next worker launch takes a change."},
		{"workers.builtin_tools", "Whether workers receive built-in tools."},
		{"workers.allow_tools", "Tools workers may use."},
		{"workers.compact_at_tokens", "The context size, in tokens, at which a worker compacts, per harness and concrete model (the full model id, never an alias). An alias launch takes the point of the model it runs now. A model with no entry keeps the harness's own default. Only a harness that takes a compaction point is offered."},
		{"orchs.append_system_prompt", "The file whose text orch puts in the header of every task it gives an agent, on every harness. A relative path resolves against this settings file's directory. Give a file path to use that file, or type the text: orch adds it as one more entry to the file in use, APPEND_SYSTEM.md beside this settings file by default. --clear drops every entry this level adds. orch settings prompt lists, adds, removes and clears entries. The project's file wins over the global one."},
		{"workers.verify_commands", "Commands a worker runs over the files it edited before it reports; a task that edits no file runs none. Write {cwd} (or {wincwd} for a Windows tool such as powershell.exe) for the agent's own directory; a fixed path is refused."},
		{"agents.env", "Env every agent launches with, merged under the harness and role env. The default turns off git's editor and credential prompts, which would hang an agent."},
		{"agents.writable_settings", "Settings an agent may write with orch settings. Change it per row: orch settings allow|disallow <key>, or a in the editor. Never lists itself."},
		{"queue.max_retries", "Maximum retries for queued tasks."},
		{"queue.dispatch_concurrency", "How many queued tasks the daemon dispatches at the same time."},
		{"logging.level", "Minimum level written to logs."},
		{"logging.slow_tool_ms", "How long one external tool command (a plexer's CLI) may run before the daemon logs it as slow, in milliseconds."},
		{"logging.stall_ms", "How long the daemon's event loop may stall before the daemon logs it, in milliseconds."},
		{"logging.stall_poll_ms", "How often the daemon looks at the sampled event-loop delay for a stall, in milliseconds."},
		{"retention.ended_agents_days", "Days to keep a gone agent's JSONL history under $ORCH_DIR/agents; none keeps it forever."},
		{"retention.ended_agent_rows_ms", "How long a gone agent stays in the store after it ends, in milliseconds, so orch status and orch result still name it. orch clean --all removes it at once."},
		{"retention.queue_days", "Days to retain settled queue tasks."},
		{"retention.events_days", "Days to retain events."},
		{"retention.runs_days", "Days to retain completed runs."},
		{"retention.outbox_days", "Days to retain delivered outbox messages. A message stays readable with orch message read for this long."},
		{"retention.control_outcomes_days", "Days to retain recorded control-command outcomes."},
		{"retention.logs_days", "Days to retain headless logs."},
		{"retention.sweep_interval_ms", "How often the daemon sweeps retained rows, in milliseconds."},
		{"questions.renag_ms", "How long an unanswered question waits before the daemon asks again, in milliseconds."},
		{"questions.renag_limit", "How many asking events the daemon emits before giving up."},
		{"monitor.on", "Agent states orch monitor shows; every other state stays on orch events. A message sent to you, from a worker or another orch, always shows."},
		{"monitor.summary_chars", "How many characters of an agent's report or a message an orch monitor or orch events line shows before it is cut. A message line is MESSAGE <code> from <name>: <text>; orch message read <code> prints all of a cut one."},
		{"monitor_tool.batch_ms", "How long the monitor tool collects a watched command's output lines into one message before it sends them to the agent, in milliseconds."},
		{"monitor_tool.max_events_per_minute", "How many messages one watched command may send the agent in a minute. A command that sends more is stopped, and the agent is told to watch it with a tighter filter."},
		{"monitor_tool.tail_lines", "How many of a watched command's latest output lines the monitor tool keeps for /monitors to show."},
		{"timeouts.wait_ms", "Wait timeout in milliseconds."},
		{"timeouts.adapter_command_ms", "Adapter command timeout in milliseconds."},
		{"timeouts.notify_ms", "Notification timeout in milliseconds."},
		{"timeouts.spawn_attach_ms", "How long spawn waits for every agent to come up (its bridge attached, or its start report landed), in milliseconds."},
		{"timeouts.spawn_attach_poll_ms", "How often spawn asks orchd which agents came up, in milliseconds."},
		{"timeouts.daemon_probe_ms", "How long a command waits for a busy orchd to answer before it gives up and does nothing, in milliseconds."},
		{"timeouts.acp_probe_ms", "How long doctor, or a restart that reopens a session on the binding, waits for an ACP binding to answer initialize before it counts the binding as not answering, in milliseconds."},
		{"timeouts.server_ready_ms", "How long orchd waits for a harness started in the server form to say its server is listening before the launch fails, in milliseconds."},
		{"timeouts.session_close_ms", "How long orchd waits for a session it holds to finish closing before it ends the session's process, in milliseconds."},
		{"servers.idle_ms", "How long orchd keeps a harness server it shares between agents running after the last agent on it is gone, in milliseconds."},
		{"servers.silence_ms", "How long a harness server's event stream may stay silent, heartbeats included, before orchd drops it and reconnects, in milliseconds."},
		{"servers.reconnect_ms", "How long orchd waits between attempts to reconnect a harness server's event stream, in milliseconds."},
		{"servers.backfill_messages", "How many of a session's latest messages orchd reads to catch up after its server's event stream comes back."},
		{"timeouts.abort_gap_ms", "Pause between the two Escape keys abort sends an agent's pane, in milliseconds."},
		{"timeouts.machine_ms", "How long doctor and setup wait on orchd to check, install and integrate on this machine, in milliseconds."},
		{"notify", "Where agent state changes are delivered. enter picks the sinks - sound (a ding on this machine), desktop, a plexer by its id (that plexer's own notifications), webhook (a URL), command (any command line you want) - space turns one on, e sets what it carries, w picks which states it fires on."},
		{"notification.position", "The screen corner a plexer shows an orch notification in: top-left, top-right, bottom-left or bottom-right."},
		{"notification.title_chars", "How many characters of an agent's report a desktop or plexer notification title shows before it is cut."},
		{"locked_commands.commands", "Commands that run one at a time machine-wide. orchd's tool gate runs each match through orch lock, which waits for the lock. A lock only keeps holders apart."},
		{"locked_commands.applies_to", "Who waits for locked_commands: " + slaveTerm + " (agents orch spawned), " + orchTerm + " (sessions orch did not spawn), or both. An agent outside it runs the command at once."},
		{"gated_commands", "Commands no agent runs without the human's approval. A match is refused until the human runs orch grant for that exact command. Empty by default: you choose every entry."},
		{"denied_commands.commands", "Commands an agent may never run, with no grant. A pattern matches only the whole command: bun test refuses the full suite, bun test <file> runs."},
		{"denied_commands.applies_to", "Who denied_commands refuses: " + slaveTerm + " (agents orch spawned), " + orchTerm + " (sessions orch did not spawn), or both. The human's own shell is never refused."},
		{"settings_file.typo_max_edits", "An unknown key in settings.json this many edits from a real key is a typo, and orch refuses the file. Any other unknown key is one another orch build wrote, newer or older, and this orch ignores it."},
		{"project.file", "Where a project keeps its own settings, relative to the project directory. A key there overrides this file, except an install-only key, which only this file may hold."},
		{"timeouts.lock_wait_ms", "How long an agent waits for a locked command's lock before it gives up, in milliseconds. The agent then does its other work and runs the command again later."},
		{"timeouts.lock_poll_ms", "How often orch lock asks orchd whether the lock is free, in milliseconds."},
		{"timeouts.reset_ready_ms", "How long reset waits for an agent to become ready, in milliseconds."},
		{"timeouts.reset_poll_ms", "How often orchd checks the state an agent reports while a verb waits on it: reset, wait, reload and restart. In milliseconds."},
		{"hosts", "Other machines orch runs agents on, by name. dest is user@host, the host an IP or a name; port when not 22; shell is wsl for a Windows host running orch inside WSL, windows for one running orch on Windows; orch_dir is ORCH_DIR there when not the default. orch host add writes these."},
		{"links.ssh_command", "The ssh client orch runs to reach a host. ssh.exe lets an orch in WSL use Windows OpenSSH."},
		{"links.ssh_keygen_command", "The program orch runs to make its own ssh key and read host key fingerprints."},
		{"links.ssh_keyscan_command", "The program orch runs to fetch a host's key when you add the host."},
		{"links.connect_timeout_s", "How long ssh waits to connect to a host before orch calls it offline, in seconds."},
		{"links.keepalive_interval_s", "How often ssh checks an idle link to a host is still there, in seconds."},
		{"links.keepalive_count", "How many unanswered ssh keepalives end a link to a host."},
		{"links.request_timeout_ms", "How long orch waits for a host to answer one request over its link, in milliseconds."},
		{"links.deliver_timeout_ms", "How long orchd keeps sending a request a linked host must do once, when the link drops or the host does not answer, before it says the outcome is not known, in milliseconds."},
		{"links.receipt_ttl_ms", "How long orchd remembers what it answered to a request a linked host sent to be done once, so the same request sent again gets the same answer, in milliseconds. Keep it above links.deliver_timeout_ms."},
		{"links.ping_interval_ms", "How often orchd asks each linked host to answer, which proves the link still carries traffic and records when the host was last seen, in milliseconds."},
		{"links.silence_timeout_ms", "How long a linked host may send nothing before orchd drops its link and redials, in milliseconds. Keep it above links.ping_interval_ms."},
		{"links.retry_floor_ms", "The base wait before orchd redials a host it could not reach, in milliseconds. Each failed dial doubles it, and each wait is a random time between half of it and all of it."},
		{"links.retry_cap_ms", "The longest wait between redials of a host that stays unreachable, in milliseconds."},
		{"links.retry_after_loss_ms", "The wait before the first redial of a host whose working link just dropped, in milliseconds."},
		{"links.retry_reset_after_ms", "How long a link must stay up before its redial waits start again from links.retry_floor_ms, in milliseconds."},
		{"links.resume_max_age_ms", "How long after a host last answered orchd still resumes its events from where it left off, in milliseconds. Past it, orchd reloads the state of its agents on that host instead."},
		{"spaces", "Named space paths."},
		{"daemon.tcp_port", "TCP port used by the daemon."},
		{"lock.retries", "How many times a settings write retries the lock before giving up."},
		{"lock.interval_ms", "Wait between lock retries, in milliseconds."},
		{"lock.stale_ms", "A lock file older than this is abandoned and removed. Milliseconds."},
		{"daemon.outbox_drain_ms", "How often the daemon retries queued writes whose agent has no bridge link, in milliseconds."},
		{"daemon.work_tick_ms", "How long the work loop waits with nothing to wake it before it sweeps retention and re-asks open questions, in milliseconds."},
		{"daemon.liveness_poll_ms", "How often the daemon checks each live agent's recorded process and publishes `exited` for a dead one, in milliseconds."},
		{"daemon.bridge_reconnect_ms", "How long an agent's bridge waits before it redials the daemon after the link drops, in milliseconds."},
		{"daemon.outbox_max_attempts", "How many delivery attempts a queued write gets before the daemon closes it as undeliverable."},
		{"daemon.report_timeout_ms", "How long a harness waits for orchd to accept a status or result report before dropping it, in milliseconds."},
		{"daemon.request_timeout_ms", "How long a client waits for orchd to answer a request before it gives up, in milliseconds."},
		{"daemon.reconnect_base_ms", "The first wait before a client reconnects its event subscription, in milliseconds."},
		{"daemon.reconnect_cap_ms", "The maximum wait before a client retries its event subscription, in milliseconds."},
		{"daemon.subscriber_queue_bytes", "How many bytes of events orchd queues for one subscriber that reads too slowly. Past it the subscriber is disconnected, and it resumes from the last event it took when it connects again."},
		{"daemon.harness_event_batch_ms", "How long a harness's extension gathers the events of its session before it reports them to orchd in one request, in milliseconds."},
		{"daemon.harness_event_chars", "How many characters of one harness event's summary orchd keeps. `orch events` shows that much."},
		{"pty.scrollback_lines", "Lines of scrollback orchd keeps for each agent it holds in a PTY. An attach shows this much history."},
		{"pty.cols", "Columns of the PTY orchd starts a held agent in, until a viewer resizes it."},
		{"pty.rows", "Rows of the PTY orchd starts a held agent in, until a viewer resizes it."},
		{"pty.term", "The terminal type a held agent sees as TERM."},
		{"attach.queue_bytes", "How many bytes of an agent's output orchd queues for one orch attach viewer that reads too slowly. Past it the backlog is dropped and the viewer gets a fresh screen once it catches up."},
		{"attach.detach_key", "The key that detaches orch attach from an agent, which keeps running: ctrl- and one of a-z @ [ \\ ] ^ _."},
		{"grants.key_name", "The name the signer keeps your key under. Change it only to keep two orch installs' keys apart; the enrolled signer keeps the name it was made with."},
		{"grants.challenge_ttl_ms", "How long a grant's challenge stays good for garm to sign, in milliseconds."},
		{"grants.call_timeout_ms", "How long orchd waits for one answer from garm, orch's grant system, in milliseconds."},
		{"grants.approval_ttl_ms", "How long an approved grant stays spendable, in milliseconds."},
		{"update.check", "Whether orch doctor checks the registry for a newer orch on your channel."},
		{"update.channel", "Which orch releases orch update installs: stable only, or beta, which also takes a stable release newer than the newest beta."},
		{"update.registry_url", "The npm registry orch checks for new releases and installs them from."},
		{"update.fetch_timeout_ms", "How long one release check waits for the registry, in milliseconds."},
		{"update.install_command", "The command that installs an orch release, before the package name and version; orch update runs it."},
		{"update.install_timeout_ms", "How long orch update lets the install command run before it gives up, in milliseconds."},
		{"doctor.unclaimed_after_ms", "How long after spawn an agent may stay unclaimed before doctor reports it. Milliseconds."},
		{"tiling.first_split", "Direction used for the first pane split."},
		{"worktrees.provider", "The tool that makes agent worktrees: git, or worktrunk for its location template and hooks."},
		{"worktrees.branch_prefix", "What every agent's worktree branch starts with. The rest is the agent's name."},
		{"worktrees.directory", "Where the git provider puts worktrees, under the repository root."},
		{"worktrees.worktrunk_commands", "How to run worktrunk, first one found wins: a name on PATH, a path, or a command with arguments such as git wt. WORKTRUNK_BIN beats this list. A shell alias is invisible to orch, so write out what it runs."},
		{"worktrees.copy_ignored", "Whether each new worktree gets the gitignored files .worktreeinclude names. No such file copies nothing. Turn it off when your worktrunk hooks do this."},
		{"worktrees.timeout_ms", "How long one worktree command may run, hooks included, in milliseconds."},
		{"counts.tail", "How many session entries orch tail shows without -n."},
		{"counts.peek", "How many screen lines orch peek shows without -n."},
		{"council.directory", "Where councils keep their files, under the directory a council is convened from. Each council has a directory there named for it."},
		{"council.scale", "What a council member scores out of. A score is a whole number from 0 to this."},
		{"council.stop", "When a council stops. rounds, the default, runs council.rounds rounds: a hard stop on token use. score runs until a round's mean reaches council.target_score, or fails to rise for council.patience + 1 rounds in a row. A round past the stop is refused."},
		{"council.rounds", "How many rounds a council runs when council.stop is rounds."},
		{"council.target_score", "The mean a round reaches to stop the council when council.stop is score. A number from 1 to council.scale."},
		{"council.patience", "How many rounds in a row a council's mean may fail to rise before it stops, when council.stop is score. 0 stops it at the first round without a rise."},
		{"council.context", "Whether a council member keeps its conversation between rounds. keep: it remembers every round. fresh: orch clears its session before round 2 and each round after; a member whose harness cannot clear is refused that round."},
		{"council.models", "Who sits on a council, by harness: one member per model, each with its thinking level, {\"<harness>\": [\"<model>:<level>\"]}. orch council convene launches this lineup when it names no member. A model with no level runs at the thinking default. Convene refuses a model that harness's models.allowed leaves out."},
		{"skills.install", "Whether orch installs packaged skills."},
		{"skills.store", "Directory holding the real skill files. The cross-harness standard is ~/.agents/skills."},
		{"skills.link", "Harness skill directories orch symlinks into the store."},
	}
}

// readOnlyKeys are the declared settings orch will not rewrite: runtime names how orch itself is
// executed, so changing it from inside a running orch is not honourable.
var readOnlyKeys = []string{"runtime"}

// SETTINGS_REGISTRY is every setting orch declares, in display order, with its one-line help. It is
// built once when the package loads: a declaration that cannot be built panics, as the TypeScript
// module throws when it loads.
var SETTINGS_REGISTRY []types.SettingSpec

// settingRows are the declared settings with the writers behind them, in the same order.
var settingRows []settingRow

func init() {
	helps := settingHelps()
	rows := make([]settingRow, 0, len(helps))
	specs := make([]types.SettingSpec, 0, len(helps))
	for _, entry := range helps {
		group, _, _ := strings.Cut(entry.key, ".")
		row, err := buildSettingRow(entry.key, group, entry.help, !slices.Contains(readOnlyKeys, entry.key), writerFor(entry.key), clearerFor(entry.key))
		if err != nil {
			panic(err)
		}
		rows = append(rows, row)
		specs = append(specs, row.spec)
	}
	settingRows = rows
	SETTINGS_REGISTRY = specs
}

// findSettingRow finds one declared setting, or reports that none is declared under the key.
func findSettingRow(key string) (settingRow, bool) {
	for _, row := range settingRows {
		if row.spec.Key == key {
			return row, true
		}
	}
	return settingRow{}, false
}

// registeredRow finds one declared setting or fails with a plain settings error.
func registeredRow(key string) (settingRow, error) {
	row, found := findSettingRow(key)
	if !found {
		return settingRow{}, fmt.Errorf("unknown setting %s", jsonText(key))
	}
	return row, nil
}

// RegisteredSetting finds one declared setting or fails with a plain settings error.
func RegisteredSetting(key string) (types.SettingSpec, error) {
	row, err := registeredRow(key)
	if err != nil {
		return types.SettingSpec{}, err
	}
	return row.spec, nil
}

// WriteRegisteredSetting persists a value through the declaration that owns the setting. The value is
// read as its JSON form, so a typed Go value and a value decoded from a file take the same path.
func WriteRegisteredSetting(manager types.SettingsManager, key string, value any) error {
	row, err := registeredRow(key)
	if err != nil {
		return err
	}
	if row.write == nil {
		return fmt.Errorf("%s is read-only", key)
	}
	shaped, err := jsonShaped(value)
	if err != nil {
		return err
	}
	return row.write(context.Background(), manager, shaped)
}

// ClearRegisteredSetting clears a setting through its declaration: most keys leave settings.json so the
// next level wins. A read-only setting has no clear and is refused.
func ClearRegisteredSetting(manager types.SettingsManager, key string) error {
	row, err := registeredRow(key)
	if err != nil {
		return err
	}
	if row.clear == nil {
		return fmt.Errorf("%s is read-only", key)
	}
	return row.clear(context.Background(), manager)
}
