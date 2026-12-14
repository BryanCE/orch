packages/orch-go/internal/settings/read.go:245: from types.SettingsFile, declared packages/orch-go/internal/types/settings-file.gen.go:35, to map[string]any: still there
Fields differ: SettingsFile has generated typed fields including runtime, enabled, defaults, fleet, mail, models, workers, orchs, agents, queue, logging, retention, lock, questions, monitor, timeouts, servers, notification, commandRule, settingsFile, project, host, links, daemon, pty, attach, doctor, grants, update, tiling, worktrees, counts, council, skills; map has arbitrary string keys and any values.
packages/orch-go/internal/settings/read.go:317: from map[string]any, to types.OrchSettings, declared packages/orch-go/internal/types/settings-values.gen.go:9: still there
Fields differ: OrchSettings has generated typed sections and omits runtime and enabled; map has arbitrary string keys and any values.
packages/orch-go/internal/settings/project.go:137-150: from types.OrchSettings and settings.ProjectSettingsFile, declared packages/orch-go/internal/types/settings-values.gen.go:9 and packages/orch-go/internal/settings/project.go:22, to map[string]json.RawMessage: still there
Fields differ: both source structs have their declared typed settings sections; the intermediate map has arbitrary string keys and RawMessage values.
packages/orch-go/internal/settings/project.go:169: from map[string]json.RawMessage, to types.OrchSettings, declared packages/orch-go/internal/types/settings-values.gen.go:9: still there
Fields differ: OrchSettings has generated typed sections; the map has arbitrary string keys and RawMessage values.
packages/orch-go/internal/settings/write.go:59: from any, to any: gone
Fields differ: same fields.
packages/orch-go/internal/settings/write.go:85: from map[string]any, to types.SettingsFile, declared packages/orch-go/internal/types/settings-file.gen.go:35: still there
Fields differ: SettingsFile has generated typed fields; map has arbitrary string keys and any values.
packages/orch-go/internal/settings/write.go:331,532,574: from JSON text or repair.Value, to generic JSON values: gone
Fields differ: same fields.
packages/orch-go/internal/settings/registry.go:149: from types.OrchSettings, declared packages/orch-go/internal/types/settings-values.gen.go:9, to any: still there
Fields differ: OrchSettings has generated typed sections; any holds the JSON-shaped maps, slices, scalars and nil.
packages/orch-go/internal/settings/registry.go:231-252: from map[string]any, to types.NotifyEntry, declared packages/orch-go/internal/types/settings-schema.go:11: still there
Fields differ: NotifyEntry has typed fields name, command, args, env, and timeout; map has arbitrary string keys and any values.
packages/orch-go/internal/agent/read.go:412-422: from any, to orchd.JsonValue, declared packages/orch-go/internal/orchd/orchd.gen.go:7406: still there
Fields differ: JsonValue is the generated JSON union with kind and typed variant values; any has no declared fields or JSON tags.
packages/orch-go/internal/acp/session.go:417-421: from acpgo.RequestPermissionResponse, to orchd.QuestionOption: gone
Fields differ: same fields.
packages/orch-go/internal/commands/logs.go:100-107: from orchd.AgentReading, declared packages/orch-go/internal/orchd/orchd.gen.go:4687, to the local reading struct at packages/orch-go/internal/commands/logs.go:103: still there
Fields differ: AgentReading is a generated tagged union; the local struct has only Records []orchd.LogRecord with json tag records.
packages/orch-go/internal/hosts/link/link.go:734-741: from orchd.ScreenChunk, declared packages/orch-go/internal/orchd/orchd.gen.go:10717, to the local envelope struct at packages/orch-go/internal/hosts/link/link.go:738: still there
Fields differ: ScreenChunk is a generated tagged union; the local struct has only Kind string with json tag kind.
packages/orch-go/internal/daemon/server/handlers/lifecycle.go:449-466: from map[string]any, to types.NotifyEvent, declared packages/orch-go/internal/types/notify.go:35: still there
Fields differ: NotifyEvent is the generated tagged union; the map has arbitrary string keys and any values.
packages/orch-go/internal/adapters/claude.go:532-538: from *schema.Value, declared in packages/orch-go/internal/schema, to map[string]any, then back to *schema.Value: still there
Fields differ: schema.Value is the schema tree type; map has arbitrary string keys and any values.
