# Sandboxes for orch: research notes

Research only, December 2026. No code. The question: what is the state of the art for sandboxing coding agents, and how would orch use it.

## Files

- `landscape.md`: the taxonomy, what a sandbox has to control, and where the field settled in 2026.
- `local.md`: tools that run on your own machine. Anthropic's `srt`, Claude Code and Codex built-ins, Docker Sandboxes (`sbx`), devvm, nono, microsandbox, matchlock, cleanroom, Apple `container`.
- `hosted.md`: cloud sandbox platforms. E2B, Daytona, Modal, Vercel, Cloudflare, Fly Sprites, Northflank, Deno, Kubernetes agent-sandbox, NVIDIA OpenShell, with published prices.
- `syntax.md`: what the Syntax podcast said, and the devvm tool CJ Reynolds built.
- `orch-fit.md`: how sandboxes map onto orch's harness, backend and host model, and onto `guard/DESIGN.md` milestone 5.
- `sources.md`: every link, grouped.

## Short version

The field has three tiers, and everyone uses the same words for them now.

1. OS confinement on the host kernel. Seatbelt on macOS, bubblewrap, Landlock and seccomp on Linux, AppContainer or a restricted user on Windows. Starts in milliseconds and needs no VM. A kernel bug is an escape. Anthropic's `srt`, Codex CLI, Claude Code's bash sandbox and nono all sit here.
2. A microVM with its own kernel, on your machine. Docker Sandboxes moved to this in 2026 with the standalone `sbx` CLI. devvm, microsandbox, matchlock and SideKernel do the same with Lima, libkrun or Apple's Virtualization.framework.
3. A hosted microVM or gVisor box. E2B, Vercel and Sprites use Firecracker. Modal uses gVisor. Northflank uses Kata. Daytona offers containers or VMs. They differ in persistence and price, not much in isolation.

The part that matters more than the tier is the policy around the box. Every serious tool in 2026 converged on the same three controls:

- Write access limited to the project, or to a clone of it.
- All egress through a host-side proxy with a domain allowlist. Default deny or a "balanced" preset.
- Secrets never enter the box. The proxy swaps a placeholder token for the real one on the way out.

Ry Walker's survey says it best: a microVM says nothing about whether the guest can reach an attacker's server.

## What this means for orch

A sandbox is not a backend and not a harness. It is one of two things, and orch already has a home for both:

- A confinement wrapper around the agent's process on this host. `guard/DESIGN.md` milestone 5 already plans this, with orch-guard launching each agent into bubblewrap, Landlock, Seatbelt or AppContainer and handing it its own socket. `srt` and nono are working references for that design.
- A separate machine. A microVM, a devvm, an `sbx` sandbox or a Sprite is a host with its own kernel. orch already records an agent's host and reads its logs over a link, so a VM tier fits as a linked host.

`orch-fit.md` has the detail and the open questions.

## Confidence

Product facts come from vendor docs and READMEs fetched on 2026-12-05. Benchmark numbers come from vendor-adjacent blogs and disagree with each other. Where a fetch returned a model-made summary instead of the page text, the file says so. Nothing here was installed or run.
