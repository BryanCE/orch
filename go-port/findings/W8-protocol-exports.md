# W8 protocol exports

Inventory only; no ports were made. `orchd` coverage refers to generated schema types in `internal/orchd/orchd.gen.go`; it declares no protocol helper functions or hand-written constants listed here.

- `protocol/bridge.ts` — schema exports only; generated types covered by `orchd` (BridgeMessage, AgentNotice, BridgeDelivery, and related shapes).
- `protocol/cli.ts` — schema exports only; generated types covered by `orchd` (FlagArity, FlagSpec, HelpSection, CommandSpec).
- `protocol/codec.ts` — functions: `decodeLine` (8), `parseRpcLine` (20), `encodeLine` (25), `errorResponse` (30), `encodeRequest` (40), `parseRequest` (59); no non-schema constants; generated types cover line/error structures, no functions.
- `protocol/discovery.ts` — non-schema constants: `ORCH_HOME` (5), `LOOPBACK_HOST` (8), `DAEMON_FILES` (14), `STORE_FILE` (23); `orchd` declares none of these; schema exports covered by generated types.
- `protocol/enums.ts` — schema exports only; generated types cover the declared enum types; no exported non-schema constants or functions.
- `protocol/event-log-place.ts` — schema exports only; generated type covered by `orchd` (`EventLogPlace`).
- `protocol/host-settings.ts` — schema exports only; generated type covered by `orchd` (`HostSettings`).
- `protocol/http.ts` — non-schema constants: `STATUS_BY_CODE` (4), `CALLER_HEADER` (17), `CONTENT_TYPES` (20); `orchd` declares none of these.
- `protocol/lane.ts` — schema exports only; generated type covered by `orchd` (`Lane`).
- `protocol/lines.ts` — non-schema constant: `RPC_STREAMS` (68; its values are schemas, generated line types are covered by `orchd`); function: `isStreamMethod` (78); `orchd` declares no constant or function.
- `protocol/methods.ts` — functions: `daemonResult` (537), `isRpcMethod` (548); no non-schema constants (`RPC_PARAMS` and `RPC_RESULTS` are schemas); generated request/result types are covered by `orchd`, no functions.
- `protocol/notify.ts` — schema exports only; generated types covered by `orchd` (NotifyMail, NotifyEvent and related shapes).
- `protocol/rest-request.ts` — functions: `restRequest` (19), `restRequestFor` (36); no non-schema constants; generated package has no REST request helper/type declaration.
- `protocol/route-table.ts` — non-schema constant: `ROUTES` (5); `orchd` declares no route table constant.
- `protocol/routes.ts` — non-schema constants: `HTTP_VERBS` (6), `BODYLESS_VERBS` (10), `ROUTE_TAGS` (13); functions: `pathParamNames` (57), `routeMatcher` (88), `paramsObject` (162), `queryParams` (168), `routeParams` (197); `orchd` declares none of these.
- `protocol/screen.ts` — schema exports only; generated type covered by `orchd` (`ScreenChunk`).
- `protocol/shapes/caller.ts` — schema exports only; generated types covered by `orchd` (caller, identity, governance and request shapes).
- `protocol/shapes/council.ts` — schema exports only; generated types covered by `orchd` (council and review shapes).
- `protocol/shapes/fleet.ts` — schema exports only; generated types covered by `orchd` (fleet, agent, peer, capacity and session-registration shapes).
- `protocol/shapes/grants.ts` — schema exports only; generated types covered by `orchd` (grant, key and signer shapes).
- `protocol/shapes/host.ts` — schema exports only; generated types covered by `orchd` (host identity, greeting, link and key shapes).
- `protocol/shapes/json.ts` — function: `isJsonValue` (13); no non-schema constants; generated package has no JSON-value validator function.
- `protocol/shapes/log.ts` — schema exports only; generated type covered by `orchd` (`LogRecord`).
- `protocol/shapes/machine.ts` — schema exports only; generated types covered by `orchd` (machine, check, notifier and peer-orch shapes).
- `protocol/shapes/pane.ts` — schema exports only; generated types covered by `orchd` (pane, tab, lifecycle and screen request/outcome shapes).
- `protocol/shapes/queue.ts` — schema exports only; generated types covered by `orchd` (task, attempt, intake and queue request shapes).
- `protocol/shapes/reports.ts` — schema exports only; generated types covered by `orchd` (prompt, notification, status and result shapes).
- `protocol/shapes/session.ts` — schema exports only; generated types covered by `orchd` (session view and agent read shapes).
- `protocol/shapes/spawn.ts` — schema exports only; generated types covered by `orchd` (spawn, registration, backend and harness shapes).
- `protocol/shapes/text.ts` — schema exports only (`nonBlank`, `optionalText`); generated types cover no schema-helper values.
- `protocol/shapes/worktree.ts` — schema exports only; generated types covered by `orchd` (worktree action, review and cleanup shapes).
- `protocol/token-totals.ts` — schema exports only; generated type covered by `orchd` (`TokenTotals`, `ReportedTokens`).
