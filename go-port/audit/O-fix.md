# Output schemas: what the export refuses

Each line is one complaint of `bun run protocol` after wave 14, as the export printed it. `__schemaN` is a schema with no id.

- /$defs/SettingsNotifyOutput/items/oneOf/0/properties/id has no description: .describe() it
- /$defs/SettingsNotifyOutput/items/oneOf/0/properties/on has no description: .describe() it
- a shape used at /properties/methods/properties/doctor/properties/result, /$defs/DoctorOutput has no name: give it .meta({ id }) where it is declared
- a shape used at /properties/methods/properties/self/properties/result, /$defs/__schema1304 has no name: give it .meta({ id }) where it is declared
- a shape used at /properties/methods/properties/orchs/properties/result, /$defs/OrchsOutput has no name: give it .meta({ id }) where it is declared
- a shape used at /$defs/EventsOutput/allOf/1, /$defs/StreamEvent/allOf/1, /$defs/MonitorOutput/allOf/1 has no name: give it .meta({ id }) where it is declared
- the enum at /properties/methods/properties/space-create/properties/result/properties/home, /$defs/__schema1349 is declared more than once: declare it once in src/protocol/enums.ts
- the enum at /properties/methods/properties/space-rename/properties/result/properties/home, /$defs/__schema1361 is declared more than once: declare it once in src/protocol/enums.ts
- the enum at /properties/methods/properties/space-delete/properties/result/properties/home, /$defs/__schema1352 is declared more than once: declare it once in src/protocol/enums.ts
- the enum at /$defs/PaneAnswerReason, /$defs/__schema1317 is declared more than once: declare it once in src/protocol/enums.ts
- the enum at /$defs/ChromeState, /$defs/__schema1431 is declared more than once: declare it once in src/protocol/enums.ts
- the enum at /$defs/__schema569/properties/mode, /$defs/__schema1409 is declared more than once: declare it once in src/protocol/enums.ts
- the same object shape is written out at /$defs/StatusRow, /$defs/__schema1445: name it once with .meta({ id }) and use it

## How each kind is fixed

Files: `packages/orch/src/protocol/output/*.ts` and the command files that use what you change. No Go.
- `a shape used at …/methods/…/<method>/…/result, /$defs/<X>Output has no name`: the output constant puts
  a second id on a method's result. Delete that output constant. The verb prints the method's result
  unchanged: in the command, type the value `ResultOf<"<method>">` (from `src/protocol/methods.ts`).
  Where the complaint names `__schemaN` and no output id, an output schema restates the method's result
  shape: use the result schema itself (`RPC_RESULTS["<method>"]`) or delete the output constant.
- `the enum at … is declared more than once`: an output file writes `z.enum([...])` or a union of
  literals that `packages/orch/src/protocol/enums.ts` or a shapes file already declares. Import the
  declared one. Grep the values to find it.
- `the same object shape is written out at /$defs/<Name>, /$defs/__schemaN`: an output file restates
  `<Name>`. Import the schema with that id and use it.
- `…/SettingsNotifyOutput/items/… has no description`: `SETTINGS_NOTIFY_OUTPUT` wraps the settings file's
  entry schema, which is not a protocol schema. Grep `packages/orch/src/protocol/` for the notify entry
  the protocol already states (`NotifyEntry`, `notify`); use it if the verb writes that shape. If the
  protocol has none, declare `SETTINGS_NOTIFY_ENTRY_OUTPUT` in `output/settings.ts` as a tagged union on
  the entry's `id`, one named variant per sink with every property described, and type the command by it.
- `a shape used at /$defs/EventsOutput/allOf/1, /$defs/StreamEvent/allOf/1, /$defs/MonitorOutput/allOf/1
  has no name`: `EVENTS_OUTPUT` and `MONITOR_OUTPUT` are `STREAM_EVENT` under new ids. Delete both
  constants: the verbs print `StreamEvent`, a protocol schema.
Report each complaint as `fixed: <what you did>` or `left: <why>`.
