# How sandboxes fit orch

Notes, not a plan. Read against `docs/rules/harness-plexer.md`, `docs/rules/agent-model.md`, `docs/rules/layers.md` and `guard/DESIGN.md`.

## What orch already has

- `guard/DESIGN.md` milestone 5: "orch-guard launches every agent into its sandbox with its own socket." The design names bubblewrap or Landlock with an unprivileged user namespace on Linux, a separate user or a sandbox profile on macOS, and AppContainer or a separate user on Windows. Inside, the agent sees its project and its own orch socket, and nothing of orch's store, keys or token. The sandbox is what makes the identity proof work: the agent cannot reach any socket but its own, so the socket names the agent.
- The deno runtime option. `src/runtime.ts` already runs the harness shims under deno with scoped `--allow-read`, `--allow-write`, an env allowlist and no network. That confines orch's shims, not the agent.
- Linked hosts. `src/hosts/link.ts` holds one ssh link per host in `settings.hosts`, running `orch host serve` there and speaking daemon RPC to that host's orchd. Every agent's host is stored, and Rule 20's one log reader goes over the link for an agent on another host.
- Worktrees per agent. `src/worktrees/agent.ts` forks a worktree named for the agent. That worktree is the obvious write scope for a sandbox.

## A sandbox is not a new backend

The backend slot holds the agent's process and its stdio: a herdr or tmux pane, orchd itself, or nothing. A sandbox does not hold stdio. A herdr pane can run `srt claude` and stay a herdr pane. So making "sandbox" a backend would weld two axes together, which `agent-model.md` forbids.

The research splits sandboxes into two shapes, and each already has a place in orch's model.

### Shape 1: confinement on this host

`srt`, nono, bubblewrap, Landlock, Seatbelt, AppContainer. The agent's process runs on this kernel, under a policy. What changes at spawn is the command line and environment: the harness's argv gets a launcher in front of it, and the launcher gets a policy.

- It composes with every backend. A pane runs the wrapped command, `held` and `headless` spawn the wrapped command.
- It is the same agent on the same host. Environment gains a fact: the policy it runs under.
- This is milestone 5. orch-guard is the launcher.
- Its parts are the same ones every 2026 tool converged on: write scope, read deny list, an egress proxy with an allowlist, and placeholder credentials.

### Shape 2: a separate machine

Docker `sbx`, devvm, microsandbox, matchlock, a Sprite, an E2B box. The agent's process runs on another kernel. To orch that is another host.

Two ways to wire it:

- Run an orchd inside the VM and link it as a host. The agent's process, log and worktree live on that host, Rule 20 and Rule 21 already cover reading and driving it, and nothing new crosses the CLI. The cost is an orchd per VM, and the link needs a way in: ssh today, maybe vsock or a forwarded socket later. `sbx` and devvm both forward ports and devvm already does VS Code over Remote-SSH, so ssh into the VM is realistic.
- Treat the VM as a placement for a process orchd starts with `sbx exec` or `limactl shell`. Lighter, but the agent's presence RPC has to reach this host's orchd from inside the VM, and the egress proxy has to allow it. That puts a hole in the sandbox aimed at orch's control socket, which is exactly what milestone 5 is trying to remove.

The linked-host route fits the model better. The VM is a host whose orchd runs only that VM's agents.

## Capabilities, not ids

Rule 9 says branch on capabilities. A sandbox provider would declare what it does, and doctor would check each claim against the machine. The facts the research says matter:

- Own kernel or shared kernel.
- Write scope: project only, a clone, or wider.
- Read deny list: can it hide `$ORCH_DIR`, `~/.ssh`, cloud credentials.
- Egress: none, allowlist, open. Whether a blocked request can wait for approval, as `sbx balanced` does.
- Credential injection: placeholder tokens, or real secrets in the env.
- Live policy change: `srt --control-fd`, `sbx policy`, OpenShell's live network rules.
- Snapshot and rollback: none, files only, files and memory.
- Nested sandbox: can a harness's own bash sandbox start inside it.
- Docker inside: `sbx` and devvm's docker layer have it, OS confinement does not.
- A decision log: `devvm network log --json`, `sbx --cloud policy log`, nono's audit log.

## Things the research says orch has to decide

1. Fail closed. Claude Code fails open when bubblewrap is missing. Ubuntu 24.04's AppArmor blocks unprivileged user namespaces and breaks both Claude Code's and Codex's Linux sandboxes. If a setting says agents run sandboxed, doctor has to prove the sandbox starts, and spawn has to refuse when it does not.
2. The orch socket inside the sandbox. Every OS-confinement tool blocks Unix sockets by default. `srt` needs `allowUnixSockets` with a path. With orch-guard, the path is the agent's own socket and nothing else. Without orch-guard, it would be orchd's shared socket, which gives the agent the same reach it has today.
3. Hide orch from the agent. `denyRead` on `$ORCH_DIR`, `orch.db`, orch's ssh keys and token. `guard/DESIGN.md` already says this. Claude Code's default lets bash read most of the disk, so it does not happen unless orch sets it.
4. Policy never comes from the project. devvm reads rules only from its own config, never the project folder, so a cloned repo cannot widen its own box. orch's composition already lives in `$ORCH_DIR/settings.json`. Keep the sandbox policy there and nowhere in the repo.
5. Harness built-ins. Claude Code has a bash sandbox switched on by `--settings`, and Codex has `sandbox_mode`. These are per-harness flags and would live on the adapter, like `WorkerPolicy` maps onto harness flags today. They cover only the commands the harness spawns. Wrapping the harness in an outer sandbox and also turning on its inner one runs into the nesting problem. Pick one per agent, or allow weaker nesting knowingly.
6. Egress for a coding agent. The allowlist has to include the model API hosts, the git remote, package registries the project uses, and for shape 2 the link back. `sbx balanced` and devvm `allowlist` ship baseline lists worth reading before writing orch's.
7. Credentials. The consensus is a host-side proxy that swaps placeholder tokens. That proxy is trusted code and holds every real key. In orch's design it belongs next to orch-guard, not in orchd.
8. Work leaving the box. Clone mode in `sbx` and devvm returns work by `git fetch` from a remote named for the sandbox. orch already gives each agent its own worktree and branch, so mounting only that worktree gets the same review step without a second clone.
9. Approval for blocked requests. `sbx` holds an unmatched request for approval. OpenShell keeps a proposal pending until a human approves, and the agent cannot approve its own. That is orch's grant flow with a hardware signature. A blocked egress request could become a grant.
10. Windows and WSL2. Bryan's machines run WSL2. On WSL2, bubblewrap works when user namespaces are allowed, `srt` and Codex both support it, and nono lists it. `sbx` on Linux wants Ubuntu 24.04 with KVM and does not list WSL2, so on a Windows box the native Windows `sbx` is the supported path. devvm needs Lima with KVM, and WSL2 is untested.

## Candidates to read before milestone 5

- `srt` source, for how it builds bubblewrap and Seatbelt profiles, the proxy over bind-mounted Unix sockets, the seccomp socket filter, and `--control-fd`. Closest existing implementation of the Linux and macOS parts.
- nono, for a Rust library that already runs on macOS, Linux and WSL2, with an audit log and phantom tokens. orch-guard is Rust, so nono may be a dependency instead of a reference.
- `srt`'s Windows alpha, for the dedicated user, the WFP filter keyed on its SID, and the restricted token. That is the Windows half of milestone 5 almost exactly.
- devvm's network tier and policy-file layout, for a shape-2 VM tier on a Lima host.
- Docker `sbx` policy model, for the preset names and the approval-on-unmatched behaviour.
- OpenShell's prover, for the idea of checking that a policy change never widens access. orch already proves grant laws in Bend.

## Open questions for Bryan

- Is milestone 5's OS confinement enough, or does orch also want a VM tier? A kernel exploit escapes shape 1. Shape 2 costs an orchd per VM, or a socket hole.
- Does a sandbox policy belong per agent, per worker policy, or per space?
- Should orch adopt `srt` or nono as the confinement layer, or should orch-guard own its own, as the design implies?
- Does a blocked egress request become a grant that needs a hardware signature, or a softer prompt?
