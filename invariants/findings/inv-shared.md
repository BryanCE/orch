## I-inv-shared-1 An agent is within the space ceiling only when the ceiling is null or its space exactly matches the ceiling.
Statement: `withinSpaceCeiling(agentSpace, ceiling)` returns `ceiling === null || sameSpace(agentSpace, ceiling)`; `sameSpace` requires both values non-nullish and equal.
Kind: decision
Enforced at: packages/orch/src/shared/space.ts:24-26
Relied on at: packages/orch/src/shared/space.ts:29-38
Tested by: none
Strength: enforced
Domain: agentSpace and ceiling are `string | null | undefined` and `string | null`.
Model: ceiling null -> true; non-null ceiling -> true iff agentSpace is non-nullish and equal to ceiling.

## I-inv-shared-2 Unscoped or `all` space listings return the original items; otherwise only same-space items remain.
Statement: `scopeToSpace` returns `items` unchanged if `opts.all` or `currentSpace === null`, else filters by `sameSpace(spaceOfKey(keyOf(item)), currentSpace)`.
Kind: decision
Enforced at: packages/orch/src/shared/space.ts:31-38
Relied on at: packages/orch/src/shared/space.ts:31-38
Tested by: none
Strength: enforced
Domain: `opts.all` is boolean; `currentSpace` is `string | null`.
Model: all=true -> unchanged; all=false and currentSpace=null -> unchanged; all=false and currentSpace non-null -> retain only same-space items.

## I-inv-shared-3 Minted agent IDs contain exactly ten lowercase alphanumeric characters.
Statement: `isAgentId` accepts only strings matching `^[0123456789abcdefghijklmnopqrstuvwxyz]{10}$`, and `mintAgentId` checks its result with that guard.
Kind: decision
Enforced at: packages/orch/src/shared/agent-id.ts:22-26, packages/orch/src/shared/agent-id.ts:29-36, packages/orch/src/shared/agent-id.ts:41-43
Relied on at: packages/orch/src/shared/agent-id.ts:29-36
Tested by: none
Strength: enforced
Domain: characters `0123456789abcdefghijklmnopqrstuvwxyz`; length 10.
Model: string matching the pattern -> true; every other value -> false.

## I-inv-shared-4 A bridge message has exactly one recognized action shape and required string fields.
Statement: `isBridgeMessage` accepts `dispatch`/`steer` with string `text`; `answer` with string `text`, string `questionId`, and null-or-string `optionId`; `model` with string `model`; or `abort`.
Kind: decision
Enforced at: packages/orch/src/shared/bridge-message.ts:72-88
Relied on at: packages/orch/src/shared/bridge-message.ts:98-106
Tested by: none
Strength: enforced
Domain: actions `dispatch`, `steer`, `answer`, `model`, `abort`.
Model: dispatch, steer -> text string; answer -> text/questionId strings and optionId null or string; model -> model string; abort -> true; any other action or non-record -> false.

## I-inv-shared-5 Agent notices are accepted only as question notices with all required fields and valid question options.
Statement: `isAgentNotice` requires `notice === "question"`, string agentId/questionId/question, numeric askedAt, and an array whose every element passes `isQuestionOption`; options require string id/label and a recognized kind.
Kind: decision
Enforced at: packages/orch/src/shared/bridge-message.ts:43-60
Relied on at: packages/orch/src/shared/bridge-message.ts:43-60
Tested by: none
Strength: enforced
Domain: notice `question`; option kind is the domain accepted by `isQuestionOptionKind`.
Model: all listed checks pass -> true; otherwise false.

## I-inv-shared-6 Council names begin with an alphanumeric and contain only alphanumerics, hyphens, or underscores.
Statement: `COUNCIL_NAME` is `/^[A-Za-z0-9][A-Za-z0-9_-]*$/`.
Kind: decision
Enforced at: packages/orch/src/council/layout.ts:6
Relied on at: packages/orch/src/council/layout.ts:6
Tested by: none
Strength: enforced
Domain: ASCII letters, digits, `-`, `_`.
Model: first character alphanumeric and all remaining characters in the listed set -> match; otherwise no match.

## I-inv-shared-7 Council round files must contain a score line with the council's denominator and a score no greater than its scale, plus an Improvements heading.
Statement: `parseRoundFile` refuses a missing score line, denominator unequal to scale, score above scale, or missing `## Improvements` heading.
Kind: decision
Enforced at: packages/orch/src/council/round-file.ts:29-54
Relied on at: packages/orch/src/daemon/server/council.ts:157-158
Tested by: none
Strength: enforced
Domain: score and denominator are parsed as decimal integers; scale is the council's scale.
Model: absent score line -> refuse; denominator != scale -> refuse; score > scale -> refuse; missing Improvements heading -> refuse; otherwise accept parsed review.

## I-inv-shared-8 A council round is not advanced while any review in its last round remains unscored.
Statement: `stoppedBecause` returns null while `stillWriting` finds an unscored review for the last round; `councilRound` refuses when that set is nonempty.
Kind: state-machine
Enforced at: packages/orch/src/daemon/server/council.ts:73-78, packages/orch/src/daemon/server/council.ts:151-153
Relied on at: packages/orch/src/daemon/server/council.ts:151-153
Tested by: none
Strength: enforced
Domain: review `scoredAt` null or non-null; last round number.
Model: at least one last-round review with `scoredAt === null` -> round refused; none -> eligible for subsequent stop-rule checks.

## I-inv-shared-9 A council cannot take a round after it is closed.
Statement: `openCouncil` refuses a council whose `closedAt` is non-null.
Kind: state-machine
Enforced at: packages/orch/src/daemon/server/council.ts:67-71
Relied on at: packages/orch/src/daemon/server/council.ts:148-149
Tested by: none
Strength: enforced
Domain: `closedAt` null or non-null.
Model: closedAt null -> open; closedAt non-null -> refused.

## I-inv-shared-10 A council with the rounds stop rule stops when its run count reaches the configured rounds; a score-rule council stops at target or after patience is exceeded by its non-rising streak.
Statement: `stopReason` implements the rounds comparison, target-score comparison, then flat-streak test.
Kind: decision
Enforced at: packages/orch/src/council/stop.ts:39-50
Relied on at: packages/orch/src/daemon/server/council.ts:80-82
Tested by: none
Strength: enforced
Domain: stop mode `rounds` or `score`; inputs include run count, round means, rounds/targetScore/patience.
Model: rounds: `run >= rounds` -> stop, else continue. score: no mean -> continue; last mean >= targetScore -> stop; otherwise stop iff trailing non-rising streak excluding its first round has length greater than patience.

## Questions
- None.
