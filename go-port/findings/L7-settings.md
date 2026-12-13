# L7 — Settings

## Parsing and filling defaults

`parseSettingsText` (`packages/orch/src/settings/read.ts:80-88`):
```ts
export function parseSettingsText(text: string, file: string): ParsedSettings {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch (error: unknown) {
    throw new Error(`${file}: expected valid JSON, found ${errorMessage(error)}`);
  }
  return parseSettingsRoot(parsed, file);
}
```

The validated-file-to-full-settings function is `settingsFromFile` (`packages/orch/src/settings/read.ts:192-199`):
```ts
export function settingsFromFile(file: string, root: SettingsFile): OrchSettings {
  requireEnabledComposition(file, root);
  return {
    runtime: root.runtime,
    enabled: { adapters: root.enabled?.adapters ?? [], backends: root.enabled?.backends ?? [] },
    ...settingsValues(root),
  };
}
```

The default-filling functions are `merged` and `settingsValues` (`packages/orch/src/settings/read.ts:134-189`):
```ts
function merged<K extends MergedSection>(root: Partial<SettingsFile>, key: K) {
  return { ...SETTINGS_DEFAULTS[key], ...root[key] };
}

export function settingsValues(root: Partial<SettingsFile>): Omit<OrchSettings, "runtime" | "enabled"> {
  return {
    defaults: {
      models: {},
      ...merged(root, "defaults"),
      forms: { ...SETTINGS_DEFAULTS.defaults.forms, ...root.defaults?.forms },
      extensions: { ...SETTINGS_DEFAULTS.defaults.extensions, ...root.defaults?.extensions },
    },
    fleet: { max_agents_total: undefined, max_agents_per_space: {}, ...merged(root, "fleet") },
    mail: merged(root, "mail"),
    models: { allowed: root.models?.allowed ?? {}, preferred: root.models?.preferred ?? {} },
    workers: { allow_tools: [], verify_commands: [], ...merged(root, "workers") },
    orchs: merged(root, "orchs"),
    agents: merged(root, "agents"),
    queue: merged(root, "queue"),
    retention: merged(root, "retention"),
    lock: merged(root, "lock"),
    questions: merged(root, "questions"),
    monitor: merged(root, "monitor"),
    monitor_tool: merged(root, "monitor_tool"),
    logging: merged(root, "logging"),
    timeouts: merged(root, "timeouts"),
    servers: merged(root, "servers"),
    notify: root.notify ?? [],
    notification: merged(root, "notification"),
    locked_commands: merged(root, "locked_commands"),
    gated_commands: root.gated_commands ?? SETTINGS_DEFAULTS.gated_commands,
    denied_commands: merged(root, "denied_commands"),
    settings_file: merged(root, "settings_file"),
    project: merged(root, "project"),
    hosts: root.hosts ?? {},
    links: merged(root, "links"),
    spaces: root.spaces ?? {},
    daemon: merged(root, "daemon"),
    pty: merged(root, "pty"),
    attach: merged(root, "attach"),
    doctor: merged(root, "doctor"),
    grants: merged(root, "grants"),
    update: merged(root, "update"),
    tiling: merged(root, "tiling"),
    worktrees: merged(root, "worktrees"),
    counts: merged(root, "counts"),
    council: merged(root, "council"),
    skills: merged(root, "skills"),
  };
}
```

`SETTINGS_DEFAULTS` is the source of defaults (`packages/orch/src/settings/schema.ts:86-120`); `TunedSettings` is explicitly the keys with defaults (`schema.ts:84`). The export generator builds a required tuned schema for each default key from the file schema, retaining record shapes (`packages/orch/scripts/protocol/export.ts:40-68`). `x-orch-settings-defaults` exports `SETTINGS_DEFAULTS` (`export.ts:162-168`; OpenAPI `packages/orch/protocol/openapi.json:27435`).

## Project merge

`mergeProjectSettings` (`packages/orch/src/settings/project.ts:77-91`):
```ts
export function mergeProjectSettings(file: string, install: OrchSettings, project: ProjectSettingsFile): OrchSettings {
  requireEnabledComposition(file, { schemaVersion: SETTINGS_SCHEMA, runtime: install.runtime, enabled: install.enabled, defaults: project.defaults });
  return {
    ...install,
    defaults: { ...install.defaults, ...project.defaults },
    fleet: { ...install.fleet, ...project.fleet },
    models: { ...install.models, ...project.models },
    workers: { ...install.workers, ...project.workers },
    orchs: { ...install.orchs, ...project.orchs },
    locked_commands: { ...install.locked_commands, ...project.locked_commands },
    worktrees: { ...install.worktrees, ...project.worktrees },
    council: { ...install.council, ...project.council },
  };
}
```

Rule: each project section is shallow-merged over the install section; an omitted project key retains install value, while a supplied key replaces that value (`project.ts:77-91`). Thus a scalar replaces a scalar, an array replaces the whole array (no concatenation), and a record-valued key replaces the whole record (not a recursive merge). Object sections merge one level by key; they do not recursively merge nested values. `defaults.forms` and `defaults.extensions` are specially merged over built-in defaults while producing install settings (`read.ts:146-151`), not recursively merged by the project merge.

Install-only keys are defined by `INSTALL_ONLY_SECTIONS`, `INSTALL_ONLY_FLEET`, and assembled as `INSTALL_ONLY_KEYS` in `packages/orch/src/settings/schema.ts:442-474`. The sections are `runtime, enabled, skills, project, settings_file, daemon, links, hosts, servers, lock, retention, logging, doctor, grants, update, timeouts, queue, pty, attach, notify, notification, monitor, monitor_tool, counts, tiling, spaces, mail, questions, gated_commands, denied_commands, agents`; install-only fleet keys are `fleet.max_agents_total`, `fleet.max_agents_per_space`, `fleet.min_free_memory_mb`, `fleet.cross_space`. The raw-project check walks root and one nested level (`project.ts:40-48`); the project schema omits those sections and fleet keys (`schema.ts:476-481`).

## Which project is used

A CLI service is initialized with `projectViewSettingsManager(projectRoot(), ...)` (`packages/orch/src/commands/index.ts:208`). `projectRoot()` selects `process.env.ORCH_PROJECT ?? process.cwd()` (`packages/orch/src/util.ts:238-240`); `projectViewSettingsManager` reads that directory's project settings (`packages/orch/src/settings/manager.ts:75-96`). For settings-session calls, `projectDirectoryOf` returns null for install scope or the manager's project scope directory (`packages/orch/src/commands/settings-session.ts:24-26`), which is sent as the requested project (`settings-session.ts:57-62`).

For an agent, orchd uses the recorded project first (`packages/orch/src/daemon/server/spawn/project.ts:8-12`); otherwise `agentProjectDirectory` uses the agent view's `spawnedBy` and `environment.cwd` to determine the shared project (`packages/orch/src/daemon/server/project-settings.ts:9-17`, `spawn/project.ts:15-22`). Null means install-only settings. `agentProjectSettings` passes the result to `settingsFor` (`project-settings.ts:20-24`); orchd wires `settingsForProjects(client.settings)` (`packages/orch/src/daemon/server/orchd.ts:114`).

## Missing, empty, invalid JSON, and schema failures

- Missing install settings: `readSettingsFile` returns `null` on `ENOENT` (`packages/orch/src/settings/read.ts:91-100`). Asking the manager for current settings throws exactly: `"${file} does not exist - orch has no built-in settings and does nothing by default.\nRun: orch setup"` (`read.ts:202-204`; manager call at `settings/manager.ts:27-31`).
- Empty file: JSON parsing fails; the message is `${file}: expected valid JSON, found ${errorMessage(error)}` (`read.ts:80-88`). For an empty input, the runtime parse error is `Unexpected end of JSON input`.
- Non-JSON text: same prefix/template, with the runtime's JSON parse error substituted (`read.ts:80-88`).
- Schema failure: `invalidSettingsError` specializes old schema version, missing/unsupported runtime, and unknown provider IDs; otherwise it throws `${file}: this settings file has invalid values:\n${z.prettifyError(error)}\nFix those keys by hand, or re-record the file with: orch setup` (`read.ts:42-60`). Missing runtime says `${file}: has no top-level "runtime" key, so orch does not know which JS runtime to run its harness shims under. Accepted values: ${ORCH_RUNTIMES.join(", ")}.\nRun: orch setup` (`read.ts:48-54`). Other specialized schema messages are constructed at `read.ts:44-57`.

## Go representation and key parity

`packages/orch-go/internal/orchd/orchd.gen.go` contains no `TunedSettings` declaration (search for `TunedSettings` found no match); the only generated settings representation in the named Go files is `SettingsDefaultsJSON` in `constants.gen.go:19-20`. Consequently there is no Go `TunedSettings` key set to compare, and no Go `TunedSettings` record/union type representation to describe. OpenAPI does contain `components.schemas.TunedSettings` (`packages/orch/protocol/openapi.json:21086`), and its record and union shapes are represented in that JSON Schema, but the named Go file does not declare them.

## daemon.request_timeout_ms

Defined in the defaults as `daemon.request_timeout_ms: 5_000` (`packages/orch/src/settings/schema.ts:105`); its positive-integer optional schema is at `schema.ts:330` and its help text at `packages/orch/src/settings/registry.ts:299`. CLI reads of this setting found in source:

- `packages/orch/src/agent/daemon-client.ts:45` — `requestOnce` timeout.
- `packages/orch/src/commands/status/live.ts:136` — event subscription timeout.
- `packages/orch/src/commands/spawn/report.ts:181,225` — confirmation/wait helpers.
- `packages/orch/src/commands/self.ts:22` — session registration.
- `packages/orch/src/commands/events.ts:324` — event command timeout.
- `packages/orch/src/commands/daemon.ts:77,105,239` — daemon operations/reload.
- `packages/orch/src/commands/queue.ts:109` — enqueue RPC timeout.
- `packages/orch/src/adapters/claude-plugin.ts:70` — settings exposed to the Claude plugin.
