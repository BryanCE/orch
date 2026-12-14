CAST | packages/orch-go/internal/commands/signer.go:58 | `guardSignerOf(value any)` | `types.GuardSigner`
CAST | packages/orch-go/internal/commands/signer.go:114 | `Nonce any; Action any` | generated grant-challenge nonce/action types
CAST | packages/orch-go/internal/commands/target.go:13 | `ResultText(value any)` | result text shape
CAST | packages/orch-go/internal/commands/attach.go:77 | `ScreenSend func(method string, params any)` | generated screen request params
CAST | packages/orch-go/internal/commands/attach.go:273 | `onLine := func(line any)` | `wire.Line`
CAST | packages/orch-go/internal/control/pane-boundary.go:6 | `Role any` | pane-boundary role variant
CAST | packages/orch-go/internal/control/pane-boundary.go:12 | `role any` | pane-boundary role variant
CAST | packages/orch-go/internal/agent/agent-read.go:25 | `jsonKind(value any)` | parsed JSON object type
CAST | packages/orch-go/internal/agent/agent-read.go:42 | `read any` | `orchd.AgentRead`
CAST | packages/orch-go/internal/agent/presence.go:24 | `Type any` | agent content-block type
CAST | packages/orch-go/internal/agent/presence.go:28 | `isTextBlock(value any)` | agent content-block type
CAST | packages/orch-go/internal/agent/presence.go:42 | `IsAssistantMessageLike(value any)` | assistant message shape
CAST | packages/orch-go/internal/agent/presence.go:94 | `ExtractText(content any)` | assistant content shape
CAST | packages/orch-go/internal/agent/presence.go:479 | `mustRaw(raw json.RawMessage) any` | JSON value representation
CAST | packages/orch-go/internal/agent/tools.go:405 | `decodeAs[T any]` | constrained JSON target type
CAST | packages/orch-go/internal/agent/peers.go:75 | `map[string]any` peer data | generated peer view type
CAST | packages/orch-go/internal/daemon/client/socket.go:112 | `params any` | generated request params
CAST | packages/orch-go/internal/daemon/client/socket.go:157 | `params any` | generated request params
CAST | packages/orch-go/internal/daemon/client/socket.go:203 | `params any` | generated request params
CAST | packages/orch-go/internal/daemon/client/socket.go:272 | `params any` | generated request params
CAST | packages/orch-go/internal/daemon/client/socket.go:279 | `OnLine func(line any)` | `wire.Line`
CAST | packages/orch-go/internal/daemon/client/socket.go:299 | `payload any` | generated wire request type
CAST | packages/orch-go/internal/daemon/client/socket.go:330 | `params any` | generated request params
CAST | packages/orch-go/internal/daemon/client/socket.go:351 | `params any` | generated request params
CAST | packages/orch-go/internal/daemon/client/serve.go:?? | `any` occurrence | type to replace with generated wire line

COUNTS: CAST 25; SWITCH 0; PAIR 0; PRIM 0; COPY 0; SHALLOW 0
