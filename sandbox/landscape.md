# The sandbox landscape, late 2026

## Why everyone cares now

Coding agents run as the human's OS user. They can read `~/.ssh`, push to any remote the user can, and run whatever a prompt injection tells them to. Approval prompts were the first answer, and people click through them or run `--dangerously-skip-permissions`. Claude Code's docs now say outright that skip-permissions sessions belong inside a container, a VM or `srt`.

The michaellivs.com post "A thousand ways to sandbox an agent" put the upside well in February: sandboxing is what lets you hand an agent bash instead of building fifty tools. Its other line is the one to remember: "The sandbox isn't the constraint. It's the permission slip."

On Syntax #1058, Wes Bos said most people still aren't sandboxing and are just YOLOing it. Scott Tolinski said they should be. Both are true. Adoption lags, but every major vendor shipped something in 2026.

## The taxonomy

wincent's gist "List of coding agent sandboxes" is the most complete catalogue I found, updated through 2 December 2026. It groups tools by isolation mechanism. Simplified:

| Tier | Mechanism | Boundary | Start time | Examples |
|---|---|---|---|---|
| Simulated | No real OS. JS or WASM shell | The runtime | Instant | Vercel just-bash, Amla Sandbox |
| OS confinement | Seatbelt, bubblewrap, Landlock, seccomp, AppContainer | Shared host kernel | Milliseconds | `srt`, Codex CLI, Claude Code bash sandbox, nono, Fence, Agent Safehouse |
| Containers | Namespaces and cgroups via Docker, Podman, Incus | Shared host kernel | Under a second | devcontainers, ClaudeBox, container-use, AIO Sandbox |
| Application kernel | gVisor intercepts syscalls in user space | gVisor's kernel | Under a second | Modal, Claude web per michaellivs.com, Northflank GPU boxes |
| MicroVM | Firecracker, Cloud Hypervisor, libkrun, Virtualization.framework | Own kernel, hardware virtualization | 100 ms to 1 s | Docker `sbx`, E2B, Vercel Sandbox, Sprites, microsandbox, matchlock |
| Full VM | QEMU, Lima, Tart | Own kernel | Seconds | devvm, Chamber, lima-devbox |

The gist's own framing: OS primitives have the lowest overhead and the weakest boundary. MicroVMs give hardware isolation at close to container speed.

Containers alone have lost ground as a security boundary. The 2026 tools that started as containers moved to VMs. Docker Sandboxes is the clearest case. A commenter on the gist had to correct people who still called it a container runtime.

## What a sandbox has to control

Two sources agree on the list. The michaellivs.com post says network and filesystem are both required: without network control the agent exfiltrates `~/.ssh`, and without filesystem control it edits your shell rc to get the network later. Ry Walker's survey adds credentials and persistence as separate axes and says to verify VM, egress and credentials separately.

### Filesystem

- Writes limited to the project directory. `srt`, Claude Code and devvm default to this.
- Reads are the soft spot. Claude Code's bash sandbox allows reads of most of the machine, `~/.ssh` included, unless you add `denyRead`. devvm mounts only the project and nothing else from `$HOME`.
- Protected paths inside the writable area. Claude Code write-denies `.claude/settings*.json`, shell rc files, `.git/hooks` and `.git/config`, because a hook written there runs later outside the sandbox. devvm locks `.git` hooks and config on macOS only.
- Clone mode. `sbx --clone` and `devvm --clone` give the agent a private clone, with the host repo read-only. Work comes back by `git fetch` from a remote named for the sandbox. This lines up with orch's worktree-per-agent model.

### Network

Everyone converged on a host-side proxy:

- Docker `sbx`: all TCP goes through a host proxy. Presets `allow-all`, `balanced`, `deny-all`. Rules match host, IP, CIDR, and for HTTP the method and path. Under `balanced`, an unmatched request waits for approval instead of failing. UDP off, ICMP blocked, DNS through a policy-enforcing resolver.
- devvm: four tiers, `none`, `allowlist` as the default, `internet`, `open`. A blocked request returns 403 naming the rule that would allow it. `devvm network log --json` shows decisions.
- `srt` and Claude Code: no route out on Linux, a separate network namespace. HTTP goes through an HTTP proxy and other TCP through SOCKS5, over Unix sockets bind-mounted in. Resolved IPs are checked against loopback, link-local and cloud metadata addresses.
- nono: domain filtering plus L7 rules on method and path.
- NVIDIA OpenShell: YAML policy compiled to OPA/Rego, evaluated per request, editable while the agent runs, with a formal prover that checks a new rule does not widen access.

A shared weakness: tools that ignore `HTTP_PROXY` fail with DNS or connection errors instead of a clean 403. Both devvm and Claude Code document this.

### Credentials

The 2026 consensus is placeholder tokens. The real key stays on the host, the agent sees a sentinel, and the proxy injects the real value into outbound requests to the allowed host. Docker `sbx`, devvm, matchlock, nono's "phantom tokens", cleanroom's gateway, Cloudflare Sandbox and Claude Code's cloud sessions all do this. Walker's caveat: a placeholder still carries the authority of the real token at that host, so scope the account, not just the hostname.

### Persistence

Walker separates three things that vendors blur: files, memory, and external effects. A filesystem snapshot does not bring back a running process. No snapshot undoes a `git push` or a sent email. Fly's own docs make the same point about Sprite checkpoints.

### Fail closed

Claude Code's bash sandbox is off by default and fails open: if bubblewrap is missing, commands run unsandboxed unless `sandbox.failIfUnavailable` is true. Ubuntu 24.04's AppArmor blocks unprivileged user namespaces by default, which breaks bubblewrap for both Claude Code and Codex. Any sandbox orch declares has to be checked by doctor and has to fail closed.

## Where the field is in December 2026

- Docker shipped a microVM sandbox as a standalone CLI, `sbx`, and deprecated the Docker Desktop `docker sandbox` commands. It has a cloud mode with a REST API and TypeScript SDK, behind a paid Docker subscription.
- Cloudflare Sandboxes and Containers went GA on 13 April 2026, with filesystem snapshots, PTY support and credential injection.
- Fly launched Sprites in January 2026: persistent Firecracker VMs with checkpoint and restore, and Claude Code, Codex and Gemini preinstalled.
- The kubernetes-sigs org has `agent-sandbox`, with a `Sandbox` resource, warm pools and claims, running on gVisor or Kata through RuntimeClass.
- Daytona moved its core development to a private codebase in June 2026 per two blogs. The public repo is archived. Treat self-hosting Daytona as uncertain.
- Dagger archived `container-use`.
- Academic work showed up: an arXiv comparative security study of sandbox engines in June, the SideKernel macOS microVM paper in October, a KVM containment paper in November.
- Policy layers grew into their own category: OpenShell, Cupcake on OPA, nah, punkgo-jack's Merkle-logged audit. They pair with a sandbox and do not replace one.

## Benchmarks: treat as rough

Cold start numbers disagree between sources and depend on warm pools. Two examples:

| Source | E2B | Daytona | Vercel | Modal | Sprites |
|---|---|---|---|---|---|
| michaellivs.com, Feb 2026 | ~200 ms | <90 ms | ~125 ms | variable | 1-2 s |
| superagent.sh benchmark | 717 ms create, 662 ms resume | n/a | n/a | slowest | n/a |

Walker's survey refuses to rank anyone as fastest or safest and says to pilot on your own workload. For a local orch fleet, start time barely matters. Agents run for minutes to hours.

## SideKernel's usability test

The SideKernel paper tested local microVM sandboxes on macOS against 23 capability checks: file sharing, ports and networking, and environment setup. The counts below come from a model-made summary of the paper, not the verbatim table.

| Sandbox | Passed of 23 |
|---|---|
| Docker Sandboxes | 19 |
| SideKernel | 19 |
| microsandbox | 12 |
| Shuru | 12 |
| SmolVM | 12 |

Docker failed on host-to-sandbox file change notification, clipboard, and credential inheritance. Its survey of 80 developers found the pain points were ports and networking, file sharing, and environment setup. Security was not the complaint. Friction was.
