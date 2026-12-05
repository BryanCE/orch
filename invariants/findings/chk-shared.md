## I-inv-shared-1 An agent is within the space ceiling only when the ceiling is null or its space exactly matches the ceiling.
Verdict: confirmed
Why: `withinSpaceCeiling` implements the stated null shortcut and otherwise delegates to `sameSpace`, which requires two non-nullish equal values (`packages/orch/src/shared/space.ts:24-37`).
Model: ceiling null -> true; non-null ceiling -> true iff agentSpace is non-nullish and equal to ceiling.
Pure function: `packages/orch/src/shared/space.ts:withinSpaceCeiling`

## I-inv-shared-2 Unscoped or `all` space listings return the original items; otherwise only same-space items remain.
Verdict: confirmed
Why: `scopeToSpace` returns the exact input array for `all` or null current space; otherwise filters using `sameSpace` (`packages/orch/src/shared/space.ts:41-52`).
Model: all=true -> unchanged; all=false and currentSpace=null -> unchanged; all=false and currentSpace non-null -> retain only same-space items.
Pure function: `packages/orch/src/shared/space.ts:scopeToSpace`

## I-inv-shared-3 Minted agent IDs contain exactly ten lowercase alphanumeric characters.
Verdict: confirmed
Why: The guard uses the declared alphabet and fixed length, and minting verifies its generated id (`packages/orch/src/shared/agent-id.ts:22-43`). Other agent-id constructors read rows, not mint IDs.
Model: string matching `^[0123456789abcdefghijklmnopqrstuvwxyz]{10}$` -> true; every other value -> false.
Pure function: none

## I-inv-shared-4 A bridge message has exactly one recognized action shape and required string fields.
Verdict: corrected
Why: The discriminator and required fields are checked (`packages/orch/src/shared/bridge-message.ts:68-86`), but extra properties are accepted; abort accepts any record with `action: "abort"`.
Corrected statement: `isBridgeMessage` accepts a record with action dispatch/steer and string text; answer with string text/questionId and null-or-string optionId; model with string model; or abort. Extra properties are not rejected.
Model: dispatch, steer -> text string; answer -> text/questionId strings and optionId null or string; model -> model string; abort -> true; other action or non-record -> false. Additional properties do not affect acceptance.
Pure function: `packages/orch/src/shared/bridge-message.ts:isBridgeMessage`

## I-inv-shared-5 Agent notices are accepted only as question notices with all required fields and valid question options.
Verdict: corrected
Why: Required fields and option kinds are validated (`packages/orch/src/shared/bridge-message.ts:43-64`), but extra properties are allowed, including on options.
Corrected statement: `isAgentNotice` requires the listed question fields and every option to have string id/label and a recognized kind; it does not reject additional properties.
Model: notice must be question; agentId, questionId, question strings; askedAt number; options array and every option has string id/label and kind in `allow-once`, `allow-always`, `reject-once`, `reject-always`, `choice`; otherwise false. Additional properties are allowed.
Pure function: `packages/orch/src/shared/bridge-message.ts:isAgentNotice`

## I-inv-shared-6 Council names begin with an alphanumeric and contain only alphanumerics, hyphens, or underscores.
Verdict: confirmed
Why: `COUNCIL_NAME` is the stated anchored ASCII regular expression (`packages/orch/src/council/layout.ts:6`).
Model: first character alphanumeric and all remaining characters in the listed set -> match; otherwise no match.
Pure function: none

## I-inv-shared-7 Council round files must contain a score line with the council's denominator and a score no greater than its scale, plus an Improvements heading.
Verdict: confirmed
Why: Parsing requires an unsigned decimal score, matching denominator, score no greater than scale, and exact `## Improvements` line (`packages/orch/src/council/round-file.ts:31-54`).
Model: absent score line -> refuse; denominator != scale -> refuse; score > scale -> refuse; missing Improvements heading -> refuse; otherwise accept parsed review.
Pure function: `packages/orch/src/council/round-file.ts:parseRoundFile`

## I-inv-shared-8 A council round is not advanced while any review in its last round remains unscored.
Verdict: confirmed
Why: `councilRound` refuses when `stillWriting` returns any member, and `stoppedBecause` also bypasses stop checks then (`packages/orch/src/daemon/server/council.ts:101-114, 184-188`).
Model: at least one last-round review with `scoredAt === null` -> round refused; none -> eligible for subsequent stop-rule checks.
Pure function: none

## I-inv-shared-9 A council cannot take a round after it is closed.
Verdict: confirmed
Why: `openCouncil` refuses non-null `closedAt`; `councilRound` calls it before advancing (`packages/orch/src/daemon/server/council.ts:95-99, 183-185`).
Model: closedAt null -> open; closedAt non-null -> refused.
Pure function: none

## I-inv-shared-10 A council with the rounds stop rule stops when its run count reaches the configured rounds; a score-rule council stops at target or after patience is exceeded by its non-rising streak.
Verdict: confirmed
Why: `stopReason` checks the rounds threshold, then missing mean and target, then trailing flat streak (`packages/orch/src/council/stop.ts:47-55`).
Model: rounds: `run >= rounds` -> stop, else continue. score: no mean -> continue; last mean >= targetScore -> stop; otherwise stop iff the trailing non-rising streak, excluding its first round, has length greater than patience.
Pure function: `packages/orch/src/council/stop.ts:stopReason`
