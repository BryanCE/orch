# What Syntax said

No Syntax host is building a sandbox. The tool you heard about is devvm, made by CJ Reynolds, who is on the Syntax team. Scott Tolinski brought it up on episode 1058.

## Episode 1058, "Can we still be proud of what we build?"

- Date: 25 November 2026. Hosts: Scott Tolinski and Wes Bos.
- Page: https://syntax.fm/show/1058/can-we-still-be-proud-of-what-we-build
- Transcript: https://syntax.fm/show/1058/can-we-still-be-proud-of-what-we-build/transcript
- Segment "How Are You Sandboxing Your Agents Locally?" at about 24:36. The show notes link https://devvm.dev/.

A listener asked how people stop agents going rogue locally. Scott admitted he doesn't do a good job of it, then said CJ Reynolds had just released a video on using VMs for agents and made it simple with devvm. He described it as giving each agent a VM to work inside, and said it handles cloud authentication across VMs.

Wes said nobody is really using sandboxes and people are just YOLOing it, and that there hasn't been much of a problem yet. He expects the big providers' auto modes to catch rogue commands. He also told a story about a Railway developer whose agent went poking around a competitor.

The same episode name-checks Conductor, T3 Code, OpenCode, Pi, Augment, Orca and Herdr. Herdr is one of orch's plexers.

## The devvm video

"stop getting hacked: use devvm", a Syntax video from 6 November: https://syntax.fm/videos/stop-getting-hacked-use-devvm. The page names the presenter only as CJ. The surname comes from Scott on episode 1058.

Tool details are in `local.md` under devvm. In short: one Lima VM per project folder, only the project mounted, agents pinned read-only inside, placeholder tokens swapped by a per-VM proxy, egress tiers with `allowlist` as the default, MIT, version 0.2.0-rc.1. macOS and Linux. WSL2 not mentioned.

## Earlier episodes

- Episode 982, "Bots Are Ruining the Internet", https://syntax.fm/show/982/bots-are-ruining-the-internet/transcript. Wes: everybody is building the sandbox right now, Cloudflare is a sandbox, Vercel is a sandbox. They talked about Deno's sandbox launch, and Wes described the pattern of running AI-written code with access to what it needs and nothing else.
- Episode 1007, "8 Tech Choices to Lock In Before Agentmaxxing", https://syntax.fm/show/1007/8-tech-choices-to-lock-in-before-agentmaxxing/transcript. No sandbox content.
