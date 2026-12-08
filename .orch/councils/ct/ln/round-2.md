Score: 5/10

## Checks

- OWNER FAIL packages/orch/src/council/stop.ts:7,47,60 Still unchanged: `councilStop`, `stopReason`, and `stopRule` make separate mode decisions; one stop mode has multiple owners.
- DIRECTION PASS packages/orch/src/council/stop.ts:3-4 The imports remain type-only imports from shared types.
- ROOT FAIL packages/orch/src/council/stop.ts:8-10 The ternary maps every non-`rounds` mode to `score`; adding a mode can silently use the score rule instead of exposing a missing case.
- DEPTH PASS packages/orch/src/council/stop.ts:47 `stopReason` computes a stop outcome rather than forwarding a call.
- LOCALITY FAIL packages/orch/src/council/stop.ts:7,47,60 Still unchanged: adding a mode requires edits to three mode decisions in this module, in addition to its type.
- INTERFACE PASS packages/orch/src/council/stop.ts:47 Signatures use the discriminated `CouncilStop` type without casts or behavior flags.
- SPECULATION PASS packages/orch/src/council/stop.ts:7,47,60 Each function has callers in the command or daemon code.
- DEFENSE PASS packages/orch/src/council/stop.ts:40,53 The index guards handle possible undefined entries in the supplied means array.
- RESIDUE FAIL packages/orch/src/council/stop.ts:20 `RoundMean` is exported but has no importer; the repo search finds only its definition and local uses.
- NARRATION PASS packages/orch/src/council/stop.ts:1-63 Comments describe the rules and behavior; none narrates a change.
- NAMES PASS packages/orch/src/council/stop.ts:7,14,26,47,60 Names use council-domain terms.
- SIZE PASS packages/orch/src/council/stop.ts:47-57 `stopReason` determines why a council stops, within three nesting levels.
- TESTS FAIL packages/orch/test/council-handlers.test.ts:119-124 Tests cover a partly unscored round, but not a round where every review has a problem; that current state can let the score-mode no-rise rule break without a test failing.
- FAILURE FAIL packages/orch/src/council/stop.ts:30,49-50 When every review has a problem, `roundMeans` drops the round and `stopReason` returns null; score mode can keep taking rounds without a stop reason.
- COST FAIL packages/orch/src/council/stop.ts:27-30 `roundMeans` filters the full reviews array for every distinct round, repeating work quadratically as reviews accumulate.

## Improvements

1. Clear OWNER: make one exhaustive stop-rule function in `council/stop.ts` the owner of mode behavior and text, including the settings-to-rule mapping. Return the displayed rule and current stop outcome together; use an exhaustive switch with a `never` check. Update callers and remove the separate mode decisions in `councilStop`, `stopReason`, and `stopRule`.
2. Clear ROOT: replace the ternary at `councilStop` with an exhaustive mode switch (or the unified function above) so a new mode cannot silently fall through to score behavior.
3. Clear LOCALITY: after centralizing mode handling, put each mode's behavior in that single switch so adding a mode edits the union and its one checked case, not three decisions.
4. Clear RESIDUE: make `RoundMean` private; no other file imports it.
5. Clear TESTS: add a council-handler test where all reviews in a round have problems and assert the defined score-mode outcome, so the no-rise behavior is exercised through the public interface.
6. Clear FAILURE: define how a no-score round contributes to score-mode stopping (for example, count it as no rise), then make `roundMeans` and `stopReason` return that defined outcome rather than silently continuing forever.
7. Clear COST: group reviews by round in one pass in `roundMeans`, then calculate each mean from its group to avoid rescanning the full array.

## Notes

- No change since round 1, so its OWNER, LOCALITY, and COST failures remain. I agree with HK's additional ROOT and RESIDUE findings, and with its concern that all-problem rounds can continue score mode indefinitely. I disagree with HK's COST pass: `roundMeans` performs a full review scan per distinct round (stop.ts:27-30), so its work grows quadratically. I also do not count the index guards as a DEFENSE failure: the input type permits sparse arrays, so those entries can be undefined.
