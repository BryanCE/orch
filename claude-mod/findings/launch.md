# Claude launch and observation

## 1. Launch

Forms are `tui`, `oneshot`, `acp`, and `server` in `packages/orch/src/types/form.ts:8`; Claude has `acp = null` and `server = null` (`packages/orch/src/adapters/claude.ts:329-330`). `preferredForm = null` lets backend selection choose (`packages/orch/src/adapters/claude.ts:303`).

- **TUI:** `interactiveArgv` builds `claude`, then optional `--model <model>` (`packages/orch/src/shared/harness.ts:5-6`), `--settings <path>` when `orchDir` is present (`packages/orch/src/adapters/claude.ts:173-175`), worker-policy flags (`--strict-mcp-config` when MCP is not inherited and `--disallowedTools=Skill` when skills are not inherited; `packages/orch/src/policy/workers.ts:54-57`, `packages/orch/src/adapters/claude.ts:178-181`), read-only `--tools <comma-separated tool names>` (`packages/orch/src/adapters/claude.ts:184-186`), and optional `--effort <mapped level>` (`packages/orch/src/adapters/claude.ts:306-310`, `346-350`).
- **Oneshot:** `headlessCmd` adds `-p`, the same settings/policy/read-only/thinking flags, optional `--model <model>`, and the prompt as the final argv item (`packages/orch/src/adapters/claude.ts:352-357`; `packages/orch/src/shared/harness.ts:15-17`).
- **Resume:** interactive argv plus `--resume <sessionId>` (`packages/orch/src/adapters/claude.ts:331-333`).
- **ACP/server:** no Claude launch; both roles are null (`packages/orch/src/adapters/claude.ts:329-330`).
- **Environment:** spawned agents receive `ORCH_AGENT_ID`, `ORCH_DIR`, launch-policy env, then terminal-client env (`packages/orch/src/daemon/server/spawn/placement.ts:115-117`; `ORCH_AGENT_ID` is `LAUNCH_ENV` in `packages/orch/src/identity/launch.ts:5`). Claude compaction launch policy may add `CLAUDE_CODE_AUTO_COMPACT_WINDOW=<tokens>` (`packages/orch/src/adapters/claude.ts:76`, `325`; `packages/orch/src/shared/harness.ts:9-16`). The connector setting `ENABLE_CLAUDEAI_MCP_SERVERS=false` is placed in the settings file's `env`, not the process launch env (`packages/orch/src/adapters/claude.ts:78-79`, `81-90`).

## 2. Hooks block

`installClaudeHooks` writes orch's entries to `$ORCH_DIR/claude/settings.json` (`packages/orch/src/adapters/claude.ts:248-253`; path in `packages/orch/src/adapters/claude-hooks.ts:28-30`). `claudeHooks` creates one command hook per event, using `claudeHookCommand` (`packages/orch/src/adapters/claude.ts:96-104`). The shim path is `<package-root>/dist/scripts/claude-hooks.js` (`packages/orch/src/adapters/claude-hooks.ts:23-25`). `claudeHookCommand` builds the runtime invocation with the event argument and transcript-root read permission (`packages/orch/src/adapters/claude-hooks.ts:53-58`).

| Event | Matcher | Command |
|---|---|---|
| `SessionStart` | none | declared runtime + shim + `SessionStart` |
| `UserPromptSubmit` | none | declared runtime + shim + `UserPromptSubmit` |
| `Stop` | none | declared runtime + shim + `Stop` |
| `StopFailure` | none | declared runtime + shim + `StopFailure` |
| `Notification` | `permission_prompt\|elicitation_dialog\|elicitation_url_dialog` | declared runtime + shim + `Notification` |
| `PreToolUse` | `Bash\|Edit\|Write` | declared runtime + shim + `PreToolUse` |

Events and matchers are declared at `packages/orch/src/adapters/claude-hooks.ts:13-20`; `Edit` and `Write` come from `CLAUDE_TOOLS.writes` (`packages/orch/extensions/claude/vocabulary.ts:7-8`).

## 3. Hook shim

The shim reads stdin, resolves `presenceSession()`, and exits for non-orch sessions (`packages/orch/extensions/claude/index.ts:44-49`, `67-69`). It sends reports through `reportOnce`/`reportUntilAccepted` (`packages/orch/extensions/claude/index.ts:80-82`, `98-106`).

- `SessionStart`: reports `report-status` with `idle` except for compaction; retries until accepted (`packages/orch/extensions/claude/index.ts:98-106`).
- `UserPromptSubmit`: if the payload has a prompt, sends `report-prompt` (`packages/orch/extensions/claude/index.ts:154-157`).
- `Stop`: reads transcript usage and last assistant text; either sends `question` then `report-status` (`asking`), or sends `report-status` (`done`) and `report-result` when text exists (`packages/orch/extensions/claude/index.ts:114-137`).
- `StopFailure`: sends `report-status` with `error` and error details (`packages/orch/extensions/claude/index.ts:139-148`).
- `Notification`: sends `report-status` with `asking` and the message (`packages/orch/extensions/claude/index.ts:150-152`).
- `PreToolUse`: reads project settings and read-only policy, calls `preToolUse`, and prints its gate output if present; it sends no orchd RPC (`packages/orch/extensions/claude/index.ts:87-94`; `packages/orch/extensions/claude/tool-gate.ts:31-40`).

Event-to-handler mapping: `packages/orch/extensions/claude/index.ts:159-165`.

## 4. Capabilities

Adapter declarations (`packages/orch/src/adapters/claude.ts:298-344`): `id="claude"`; install commands/sign-in; `preferredForm=null`; `skillsDir="~/.claude/skills"`; thinking strategy; `workerLaunch=null`; `modelControl=null`; lifecycle control (`reset` sends `/clear`, reload/restart absent); session view; `workspaceTrust=null`; shim role; settings-file sync role; `defaultModel=null`; model catalogue and warm-up roles; launch-time compaction role for `CLAUDE_CODE_AUTO_COMPACT_WINDOW`; `bridge=null`; hooks `{ reports: ["start", "prompt"] }`; `acp=null`; `server=null`; resume role; `commandGate=true`; read-only tools `CLAUDE_TOOLS`; session marker `CLAUDECODE`, session id `CLAUDE_CODE_SESSION_ID`, session pid `CLAUDE_PID` (`packages/orch/extensions/claude/session-env.ts:1`).

## 5. Deliveries to a Claude TUI agent

- **Dispatch and steer:** Claude has no bridge and its adapter `steer` returns `undefined` (`packages/orch/src/adapters/claude.ts:326`, `372-374`). The control dispatcher falls back to `typePrompt`; it resolves the backend input and types/submits the prompt (`packages/orch/src/control/dispatch.ts:104-117`, `121-140`). A Claude hook's `UserPromptSubmit` then reports `report-prompt` (`packages/orch/extensions/claude/index.ts:154-157`).
- **Answer:** without a bridge, answer uses `typePrompt`; it types the answer into the agent input (`packages/orch/src/control/dispatch.ts:143-154`, `121-140`).
- **Model change:** no running-session model control and no bridge model delivery; dispatcher returns the no-control answer (`packages/orch/src/adapters/claude.ts:313`, `326`; `packages/orch/src/control/dispatch.ts:163-166`).
- **Reset:** lifecycle control maps reset to `/clear` (`packages/orch/src/adapters/claude.ts:315`, `157-159`); dispatcher submits that text through backend agent input (`packages/orch/src/control/dispatch.ts:210-228`).
- **Abort:** no Claude link abort role; dispatcher sends Escape twice through backend `sendKeys`, with the configured gap (`packages/orch/src/control/dispatch.ts:231-247`).

## 6. Node imports

- `packages/orch/extensions/claude/index.ts:16`: `node:crypto` (`randomUUID`).
- `packages/orch/extensions/claude/index.ts:17`: `node:fs` (`readFileSync`).
- `tool-gate.ts`, `transcript-usage.ts`, `session-env.ts`, and `vocabulary.ts`: no `node:` imports (files: `packages/orch/extensions/claude/tool-gate.ts`, `transcript-usage.ts`, `session-env.ts`, `vocabulary.ts`).

## 7. Tests

- `packages/orch/test/claude-adapter.test.ts`: Claude launch argv, worker settings, hook report behavior, session view, result extraction, lifecycle and model capabilities.
- `packages/orch/test/claude-hooks.test.ts`: hook command path and self-gating invocation.
- `packages/orch/test/doctor-claude-hooks.test.ts`: Claude settings/shim diagnosis and repair conditions.
- `packages/orch/test/claude-tool-gate.test.ts`: `PreToolUse` command and read-only gating.
- `packages/orch/test/claude-transcript-usage.test.ts`: Claude transcript token and turn aggregation.
- `packages/orch/test/adapter-roles.test.ts`: adapter role and resume declarations.
- `packages/orch/test/adapter-model-flag.test.ts`: Claude model launch flag.
- `packages/orch/test/compaction-env.test.ts`: Claude compaction environment.
- `packages/orch/test/spawn-traits.test.ts`: Claude hook/startup traits.
