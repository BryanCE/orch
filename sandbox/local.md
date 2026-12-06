# Local sandboxes

Tools that run on the machine the agent's operator sits at. Ordered by how relevant they are to orch. WSL2 support is called out for each because Bryan runs WSL2 at home and Windows plus WSL2 at the office.

## Anthropic Sandbox Runtime, `srt`

Repo: https://github.com/anthropics/sandbox-runtime. The old `anthropic-experimental` URL redirects there. npm: `@anthropic-ai/sandbox-runtime`.

The closest thing to what orch-guard milestone 5 wants. It wraps any process, not just a shell command.

- Mechanism. macOS uses `sandbox-exec` with generated Seatbelt profiles. Linux and WSL2 use bubblewrap with its own network namespace, plus socat and ripgrep. A seccomp BPF filter blocks Unix socket creation on x64 and arm64. Windows is alpha: a dedicated `srt-sandbox` local user, a WFP egress filter keyed on that user's SID, a write-restricted token and NTFS ACLs, set up by `npx @anthropic-ai/sandbox-runtime windows-install`.
- Filesystem. Reads are deny-then-allow: `filesystem.denyRead`, with `filesystem.allowRead` reopening paths. Writes are allow-only: `filesystem.allowWrite`, and `denyWrite` wins. An empty `allowWrite` means no writes at all.
- Network. Default is none. `network.allowedDomains` takes wildcards and an optional port. `deniedDomains` is checked first. On Linux the namespace has no route, and traffic reaches host proxies through Unix sockets bind-mounted in. HTTP goes through an HTTP proxy and other TCP through SOCKS5. Resolved IPs are checked against loopback, link-local, cloud metadata and host addresses.
- Config. JSON, default `~/.srt-settings.json` or `--settings <file>`. A missing file means built-in defaults. An invalid file is a hard exit.
- Launch. `srt "<cmd>"`, `srt claude`, `srt --settings f -- cmd`. `srt --control-fd 3 -- cmd` takes live policy updates on a file descriptor, which is how a supervisor could widen or narrow a running agent's policy. `srt proxy` runs the proxy alone with an external decider.
- Escape hatches. `allowUnixSockets`, `allowAllUnixSockets`, `allowLocalBinding`, `enableWeakerNestedSandbox`, `enableWeakerNetworkIsolation`, `allowNestedUserNamespaces`, `allowAppleEvents`, `ignoreViolations`.
- Limits. Research preview, and the config format may change. On Linux, files created after the sandbox starts are not covered by deny lists. Nested sandboxes fail unless you weaken them. Ubuntu 24.04 AppArmor can block user namespaces.

What matters for orch: the `--control-fd` channel, the `allowUnixSockets` hole you would punch for the agent's own orch socket, and the nesting problem. If orch wraps `claude` in `srt` and Claude Code's own bash sandbox also starts bubblewrap, the inner one fails unless nesting is allowed.

## Claude Code's built-in sandbox

Docs: https://code.claude.com/docs/en/sandboxing and https://code.claude.com/docs/en/sandbox-environments.

- Covers only the Bash, PowerShell and Monitor tools and their children. File tools, WebFetch, MCP servers, hooks, the status line and `apiKeyHelper` run outside it. To cover the whole process the docs point at `srt`.
- Same primitives as `srt`: Seatbelt on macOS, bubblewrap and socat on Linux and WSL2. Native Windows is not supported.
- Settings under a `sandbox` key: `enabled`, `failIfUnavailable`, `allowUnsandboxedCommands`, `excludedCommands`, `autoAllowBashIfSandboxed`, `filesystem.allowWrite|denyWrite|denyRead|allowRead`, `network.allowedDomains|deniedDomains|tlsTerminate`, `credentials.files|envVars` with mode `deny` or `mask`, `bwrapPath`.
- Writes allowed by default to the cwd, a per-user temp dir and `--add-dir` paths. Reads allowed almost everywhere, `~/.ssh` included.
- Protected paths stay write-denied: `.claude/settings*.json`, shell rc files, `.git/hooks`, `.git/config`, `~/.claude`.
- Off by default. Fails open unless `failIfUnavailable` is true.
- A launch flag can force it: `claude --settings '{"sandbox": {"enabled": true, "allowUnsandboxedCommands": false}}'`. An orch adapter could pass that.

The "sandbox environments" page is a comparison table, not a product: the bash sandbox, `srt`, a devcontainer, a custom container, a VM such as Docker Sandboxes, and Anthropic's cloud sessions. Cloud sessions run in an Anthropic-managed VM with a proxy and a separate proxy that holds the GitHub token.

## Codex CLI

Docs: https://developers.openai.com/codex/concepts/sandboxing, which now 308s to https://learn.chatgpt.com/docs/sandboxing.

- Default on. Seatbelt on macOS. bubblewrap on Linux and WSL2, using the first `bwrap` on PATH and falling back to a bundled helper. A native sandbox on Windows. wincent's gist still lists Landlock plus seccomp for Linux, and the current docs say bubblewrap. Trust the docs.
- `config.toml` key `sandbox_mode`: `read-only`, `workspace-write`, `danger-full-access`. Extra roots through `sandbox_workspace_write.writable_roots`.
- `approval_policy`: `on-request` or `never`. `approvals_reviewer`: `user` or `auto_review`.
- Covers spawned commands, not the Codex process.
- No local domain allowlist in the public docs. Network is on or off.

## Docker Sandboxes, `sbx`

Docs: https://docs.docker.com/ai/sandboxes/. CLI reference: https://docs.docker.com/reference/cli/sbx/.

The thing you were thinking of. In 2026 Docker replaced the Docker Desktop `docker sandbox` commands with a standalone CLI, `sbx`, and every sandbox became its own microVM.

- Architecture. One microVM per sandbox, with its own Linux kernel and its own Docker Engine. The host's Docker daemon is not reachable. Linux uses KVM, Windows uses Windows Hypervisor Platform. The docs do not name the VMM.
- Platforms. macOS 14+ on Apple silicon. Windows 11 x64 with WHP. Linux: Ubuntu 24.04+, x86_64 or arm64, KVM, user in the `kvm` group. WSL2 is not listed. On a Windows box the native Windows install is the supported path.
- Workspace. Default is a virtiofs passthrough of the project at the same absolute path, both directions live. Mountless mode keeps files in the VM. `--clone` mounts the host repo read-only at `/run/sandbox/source`, the agent works in a private clone, and work comes back by fetching from a `sandbox-<name>` git remote.
- Commands. `create`, `run`, `exec`, `ls`, `inspect`, `stop`, `rm`, `prune`, `cp`, `port`, `policy`, `secret`, `mcp`, `template`, `kit`, `skills`, `env` for `sbxenv.yaml`, `move` between local and cloud, `tui`, `daemon` for `sandboxd`. `--no-input` fails instead of prompting.
- Programmatic use. No local SDK and no JSON output flag found. A daemon would shell out to `sbx`. The cloud mode has a REST API with an OpenAPI spec and a TypeScript SDK, endpoint `https://api.sandboxes-cloud.docker.com`, behind a paid Docker subscription.
- Network. Host-side proxy for all TCP. Presets `allow-all`, `balanced`, `deny-all`. Rules on host, IP, CIDR, and HTTP method, path, query. Deny beats allow. Under `balanced` or `deny-all` an unmatched request is held for approval. `sbx policy check network` tests a rule before you run. Local and cloud policies are separate stores.
- Secrets. The proxy injects auth headers for AI API calls. The agent sees a sentinel value. Secrets live in the OS keychain, or in a permission-protected file on headless Linux or WSL. SSH agent forwarding is on by default, which is worth turning off for unattended agents.
- Persistence. A sandbox lives until `sbx rm`. Stop and start keep packages and images.
- Agents. Claude Code, Codex, Copilot CLI, Gemini CLI, Kiro, and a plain shell.
- Login required: `sbx login`, with a PAT for headless use.

## devvm

Site: https://devvm.dev/. Repo: https://github.com/devvmhq/devvm. MIT. Release 0.2.0-rc.1. See `syntax.md` for the podcast context.

One VM per project folder, on Lima. Lima uses Virtualization.framework on macOS and QEMU with KVM on Linux.

- Hosts. macOS 13+ or Linux, arm64 or x86_64, Lima 2.2+. WSL2 is not mentioned anywhere. It would need nested virtualization and `/dev/kvm` inside WSL2, so treat it as untested. `devvm doctor` checks.
- Project in. Mounted read-write at the same path. Nothing else from `$HOME` goes in. It refuses to mount `$HOME` itself or its own config dirs. `--clone` gives the VM a clone, and you `git fetch devvm` to review.
- Agents. Claude Code, Codex, opencode, plus pi and Cursor CLI per the README. Installed read-only and pinned, with autoupdate off. Settings, skills and MCP servers go in. History never does.
- Credentials. Placeholders in the VM, real tokens swapped in by a per-VM proxy. One login is shared by every VM for that agent: `devvm agent login claude`, `devvm agent import` copies the host's logins in.
- Network. Tiers `none`, `allowlist` as the default, `internet`, `open`. Rules from `~/.config/devvm/policy` and per-VM policy, never from the project folder, so a repo cannot widen its own sandbox. `devvm network log --json`.
- Ports forward automatically. `devvm code` opens VS Code over Remote-SSH. VMs can link to each other with `devvm link`.
- Config. `~/.config/devvm/config.toml`, hand-written.

The design choices worth copying: policy never comes from the project, agents are pinned read-only, one login is shared across VMs, and a blocked request names the rule that would allow it.

## nono

Repo: https://github.com/always-further/nono, which GitHub now serves as https://github.com/nolabs-ai/nono. Apache-2.0. Pre-1.0. From people on the Sigstore team.

- Kernel confinement, no VM. The README does not name the mechanism.
- The only tool in this survey that lists macOS, Linux and Windows through WSL2 explicitly.
- Domain filtering plus L7 rules on HTTP method and path. Credential injection through a proxy with "phantom tokens".
- Rollback of tracked files from snapshots. A tamper-evident audit log.
- CLI `nono run --profile`, with Rust, Python and C bindings.

A candidate to read closely before orch-guard writes its own Linux sandbox. It works on WSL2, it is a library and not only a CLI, and it has the audit log orch's laws would want.

## microsandbox

Repo: https://github.com/superradcompany/microsandbox. Apache-2.0. Beta.

- libkrun microVMs. Under 100 ms boot, measured on an M1.
- macOS on Apple silicon, Linux with KVM, Windows with WHP. WSL2 not stated.
- Egress allowlist in a `Sandboxfile` or SDK options. Secrets bound to an allowed host.
- `msb` CLI, SDKs for TypeScript, Python, Rust, Go and Ruby, and an MCP server.
- Snapshots and forks: `msb snap create`, `msb fork`.
- Scored 12 of 23 in the SideKernel tests: weak on port forwarding and secrets.

## matchlock

Repo: https://github.com/jingkaihe/matchlock. MIT. Experimental.

- microVM, guest agent over vsock, boots under a second. Linux with KVM, macOS on Apple silicon.
- No host mounts at all. Files go in and out by copy, or through volumes.
- `--allow-host`, `--no-network`. Linux uses an nftables DNAT transparent proxy on 80 and 443. A MITM proxy injects secrets.
- Go, Python and TypeScript SDKs.

## cleanroom

Repo: https://github.com/buildkite/cleanroom. MIT. Early.

- Buildkite's microVM sandbox, a thin layer over SporeVM, which owns VM lifecycle, snapshots, copy-on-write forks and network enforcement.
- Deny-by-default egress in `cleanroom.yaml`. A host-side credential gateway, so secrets never enter the guest.
- Pre-baked warm snapshots, `spore fork --count 100`. Built for CI-scale fan-out.

## Apple `container`

Repo: https://github.com/apple/container. Apache-2.0.

- One lightweight Linux VM per container, on Apple's Containerization package. macOS 26+ on Apple silicon only.
- No egress policy. A building block, not an agent sandbox. Relevant only if orch ever needs a macOS VM tier without Docker.

## Archived or fading

- container-use, https://github.com/dagger/container-use. A container and a git branch per agent through MCP. Archived by Dagger.
- Daytona's public repo, archived in June 2026 per two blogs, with core development private.

## Everything else

wincent's gist lists about fifty more: Agent Safehouse, Fence, Greywall, shai, treebeard, packnplay, ClaudeBox, sandclaude, Trail of Bits' claude-code-devcontainer, Chamber, yoloAI and others. `sources.md` has the gist link. None of them changes the picture above.
