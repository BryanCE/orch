Score: 5/10

## Checks

- OWNER FAIL packages/orch/src/council/stop.ts:7,47,60 Not fixed: `councilStop`, `stopReason`, and `stopRule` still make separate mode decisions.
- DIRECTION PASS packages/orch/src/council/stop.ts:3-4 The imports remain type-only imports from shared types.
- ROOT FAIL packages/orch/src/council/stop.ts:8-10 Not fixed: the ternary sends every mode other than `rounds` to the `score` rule, so a new mode can silently use the wrong behavior.
- DEPTH PASS packages/orch/src/council/stop.ts:47 `stopReason` computes a stop outcome rather than forwarding a call.
- LOCALITY FAIL packages/orch/src/council/stop.ts:7,47,60 Not fixed: a new mode requires changes to three separate decisions in this module, plus its type.
- INTERFACE PASS packages/orch/src/council/stop.ts:47 Signatures use the discriminated `CouncilStop` type without casts or behavior flags.
- SPECULATION PASS packages/orch/src/council/stop.ts:7,47,60 Each function has callers in the command or daemon code.
- DEFENSE PASS packages/orch/src/council/stop.ts:40,53 The index guards handle entries that can be undefined in the supplied means array.
- RESIDUE FAIL packages/orch/src/council/stop.ts:20 Not fixed: `RoundMean` remains exported with no importer.
- NARRATION PASS packages/orch/src/council/stop.ts:1-63 Comments describe the rules and behavior; none narrates a change.
- NAMES PASS packages/orch/src/council/stop.ts:47,49,60 The mode field and latest mean are clear in their local contexts; the names do not block the stated goal.
- SIZE PASS packages/orch/src/council/stop.ts:47-57 `stopReason` determines why a council stops, within three nesting levels.
- TESTS FAIL packages/orch/test/council-handlers.test.ts:119-124 Not fixed: tests cover a partially unscored round but not an all-problem round, so the score-mode no-rise behavior can break without a failing test.
- FAILURE FAIL packages/orch/src/council/stop.ts:30,49-50 Not fixed: all-problem rounds are dropped, then score mode returns null and can keep taking rounds without a stop reason.
- COST FAIL packages/orch/src/council/stop.ts:27-30 Not fixed: `roundMeans` filters all reviews once per distinct round, repeating work quadratically as reviews accumulate.

## Improvements

1. Clear OWNER: make one exhaustive stop-rule function in `council/stop.ts` own mode behavior and text, including the settings-to-rule mapping. Return the display rule and current outcome together; add a `never` exhaustiveness check. Update callers and remove the separate decisions in `councilStop`, `stopReason`, and `stopRule`.
2. Clear ROOT: replace the ternary in `councilStop` with an exhaustive mode switch, so a new mode cannot silently fall through to score behavior.
3. Clear LOCALITY: put each mode's behavior in the single checked switch, so a new mode edits its type and one decision site rather than three.
4. Clear RESIDUE: make `RoundMean` private; no other file imports it.
5. Clear TESTS: add a council-handler test where all reviews in a round have problems and assert the defined score-mode outcome through the public interface.
6. Clear FAILURE: define how a no-score round affects score-mode stopping, then make it yield that outcome rather than silently continuing forever.
7. Clear COST: group reviews by round in one pass in `roundMeans`, then calculate each mean from its group to avoid rescanning the full list.

## Notes

- No subject change since round 2; all seven prior FAILs remain. I agree with HK on OWNER, ROOT, LOCALITY, RESIDUE, TESTS, and FAILURE. I disagree with HK's COST pass: the code filters the full review list once per distinct round, so its work grows quadratically. I also disagree with HK's NAMES failure: `stop` is the mode discriminator, and `last` is the latest mean in this local context; neither blocks the stated goal.
