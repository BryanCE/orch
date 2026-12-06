# Sources

Fetched 2026-12-05. A note follows a link when the fetch returned a model-made summary instead of the page text, or failed.

## Catalogues and surveys

- wincent, "List of coding agent sandboxes": https://gist.github.com/wincent/2752d8d97727577050c043e4ff9e386e. About 90 entries, grouped by isolation mechanism. Updated 2 Dec 2026. The best single index.
- michaellivs.com, "A thousand ways to sandbox an agent", Feb 2026: https://michaellivs.com/blog/sandbox-comparison-2026/
- Ry Walker, "AI Agent Sandboxes Compared", checked 15 Sep 2026: https://rywalker.com/research/ai-agent-sandboxes. The author runs Tembo, one of the entries.
- Northflank, "Best microVM sandboxes for AI coding agents", 6 Oct 2026: https://northflank.com/blog/best-microvm-sandboxes-for-ai-coding-agents. Vendor post.
- Northflank, "Best sandboxes for coding agents": https://northflank.com/blog/best-sandboxes-for-coding-agents
- Luis Cardoso, "A field guide to sandboxes for AI": https://luiscardoso.dev/blog/sandboxes-for-ai. Fetch got HTTP 429. Not read.
- Penligent, "Sandboxes for Coding Agents": https://www.penligent.ai/hackinglabs/sandboxes-for-coding-agents/. Not read.
- awesome lists: https://github.com/restyler/awesome-sandbox, https://github.com/webcoyote/awesome-AI-sandbox, https://github.com/bureado/awesome-agent-runtime-security
- Comparison blogs, vendor-adjacent, numbers disagree:
  - https://www.superagent.sh/blog/ai-code-sandbox-benchmark-2026
  - https://blog.logrocket.com/comparing-ai-agent-sandbox-platforms-e2b-modal-daytona-and-more/
  - https://drydock.si/guides/e2b-vs-daytona-vs-modal
  - https://temps.sh/blog/best-e2b-alternatives-ai-sandboxes-2026
  - https://www.startuphub.ai/ai-news/artificial-intelligence/2026/daytona-vs-e2b-vs-modal-vs-vercel-sandbox-2026
  - https://mastra.ai/articles/best-ai-agent-sandbox-platforms

## Papers

- SideKernel, a usable microVM sandbox for AI coding agents on macOS, Oct 2026: https://arxiv.org/abs/2610.02456. Results table read from a model-made summary.
- AI Code Sandboxes, a comparative security study, part 1: https://arxiv.org/pdf/2606.08433. Not read.
- Coding Agents in KVM, practical containment with limited resources: https://arxiv.org/pdf/2611.12823. Not read.
- Kairos, transactional security enforcement at the system boundary for LLM agents: https://arxiv.org/pdf/2610.18457. Not read.
- Sandman, a sandbox service for production agentic RL: https://arxiv.org/pdf/2610.39711. Not read.

## Anthropic and OpenAI

- sandbox-runtime, `srt`: https://github.com/anthropics/sandbox-runtime. README read, the tail as a model summary.
- npm package: https://www.npmjs.com/package/@anthropic-ai/sandbox-runtime
- Claude Code sandboxing: https://code.claude.com/docs/en/sandboxing
- Claude Code sandbox environments: https://code.claude.com/docs/en/sandbox-environments
- Codex sandboxing: https://developers.openai.com/codex/concepts/sandboxing, which redirects to https://learn.chatgpt.com/docs/sandboxing. Partly a model summary.
- Gemini CLI sandbox: https://geminicli.com/docs/cli/sandbox/. Not read.

## Docker Sandboxes

- Overview: https://docs.docker.com/ai/sandboxes/
- Architecture: https://docs.docker.com/ai/sandboxes/architecture/
- Isolation: https://docs.docker.com/ai/sandboxes/security/isolation/
- Policies: https://docs.docker.com/ai/sandboxes/security/policy/
- Local policy: https://docs.docker.com/ai/sandboxes/governance/access-controls/local/
- Cloud network policy: https://docs.docker.com/ai/sandboxes/cloud/network-policy/
- Install: https://docs.docker.com/ai/sandboxes/install/
- FAQ: https://docs.docker.com/ai/sandboxes/faq/
- Cloud API and SDK: https://docs.docker.com/ai/sandboxes-api/
- `sbx` CLI reference: https://docs.docker.com/reference/cli/sbx/
- `sbx policy allow network`: https://docs.docker.com/reference/cli/sbx/policy/allow/network/
- Product page: https://www.docker.com/products/docker-sandboxes/

## devvm and Syntax

- devvm: https://devvm.dev/, repo https://github.com/devvmhq/devvm
- devvm network tiers: https://devvm.dev/docs/safety/network/. The tail is a model summary.
- devvm coding agents: https://devvm.dev/docs/using/coding-agents/. The tail is a model summary.
- devvm settings: https://devvm.dev/docs/using/settings/
- devvm install: https://devvm.dev/docs/getting-started/install/
- devvm attack vectors: https://devvm.dev/docs/safety/attack-vectors/. Not read.
- Syntax 1058: https://syntax.fm/show/1058/can-we-still-be-proud-of-what-we-build/transcript
- Syntax video, "stop getting hacked: use devvm": https://syntax.fm/videos/stop-getting-hacked-use-devvm
- Syntax 982: https://syntax.fm/show/982/bots-are-ruining-the-internet/transcript
- Syntax 1007: https://syntax.fm/show/1007/8-tech-choices-to-lock-in-before-agentmaxxing/transcript

## Local runtimes

- nono: https://github.com/nolabs-ai/nono, formerly https://github.com/always-further/nono
- microsandbox: https://github.com/superradcompany/microsandbox
- matchlock: https://github.com/jingkaihe/matchlock
- cleanroom: https://github.com/buildkite/cleanroom, built on SporeVM https://github.com/sporevm/sporevm
- Apple container: https://github.com/apple/container
- container-use, archived: https://github.com/dagger/container-use
- bubblewrap: https://github.com/containers/bubblewrap
- Landlock Island: https://github.com/landlock-lsm/island
- nsjail: https://github.com/google/nsjail
- gVisor: https://github.com/google/gvisor
- Firecracker: https://github.com/firecracker-microvm/firecracker
- Cloud Hypervisor: https://github.com/cloud-hypervisor/cloud-hypervisor
- libkrun: https://github.com/containers/libkrun
- Kata Containers: https://github.com/kata-containers/kata-containers
- Lima: https://github.com/lima-vm/lima
- Trail of Bits devcontainer for Claude Code: https://github.com/trailofbits/claude-code-devcontainer
- Agent Safehouse: https://github.com/eugene1g/agent-safehouse
- Fence: https://github.com/use-tusk/fence
- Greywall: https://github.com/greyhavenhq/greywall
- treebeard, a worktree sandbox with copy-on-write and network gating: https://github.com/divmain/treebeard
- agent-win-sandbox, a Windows restricted-user sandbox: https://github.com/fmuecke/agent-win-sandbox

## Hosted

- E2B: https://e2b.dev
- Daytona: https://daytona.io
- Modal: https://modal.com/blog/top-code-agent-sandbox-products
- Vercel Sandbox: https://vercel.com/docs/vercel-sandbox
- Cloudflare Sandbox docs: https://developers.cloudflare.com/sandbox
- Cloudflare GA post: https://blog.cloudflare.com/sandbox-ga
- Cloudflare GA changelog, 13 Apr 2026: https://developers.cloudflare.com/changelog/post/2026-04-13-containers-sandbox-ga/
- Cloudflare, "Containers rebuilt to scale agent sandboxes": https://blog.cloudflare.com/faster-agent-sandboxes/
- Fly Sprites: https://fly.io/sprites
- Sprites checkpoint and restore: https://fly.io/sprites/checkpoint-restore.md
- Fly, "Your AI coding agent needs more than a sandbox": https://fly.io/learn/sprites-for-ai-agents/
- Simon Willison on Sprites: https://simonwillison.net/2026/Jan/9/sprites-dev/
- Flavio Copes on Sprites: https://flaviocopes.com/sprites/
- Northflank sandboxes: https://northflank.com/product/sandboxes
- Runloop: https://runloop.ai/
- Blaxel: https://blaxel.ai
- Freestyle VMs: https://www.freestyle.sh/products/vms
- Perplexity Sandbox API: https://www.perplexity.ai/hub/blog/sandbox-api-isolated-code-execution-for-ai-agents

## Kubernetes and policy layers

- kubernetes-sigs/agent-sandbox: https://github.com/kubernetes-sigs/agent-sandbox
- Agent Sandbox docs: https://agent-sandbox.sigs.k8s.io/docs/
- Kubernetes blog, 20 Mar 2026: https://kubernetes.io/blog/2026/03/20/running-agents-on-kubernetes-with-agent-sandbox
- NVIDIA OpenShell: https://github.com/NVIDIA/OpenShell
- OpenShell docs: https://docs.nvidia.com/openshell/latest/about/overview.html
- OpenShell developer blog: https://developer.nvidia.com/blog/add-runtime-controls-to-ai-agents-with-nvidia-openshell
- Cupcake, OPA hooks: https://github.com/eqtylab/cupcake
- nah, allow, ask or block guard for Claude Code: https://github.com/manuelschipper/nah
- punkgo-jack, Merkle-logged audit: https://github.com/PunkGo/punkgo-jack
