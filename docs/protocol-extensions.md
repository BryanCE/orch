The file at `packages/orch/protocol/openapi.json` is orch's protocol written as an OpenAPI 3.2.1 document, produced by `packages/orch/scripts/protocol/export.ts` from the zod schemas in `packages/orch/src/protocol/`. A stock OpenAPI generator ignores every key listed here, because each one starts with `x-orch-` and OpenAPI treats the `x-` prefix as an extension.

Nine keys sit at the root of the document, and three keys sit inside schema nodes. The root keys are `x-orch-methods`, `x-orch-constants`, `x-orch-errors`, `x-orch-settings-defaults`, `x-orch-session-env`, `x-orch-checks`, `x-orch-framing`, `x-orch-host-link` and `x-orch-cli`. The schema keys are `x-orch-check`, `x-orch-nonoptional` and `x-orch-pattern-message`.

Counts from the current document: `x-orch-check` 312 times, `x-orch-pattern-message` 10 times, `x-orch-nonoptional` 4 times, and each root key once.

Every key below is read by the Go code under `packages/orch-go/`. Every key is written by the TypeScript code under `packages/orch/`. The Go validator in `internal/schema` and the Go generator in `internal/apigen` both read the document, and the reader list for each key names both.

## Root sections

### x-orch-methods

It holds each method's line-protocol shape: `params`, `result` and `paramsOptional`. A method that takes no params has `params` set to `{"type": "null"}`. A `result` is a reference to a component under `#/components/schemas/`, and a method whose result is written in place carries that schema directly.

```json
  "x-orch-methods": {
    "daemon-status": {
      "params": {
        "type": "null"
      },
      "result": {
        "$ref": "#/components/schemas/DaemonStatusResult"
      },
      "paramsOptional": false
    },
```

A port must build its request and reply types from this section, not from the REST paths. A request may leave out its params only when `paramsOptional` is `true`, so a port that ignores the flag rejects valid requests from methods that take optional params, or accepts requests that must carry them. A port that ignores the `null` params shape gives a method with no arguments a params type it never sends.

Written by `lineSchemas()` in `packages/orch/scripts/protocol/export.ts`. Its result goes into the `extensions` object that `exportProtocol()` builds, and `openApiDocument()` in `packages/orch/scripts/protocol/openapi.ts` spreads that object at the document root. Read by `WireFiles()` in `packages/orch-go/internal/apigen/method-types.go`, which generates the params and result types of the wire package, and by `Load()` in `packages/orch-go/internal/schema/validate.go`, which stores `paramsOptional`, `params` and `result` per method.

### x-orch-constants

It holds groups of string constants. Each group is an object whose keys are constant names. The groups are `orchHome`, `daemonFiles`, `contentTypes`, `settingsFiles`, `network`, `storeFiles`, `http`, `launch`, `agentId` and `presenceFiles`. Each group's keys are listed in the excerpt below. `orchHome` holds `env` and `directory`, `daemonFiles` holds the five file names orchd writes, and `contentTypes` holds `lines` and `json`. `presenceFiles` holds the string schema number and the status and append-only history file names.

```json
  "x-orch-constants": {
    "orchHome": {
      "env": "ORCH_DIR",
      "directory": ".orch"
    },
    "daemonFiles": {
      "registration": "orchd.registration",
      "lock": "orchd.lock",
      "socket": "orchd.sock",
      "port": "orchd.port",
      "token": "orchd.token"
    },
```

A port must take every file name, environment variable, content type, header name and the agent id pattern from this section. The agent id pattern is a regular expression source string, so the port compiles it as written. A port that hardcodes these values drifts from orchd when one changes, and a port that ignores `agentId.pattern` accepts ids orchd refuses.

Written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, from `ORCH_HOME`, `DAEMON_FILES`, `CONTENT_TYPES`, `SETTINGS_FILE`, `LOOPBACK_HOST`, `STORE_FILE`, `CALLER_HEADER`, `LAUNCH_ENV` and `AGENT_ID_PATTERN`. Read by `constantsSource()` in `packages/orch-go/internal/apigen/apigen.go`, which writes each entry as a Go constant named by its group and key, for example `AgentIDPattern` and `DaemonFilesSocket`, into `packages/orch-go/internal/orchd/constants.gen.go`.

### x-orch-errors

It holds two tables. `statusByCode` maps each error code to the HTTP status a REST call answers it with. `methodsByCode` lists the methods that answer a code only some methods answer. A code with no entry in `methodsByCode` is answered by every method.

```json
  "x-orch-errors": {
    "statusByCode": {
      "INVALID_REQUEST": 400,
      "METHOD_NOT_FOUND": 404,
      "UNKNOWN_AGENT": 404,
      "IDENTITY_REQUIRED": 403,
      "MONITOR_ARMED": 409
    },
    "methodsByCode": {
      "MONITOR_ARMED": [
        "subscribe-events"
      ]
    }
  },
```

A port must map each error code to its status from `statusByCode`, and must limit a code in `methodsByCode` to the methods it names. A port that ignores the table answers with the wrong status, and it can answer `MONITOR_ARMED` from a method that never raises it.

Written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, from `STATUS_BY_CODE` and `METHOD_ERROR_CODES` in `packages/orch/src/protocol/http.ts`. Read by `constantsSource()` in `packages/orch-go/internal/apigen/apigen.go`, which generates `StatusByCode` and `MethodsByCode`, and by the Go protocol package in `packages/orch-go/internal/protocol/http.go`, which uses them.

### x-orch-settings-defaults

It holds `SETTINGS_DEFAULTS`: each settings section as an object, with the value every setting takes when `settings.json` leaves it out. The keys are the settings keys themselves, so a port reads the same names as the file.

```json
  "x-orch-settings-defaults": {
    "fleet": {
      "max_agents_per_pack": 10,
      "max_agents_per_tab": 4,
      "max_depth": 1,
      "min_free_memory_mb": 2048,
      "worker_peer_tools": false,
      "cross_space": false
    },
    "mail": {
      "to_spawner": "prompt-unless-focused",
      "to_worker": "prompt",
```

A port must use these values for every setting that `settings.json` leaves out. A port that ignores the section must carry its own defaults, and those copies drift from the TypeScript side the first time a default changes.

Written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, from `SETTINGS_DEFAULTS` in `packages/orch/src/settings/schema.ts`. Read by `constantsSource()` in `packages/orch-go/internal/apigen/apigen.go`, which compacts it into the `SettingsDefaultsJSON` string, and by `packages/orch-go/internal/settings/read.go` and `packages/orch-go/internal/settings/schema.go`, which unmarshal that string.

### x-orch-session-env

It holds one entry per harness, in the order a caller's session is looked for. Each entry has `harness`, `marker`, `sessionId` and `sessionPid`. The `marker` is an environment variable whose presence names the harness. `sessionId` and `sessionPid` are environment variables that hold the session token and the process id. An empty string means the harness exports no such variable.

```json
  "x-orch-session-env": [
    {
      "harness": "pi",
      "marker": "PI_CODING_AGENT",
      "sessionId": "PI_SESSION_ID",
      "sessionPid": ""
    },
    {
      "harness": "omp",
      "marker": "OMP_SESSION_ID",
```

A port must keep the array order, because the first harness whose marker is set is the one that owns the session. A port that reorders the entries can attribute a caller to the wrong harness, and a port that reads `""` as a variable name looks up an empty key.

Written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, from `harnessSessionEnvs()` in `packages/orch/src/shared/session-env.ts`, with each `null` field written as `""`. Read by `constantsSource()` in `packages/orch-go/internal/apigen/apigen.go`, which generates `SessionEnvs`, and by `HarnessSessionEnvs()` in `packages/orch-go/internal/shared/session/session-env.go`.

### x-orch-checks

It holds the named checks that JSON Schema cannot state, each with a `name` and, when the check has one, a `message`. The document lists three entries: `non-blank` with the message `must not be blank`, `empty-is-absent` with no message, and `host-id` with the message `must be a host id`.

```json
  "x-orch-checks": [
    {
      "name": "non-blank",
      "message": "must not be blank"
    },
    {
      "name": "empty-is-absent"
    },
    {
      "name": "host-id",
      "message": "must be a host id"
    }
  ],
```

A port must run each check that a schema node names under `x-orch-check` and must report the `message` it finds here. A port that skips the checks accepts a whitespace-only string where zod refuses it, accepts a host id with surrounding whitespace, and keeps an empty string where zod drops it as absent. A check that has no message here keeps the port's own message, so a port must handle an absent `message` field.

Written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, from `Object.values(SCHEMA_CHECKS)` in `packages/orch/src/protocol/shapes/text.ts`. Read by `Load()` in `packages/orch-go/internal/schema/validate.go`, which builds the map from check name to message. The Go generator copies the array unchanged into `schemas.gen.json` in `schemasJSON()` in `packages/orch-go/internal/apigen/schemas.go`.

### x-orch-framing

It holds the socket line framing: UTF-8 encoding, newline delimiter, and one JSON value per line.

```json
  "x-orch-framing": {
    "encoding": "utf-8",
    "delimiter": "\n",
    "unit": "one JSON value per line"
  }
```

A port writes and reads each socket message using this encoding and delimiter.

Written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, from `SOCKET_FRAMING` in `packages/orch/src/protocol/lines.ts`. Read by socket clients that exchange protocol lines.

### x-orch-host-link

It holds the host link's remote command as argv after the host, and the line order of its handshake. Each handshake step names its sender and the protocol line schema it sends.

```json
  "x-orch-host-link": {
    "command": ["host", "serve"],
    "handshake": [
      { "from": "dialer", "sends": "RequestLine" },
      { "from": "server", "sends": "ReplyLine" }
    ]
  }
```

A port runs this command over SSH and follows the declared handshake order: the dialer sends its request, then the server sends its reply carrying the greeting. The greeting and the link state schemas are under `hosts` in the protocol root.

Written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, from `HOST_LINK` in `packages/orch/src/protocol/shapes/host.ts`. Read by ports that implement the host link.

### x-orch-cli

It holds the command line as the registry declares it: `commands`, each with `name`, `section`, `summary`, `flags` and, when present, `help`; `globalFlags`; and `exitCodes`, each with a name, numeric code and meaning. Each flag has `name`, `arity` and `help`.

```json
  "x-orch-cli": {
    "commands": [
      {
        "name": "status",
        "section": "observe",
        "summary": "Fleet table with cost and context. The default command.",
        "flags": [
          {
            "name": "--capacity",
            "arity": "none",
            "help": "Print only the capacity line."
          },
```

A port builds its help output and its argument parser from this section. A command's `help` names its packaged Markdown file. `exitCodes` gives the meaning of the process statuses the CLI assigns. A port that ignores this section documents and parses a command line that differs from the one orchd's own CLI declares, or reports a status with the wrong meaning.

Written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, from `COMMANDS` and `GLOBAL_FLAGS` in `packages/orch/src/commands/registry.ts`, parsed through `COMMAND_SPEC` and `FLAG_SPEC` in `packages/orch/src/protocol/cli.ts`, and from `EXIT_CODES` in the same protocol module. Help paths are checked against `packages/orch/help/`. Read by `constantsSource()` in `packages/orch-go/internal/apigen/apigen.go`, which stores the section compacted as the `CLIJSON` string, and by `packages/orch-go/internal/orchd/cli.go`, which decodes `CLIJSON` once and panics when it does not decode.

## Schema keywords

### x-orch-check

A string keyword on a schema node. Its value names a check from `x-orch-checks`, or a check that the Go settings loader registers under the same name. The values in the current document are `non-blank` 300 times, `empty-is-absent` 8 times, `host-id` once, `command-pattern` twice and `relative-path` once.

```json
          "space": {
            "description": "The space the agent belongs to, when it has one.",
            "type": "string",
            "x-orch-check": "empty-is-absent"
          },
```

```json
      "HostId": {
        "type": "string",
        "minLength": 1,
        "x-orch-check": "host-id",
        "description": "A host id off the wire: checked here, a `HostId` from here on."
      },
```

A port must run the named check after the JSON Schema checks on that node. `non-blank` rejects a string whose trimmed value is empty. `empty-is-absent` treats `""` as an absent value. `host-id` accepts a non-empty string with no surrounding whitespace. A port that ignores the keyword accepts values zod rejects, and it reports the wrong absence for `""`.

The check messages are not all in `x-orch-checks`. `command-pattern` and `relative-path` have their messages in the Go settings code only, so a port takes those two messages from its own settings module, and it must check that they match zod's text.

Written by zod's `.meta()` in `packages/orch/src/protocol/shapes/text.ts` for `nonBlank` and `optionalText`, in `packages/orch/src/protocol/shapes/host.ts` for `HOST_ID`, and in `packages/orch/src/settings/schema.ts` for `SettingsCommand`, `CommandPattern`, the HTTP URL schema and the relative path schema. Emitted by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts` through `z.toJSONSchema`. Read by `run()` in `packages/orch-go/internal/schema/validate.go` for `host-id`, and by `text()` in the same file for the named checks. The settings checks are registered with `Register` in `fileOf()` in `packages/orch-go/internal/settings/fileschema/fileschema.go`.

Note for the port: the document carries no node for `no-fixed-path` or `http-url`, so those two check names exist only in the TypeScript settings schema and the Go settings code today.

### x-orch-nonoptional

A boolean `true` on a property schema. It marks a property that a required key holds over an optional schema. The only instance is `ReportedTokens`, whose four properties `input`, `output`, `cacheRead` and `cacheWrite` each carry it.

```json
      "ReportedTokens": {
        "type": "object",
        "properties": {
          "input": {
            "description": "The number of input tokens used.",
            "type": "number",
            "x-orch-nonoptional": true
          },
```

The parent's `required` array lists all four keys. A port that uses a stock validator gets a missing-key failure with its own message. zod gives the message `Invalid input: expected nonoptional, received undefined` for the same missing key. A port that wants the same text as the TypeScript side checks this keyword and emits that message.

Written in `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, in the `override` callback that tests for a `ZodNonOptional` whose inner type is optional. The source is `REPORTED_TOKENS` in `packages/orch/src/protocol/token-totals.ts`. Read in `object()` in `packages/orch-go/internal/schema/validate.go`, which emits the nonoptional issue when the key is absent. The Go generator in `packages/orch-go/internal/apigen` does not read this keyword.

### x-orch-pattern-message

A string keyword on a schema node that has a `pattern`. It holds the message the port reports when the pattern fails, in place of the default message. All ten instances belong to the council name, with the pattern `^[A-Za-z0-9][A-Za-z0-9_-]*$` and the message `a council's name is letters, digits, - and _`.

```json
              "type": "string",
              "pattern": "^[A-Za-z0-9][A-Za-z0-9_-]*$",
              "x-orch-pattern-message": "a council's name is letters, digits, - and _",
              "description": "The name the council was convened under."
```

A port must report this message when the pattern fails. A port that reports its own default message gives a different error text from the TypeScript side for the same request.

Written by the `.regex(COUNCIL_NAME, COUNCIL_NAME_MESSAGE).meta(...)` call on the council name in `packages/orch/src/protocol/shapes/council.ts`, and emitted by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`. Read by `text()` in `packages/orch-go/internal/schema/validate.go`, which uses the keyword when the pattern fails and falls back to `Invalid string: must match pattern /<pattern>/` when it is empty.

## Keys with no writer or no reader

No key in the document lacks a writer or a reader. Each root key is written by `exportProtocol()` in `packages/orch/scripts/protocol/export.ts`, and each schema keyword is written by a zod `.meta()` call or by `exportProtocol()`. Each key has a Go reader. `x-orch-methods`, `x-orch-checks`, `x-orch-check`, `x-orch-pattern-message` and `x-orch-nonoptional` are read by the validator in `packages/orch-go/internal/schema/validate.go`, and the other root keys are read by the generator in `packages/orch-go/internal/apigen/apigen.go`.
