# Claude over ACP

The ACP program for Claude is `@agentclientprotocol/claude-agent-acp`, from the same organization as
the `@agentclientprotocol/codex-acp` that orch's codex binding uses. It wraps the Claude Agent SDK.

- Executable: `claude-agent-acp` (npm `bin`). Version 0.113.0 on 2026-11-30. Needs node >= 22.
- Install: `bun add -g @agentclientprotocol/claude-agent-acp`, the same form as `CODEX_ACP_INSTALL`.
- Not installed on this machine (`which claude-agent-acp` finds nothing).
- Protocol: ACP v1, and v2 for a client that asks for protocol version 2 or later in `initialize`.

## The binding (step 5)
The Claude adapter's `acp` role, shaped like codex's in `src/adapters/codex.ts`:
- `argv`: `["claude-agent-acp"]`
- `env`: `{}` until a test shows the model needs one
- `install`: `bun add -g @agentclientprotocol/claude-agent-acp`, needs `bun`
- `sharesSessions`: unproved. The Agent SDK writes sessions under Claude's own config dir, the store
  `claude --resume` reads. Set it to true only after a live restart from `acp` to `tui` resumes
  the conversation.

## Sources
- https://www.npmjs.com/package/@agentclientprotocol/claude-agent-acp
- `npm view @agentclientprotocol/claude-agent-acp bin version engines`
