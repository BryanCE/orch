# W3 Twins: the generated type is the only declaration

Module: packages/orch-go. Every pair below is `internal/<hand type> ~ internal/<generated type>`. The generated type (in `internal/orchd`, or `types.SettingsFile*` from the settings schema) is the one source of truth. The hand type is a second declaration of the same shape, and it drifts.

## Rules for every section
- Delete the hand type. Every use takes the generated type on the right, in every package.
- Where field names differ (`ID` against `Id`), callers use the generated names. Where the generated type makes a field a pointer or a slice pointer, callers follow it. Never edit a `*.gen.go` file.
- No converter between the two types, no wrapper, no alias, no type with the old name left behind.
- A pair that only shares a shape but means different things in the domain is a false twin: do not merge it. Note it as "false twin: <pair>: <one line why>" in your final report, and go on with the next pair. A false twin is not a stop.
- No `any`, no casts, no `//nolint`. Do not edit `.golangci.yml`, any `*-baseline.json`, or `tools/`.
- Check: `go run ./tools/twins` lists none of your pairs as a twin ("gone from the code; run -prune" is correct; I prune).
- Verify: `go vet` on the packages you touched (a compile check; it writes no file). A compile error only in a package you did not touch is another agent's work in progress: report pending.

## W1 Twins for lint-g1
- `internal/types.AgentWorktree` ~ `internal/orchd.AgentWorktree`
- `internal/types.AttemptRow` ~ `internal/orchd.TaskAttempt`
- `internal/types.BridgeNotification` ~ `internal/orchd.NotifyRequest`
- `internal/types.ControlOutcome` ~ `internal/orchd.ControlOutcomeBody`
- `internal/types.Peer` ~ `internal/orchd.PeerViewPeer`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## W2 Twins for lint-g4
- `internal/types.CheckResult` ~ `internal/orchd.CheckFinding`
- `internal/types.DoctorBackendReport` ~ `internal/orchd.CheckBackend`
- `internal/types.GuardChallenge` ~ `internal/orchd.GrantChallengeResult`
- `internal/grants/garm.challengeReply` ~ `internal/orchd.GrantChallengeResult`
- `internal/daemon/server/handlers.signerTestOutcome` ~ `internal/orchd.GrantTestResultAsked`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## W3 Twins for lint-g7
- `internal/types.HarnessSection` ~ `internal/orchd.ModelsHarnessOutput`
- `internal/adapters.ClaudeModel` ~ `internal/orchd.HarnessModel`
- `internal/adapters.SessionData` ~ `internal/orchd.SessionOutput`
- `internal/adapters.TokenTotals` ~ `internal/orchd.ReportedTokens`
- `internal/acp.entryWire` ~ `internal/orchd.SessionViewEntry`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## W4 Twins for lint-g8
- `internal/types.ReapCandidateInput` ~ `internal/orchd.ReapCandidate`
- `internal/types.SpawnRegistration` ~ `internal/orchd.AdoptAgentBody`
- `internal/types.SessionAgentIdentity` ~ `internal/orchd.QuestionOption`
- `internal/store.AgentEnvironment` ~ `internal/orchd.AgentEnvironment`
- `internal/store.IntakeRecord` ~ `internal/orchd.PackIntake`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## W5 Twins for lint-g10
- `internal/types.HeldPtySettings` ~ `internal/types.SettingsFilePty`
- `internal/types.WorktreeConfig` ~ `internal/types.SettingsFileWorktrees`
- `internal/worktrees.WorktreeReview` ~ `internal/orchd.WorktreeReview`
- `internal/hosts.HostSettings` ~ `internal/orchd.Host`
- `internal/identity.CallerCredentialData` ~ `internal/orchd.Caller`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## W6 Twins for di-control
- `internal/daemon/server.eventLine` ~ `internal/orchd.EventLine`
- `internal/daemon/server.replyLine` ~ `internal/orchd.ReplyLine`
- `internal/daemon/server/council.councilReview` ~ `internal/orchd.CouncilReview`
- `internal/protocol/wire.Request` ~ `internal/orchd.RequestLine`
- `internal/notify.Mail` ~ `internal/orchd.NotifyMail`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## W7 Twins for di-events
- `internal/agent.peerViewParams` ~ `internal/orchd.PeerViewRequest`
- `internal/commands/index.approvedReport` ~ `internal/orchd.ReviewApproveOutput`
- `internal/commands/verbs.questionRow` ~ `internal/orchd.QuestionsRowOutput`
- `internal/shared.Delivery` ~ `internal/orchd.DispatchOutput`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

