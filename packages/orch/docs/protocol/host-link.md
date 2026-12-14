# Host link

The host link carries the daemon RPC between two orchds on different hosts. The near orchd opens the link and holds it. The far orchd runs on the host the link reaches, and answers as the peer the link names. Both sides exchange newline-delimited JSON lines over one bidirectional byte stream: requests, replies, errors and stream lines. A request for an agent on the far host travels over the link, and its reply and stream items come back over it.

## Transport

- The near orchd starts one `ssh` process per linked host. The destination is `settings.hosts.<name>.dest`, with an optional `port`. The ssh program is `links.ssh_command`.
- The ssh options are fixed: `-F none`, the near orchd's own key with `IdentitiesOnly=yes`, its own known hosts file with `StrictHostKeyChecking=yes`, `BatchMode=yes` and `LogLevel=ERROR`. The timeouts are `links.connect_timeout_s`, `links.keepalive_interval_s` and `links.keepalive_count`.
- The remote command is `orch host serve`. The far host's forced command decides the words that run: `orch host serve --origin <near-host-id>`. The `authorized_keys` line holds it with `restrict` and `command=`, which disable port forwarding, agent forwarding and pty.
- The near orchd connects, and the far host never dials back. The near side writes requests to ssh stdin, and reads replies and stream lines from ssh stdout.

## Authentication

The opening exchange runs in this order.

1. ssh authenticates the near orchd's Ed25519 key, which the far host accepts only for the forced command. The near orchd checks the far host key against its own known hosts file.
2. `host serve` on the far host reads the daemon token of its local orchd. The token is 32 random bytes written as hex when that orchd starts. The token never crosses ssh.
3. `host serve` sends `peer-hello` to its local orchd, with id `0`, and params `origin` and `token`. This request does not cross ssh.
4. The local orchd compares `token` with its daemon token. A mismatch returns an error line with code `IDENTITY_REQUIRED` and id `0`, and the connection binds to no peer. A match binds the connection to `origin`, and the reply is the greeting.
5. `host serve` copies the greeting to ssh stdout, where it is the first line the near side reads. The near side accepts it only when it is a reply with id `0`, and its `result` parses as `HostGreeting` with no extra fields. Any other first line refuses the link.
6. On the first link, the near side binds the configured name to the greeting's `host.id`. On later links, a different `host.id` blocks the link, and a blocked link is not redialed until a person forgets the name.
7. The link is up once the `subscribe-events` reply has arrived, and the `peer-status` reply too when no place was held. The example shows these requests.

No message is signed. The Ed25519 key signs only the ssh public key exchange. The daemon token is a shared secret that stays on the far host.

The exchange ends in a refusal when ssh refuses a key, when `orch` is not on the far command path, which shows as exit code `127` or `orch: not found`, when no greeting arrives within `links.request_timeout_ms`, when the first line is not a greeting, when the greeting names another host id for a bound name, or when a `subscribe-events` or `peer-status` reply is an error.

## Framing

- One message is one JSON value encoded as UTF-8, followed by one LF byte. `JSON.stringify` output holds no raw LF, so one line is one message.
- The receiver splits the byte stream at each LF, strips leading and trailing whitespace including a CR, and ignores an empty piece. The near side drops a piece that is not JSON or does not match its schema, and sends no reply.
- The far side answers a malformed request with an error line, code `INVALID_REQUEST`. Malformed JSON gets id `null`. An envelope error gets the request id only when the bad field is `method` or `once`.
- A request is `{"id": <integer>, "method": <string>, "params": <object>}`, with `"once": <string>` after `params` when the sender retries it. Near-side ids count up from `1`. Id `0` belongs to `peer-hello`.

## Messages

### peer-hello
| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `id` | integer | yes | `0`. |
| `method` | string | yes | `"peer-hello"`. |
| `params.origin` | string | yes | The host id of the near host, from the forced command. |
| `params.token` | string | yes | The daemon token of the far orchd. |

Sent by `host serve` to its local orchd, not over ssh. Schema: `components.schemas.PeerHelloBody`. The reply is `components.schemas.HostGreeting`.

### Greeting
The reply to `peer-hello`, sent over ssh as the first line.

| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | `"reply"`. |
| `id` | integer | yes | `0`. |
| `result.host` | object | yes | `HostIdentity`: `id` string, `name` string, `os` string. |
| `result.commit` | string or null | yes | The commit the answering build came from, or null. |
| `result.version` | string | yes | The version of the answering build. |

Schema: `components.schemas.HostGreeting`, with `components.schemas.HostIdentity` for `host`.

### Reply line
| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | `"reply"`. |
| `id` | integer or null | yes | The id of the request answered. |
| `result` | any | yes | The result the method returned. |

Schema: `components.schemas.ReplyLine`.

### Error line
| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | `"error"`. |
| `id` | integer or null | yes | The id of the request answered, or null when it cannot be read. |
| `error.code` | string | yes | An `ErrorCode`, such as `IDENTITY_REQUIRED`, `INVALID_REQUEST`, `INVALID_PARAMS`, `METHOD_NOT_FOUND` or `HANDLER_ERROR`. |
| `error.message` | string | yes | What went wrong, for people. |

Schema: `components.schemas.ErrorLine`, with `components.schemas.RPCError` for `error`.

### Request line
| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `id` | integer or null | no | The id the reply carries back. |
| `method` | string | yes | The method called. |
| `params` | object | no | The arguments, checked against that method's schema. |
| `once` | string | no | An id the sender sets so the far side does the request once. |

Schema: `components.schemas.RequestLine`.

### Event line
| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | `"event"`. |
| `event` | object | yes | The `NotifyEvent` from the far event log. |
| `seq` | integer | no | The sequence number of the event in that log. |

Schema: `components.schemas.EventLine`, with `components.schemas.NotifyEvent` for `event`.

### Snapshot-required line
| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | `"snapshot-required"`. The near side's place in the far log no longer continues. |

Schema: `components.schemas.SnapshotRequiredLine`.

### Screen line
| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | `"screen"`. |
| `key` | string | yes | The key of the agent whose screen the piece is from. |
| `chunk` | object | yes | The `ScreenChunk`: a data piece, or an end with a reason. |

Schema: `components.schemas.ScreenLine`, with `components.schemas.ScreenChunk` for `chunk`. The union of every line a far orchd sends is `components.schemas.ServerLine`. The near side ignores monitor and delivery lines.

### Methods the link carries
| Method | Params | Reply |
|---|---|---|
| `daemon-status` | none | `components.schemas.DaemonStatusResult` |
| `subscribe-events` | `components.schemas.SubscribeEventsBody` | `components.schemas.SubscribeEventsResult` |
| `peer-status` | empty object, no component | `components.schemas.PeerFleetStatus` |
| `peer-alive` | `components.schemas.PeerAliveBody` | `components.schemas.PeerAliveResult` |
| `peer-drive` | `components.schemas.PeerDrive` | `components.schemas.PeerDriveResult` |
| `peer-attach-screen` | `components.schemas.ScreenRequest` | `components.schemas.Ok`, then screen lines |
| `screen-input` | `key`, `data` | `components.schemas.Ok` |
| `screen-resize` | `key`, `cols`, `rows` | `components.schemas.Ok` |
| `screen-detach` | `key` | `components.schemas.Ok` |

`peer-drive` params always carry `action`, `key` and `actor`. `actor` is the agent the asking orchd resolved the caller to, or null when the caller has no row. Each `action` adds its own fields, defined in the component.

## Forwarding

1. A caller on the near host names an agent. When the agent runs on a linked host, the near orchd requires the link up and sends the request over it. A drive verb goes as `peer-drive` through `deliver`, which adds a random UUID as `once`.
2. The far orchd handles the request as the peer its connection is bound to. It remembers a `once` request under `<origin>:<once>` for `links.receipt_ttl_ms`, and a repeated id returns the first outcome, so the work is not done twice.
3. The far orchd answers with a reply line, or an error line, carrying the request id. The near side settles the pending request with that id.
4. Stream items come back on the same link. After `subscribe-events`, event lines carry `seq` for agents whose asking host is the peer. After `peer-attach-screen`, screen lines carry the agent `key`.
5. Two fields name the original caller. The peer binding names the host that asked. The `actor` field of `peer-drive` names the agent that asked. The `message` action also carries `from`, the id of the sending agent, and `sender`, its name.
6. A far orchd does not forward a request from a linked peer to a third host. It answers with an error line, code `HANDLER_ERROR`, that names the refused host.

## Liveness
- Ping: at greeting, the near side sends `daemon-status`, then one every `links.ping_interval_ms`. A reply records the host as seen then.
- Silence: the near side counts the time since the last line of any kind. Past `links.silence_timeout_ms`, it ends the ssh process and records the link down.
- Timeouts: a request fails as unanswered after `links.request_timeout_ms`, plus any wait the caller adds for a verb that waits on its agent. The greeting must arrive within `links.request_timeout_ms` of the start of ssh.
- Deliver: a `once` request is sent again under the same id when the link returns, until `links.deliver_timeout_ms` after its first send. While the link cannot connect, the near side waits `links.retry_floor_ms` between tries.
- Redial: when a wanted link drops, the near side waits a random time between half and all of a ceiling. The ceiling is `links.retry_after_loss_ms` for the first redial after a link that was up with no failed dials. Otherwise it is `links.retry_floor_ms` doubled for each failed dial, capped at `links.retry_cap_ms`. A link up for `links.retry_reset_after_ms` before it drops starts its failed-dial count over.
- Resume: `subscribe-events` carries the near side's `place` if the far host answered within `links.resume_max_age_ms`. Otherwise it carries no place, and the near side sends `peer-status` to reload its agents there.

## Example

The example connects a near host to a far host, then forwards one `clear` drive. Key material and signatures are placeholders.

```
# far host serve to its local orchd, not over ssh
{"id":0,"method":"peer-hello","params":{"origin":"<near-host-id>","token":"<daemon-token>"}}
# far orchd to far host serve, which copies it to ssh stdout
{"kind":"reply","id":0,"result":{"host":{"id":"<far-host-id>","name":"<far-name>","os":"<host-os>"},"commit":"<commit-or-null>","version":"<version>"}}
# near to far, once the greeting is accepted
{"id":1,"method":"daemon-status"}
{"id":2,"method":"subscribe-events","params":{}}
{"id":3,"method":"peer-status","params":{}}
# far to near
{"kind":"reply","id":1,"result":<DaemonStatusResult>}
{"kind":"reply","id":2,"result":{"subscribed":true,"place":{"seq":<seq>,"log":"<log-id>"}}}
{"kind":"reply","id":3,"result":{"names":<FleetNames>,"rows":[<StatusRow>],"place":{"log":"<log-id>","seq":<seq>}}}
# near to far, the first forwarded request
{"id":4,"method":"peer-drive","params":{"action":"clear","key":"<agent-key>","actor":"<actor-id>"},"once":"<uuid>"}
# far to near, the reply
{"kind":"reply","id":4,"result":{"action":"clear","ok":true}}
```

## Not yet specified

- The link has no protocol version field. The near side refuses a greeting it cannot read, and its message names the commit (`packages/orch/src/hosts/link.ts:506-509`).
- The near side drops an unreadable stdout piece without a reply (`packages/orch/src/hosts/link.ts:497-500`; `packages/orch/src/protocol/codec.ts:8-18`).
- The connection from `host serve` to its orchd, and the envelope around bare lines on TCP, have no schema (`packages/orch/src/daemon/client/serve.ts:26-28`; `packages/orch/src/daemon/server/rpc.ts:441-445`).
- The receipt rule, that a repeated `once` id gets the first outcome even while the first run still runs, has no schema (`packages/orch/src/daemon/server/receipts.ts:18-30`; `packages/orch/src/daemon/server/handlers/table.ts:84-86`).
- `components.schemas.ScreenInputBody` and `components.schemas.ScreenResizeBody` lack a `key` property, though the link sends one (`packages/orch/protocol/openapi.json`; `packages/orch/src/protocol/methods.ts:252,254`; `packages/orch/src/hosts/link.ts:315,322`).
- `screen-detach` takes `key` with no component (`packages/orch/src/protocol/methods.ts:256`; `packages/orch/src/hosts/link.ts:345`).
- On replay, the near side compares only `seq` against its place and never checks the log id. Whether the log id can change over one link is unconfirmed (`packages/orch/src/hosts/link.ts:457`).
- A changed host id blocks the link with no message on the wire, and ssh failure reasons come from matching ssh stderr text (`packages/orch/src/hosts/link.ts:120-134`; `packages/orch/src/hosts/link.ts:520-529`).
