# Hosted sandboxes

Cloud platforms that rent you an isolated box per agent or per task. orch runs agents locally today, so these matter only if orch ever places an agent on a rented machine. Prices are as published in Ry Walker's survey, checked 15 September 2026. Verify before relying on them.

## The main platforms

| Platform | Isolation | Persistence | Self-host | Published price |
|---|---|---|---|---|
| E2B, https://e2b.dev | Firecracker microVM | Pause keeps memory and files. Hobby sessions up to 1 h, Pro up to 24 h | Enterprise in your cloud. Open-source infra | Hobby free plus usage. Pro $150/mo plus usage |
| Daytona, https://daytona.io | Container, VM or GPU class | Files survive stop and start. Memory pause on the VM class only | Uncertain since the June 2026 repo archive | $0.0504/vCPU-hr, $0.0162/GiB-hr |
| Modal, https://modal.com | gVisor. Beta VM sandboxes, CPU only | Volumes and snapshots. No in-place resume | No | $0 starter plus $30/mo compute |
| Vercel Sandbox, https://vercel.com/docs/vercel-sandbox | Firecracker | Filesystem saved on stop. Max session 45 min Hobby, 24 h Pro | No | $0.128/active CPU-hr, $0.0212/GB-hr |
| Cloudflare Sandbox, https://developers.cloudflare.com/sandbox | Container in its own VM | Stable Durable Object ID. A stopped container's files are gone unless mounted or backed up | No | Containers plus Workers pricing |
| Fly Sprites, https://fly.io/sprites | Firecracker, full persistent VM | Persistent disk, unlimited checkpoints. Cold sleep drops memory | No | Plans plus meters |
| Northflank, https://northflank.com/product/sandboxes | Kata with Cloud Hypervisor for CPU, gVisor for GPU | Volumes survive pause | BYOC | Not published in the survey |
| Deno Sandbox | Firecracker via Deploy | One writable volume. Snapshots seed roots | No | Pro $20/mo or Builder $200/mo plus overage |
| Runloop, https://runloop.ai | microVM | Disk snapshots. Suspend on Pro | Enterprise VPC | Pro $250/mo plus $0.108/CPU-hr |
| Blaxel, https://blaxel.ai | microVM, now part of Baseten | Standby keeps memory and files | No | $0.0000115/GB-RAM-s |
| AWS AgentCore Code Interpreter | Not specified | Session until expiry. EFS and S3 mounts | VPC | $0.0895/vCPU-hr |
| Docker `sbx --cloud` | microVM | Volumes. TTLs | No | Pay as you go, separate subscription |

Other names in the surveys: Freestyle VMs, Morph, CodeSandbox SDK, Replit, Beam, Coder, Gitpod Flex, Perplexity's Sandbox API, Nebius, DeepInfra, Tembo, Google Agent Sandbox.

## Notes on the ones that fit coding agents

- Fly Sprites is the most coding-agent shaped. Persistent 100 GB disks, roughly 300 ms checkpoint and restore, Claude Code, Codex and Gemini preinstalled and taught to checkpoint. An MCP server lets an agent create Sprites, run commands, checkpoint and set network policy. Flavio Copes notes a restore drops the whole agent session. Simon Willison covered the January launch.
- E2B is the reference API for "give me a box and run code in it". Its strength is pause and resume with memory.
- Cloudflare went GA on 13 April 2026. Containers start 6x faster than before. It added filesystem snapshots in beta, background processes with preview URLs, inotify-based file watching, PTY support and credential injection. Figma runs production agent workloads on it.
- Docker's cloud mode can `sbx move` a sandbox between local and cloud. If orch adopts `sbx` locally, that is a cheap path to remote agents later.

## Self-run infrastructure

- kubernetes-sigs/agent-sandbox, https://github.com/kubernetes-sigs/agent-sandbox. A `Sandbox` custom resource for stateful single-pod workloads. `SandboxWarmPool` keeps pods ready, and a `SandboxClaim` hands one over in milliseconds. Isolation comes from RuntimeClass: gVisor or Kata. Kubernetes blog post 20 March 2026. Overkill for one person's fleet.
- NVIDIA OpenShell, https://github.com/NVIDIA/OpenShell. Alpha, 0.1.0 in the blog post. A policy runtime more than a sandbox. A supervisor outside the sandbox, YAML policy compiled to OPA/Rego and checked per outbound request, network rules editable live while filesystem and process rules are fixed at creation, a formal prover that checks a new rule against the current one, and a human approval flow the agent cannot approve itself. Runs on Docker, Podman, Kubernetes or VMs. The approval and prover ideas line up with orch's grants and the `Grants*.bend` laws.
- OpenSandbox, ComputeSDK, Quilt, Zeroboot. Listed in Ry Walker's survey. ComputeSDK is one API over many providers.

## What the surveys recommend

From michaellivs.com, February 2026:

- A CLI tool on the user's machine: OS primitives, because users will not install Docker for a CLI.
- A CLI agent in the cloud: full VMs, with Sprites named.
- A web agent: gVisor for simple cases, microVMs like E2B or Vercel for maximum isolation.

From Ry Walker, September 2026: choosing a sandbox means choosing four things at once. The boundary, the persistence model, the network and credential policy, and how much of the agent workflow you build yourself. Pilot it. Measure cold start and resume separately, interrupt writes, check which files and processes come back, test blocked destinations, and record idle storage cost.
