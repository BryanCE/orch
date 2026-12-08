Score: 5/10

## Checks

- OWNER FAIL packages/orch/src/council/stop.ts:47,60 `stopReason` and `stopRule` each decide the mode; a mode's behavior has two owners.
- DIRECTION PASS packages/orch/src/council/stop.ts:3-4 Imports only public types; dependencies point outward to shared types.
- ROOT PASS packages/orch/src/council/stop.ts:47-63 Stop behavior lives in the council stop module, its owning domain.
- DEPTH PASS packages/orch/src/council/stop.ts:47 `stopReason` computes the stop outcome; it is not a forwarding wrapper.
- LOCALITY FAIL packages/orch/src/types/council.ts:51 and packages/orch/src/council/stop.ts:47,60 A new stop mode must update the union and both mode decisions, so the likeliest new-case change is split across modules and functions.
- INTERFACE PASS packages/orch/src/council/stop.ts:47 Uses the discriminated `CouncilStop` type and no behavior-switching boolean or cast.
- SPECULATION PASS packages/orch/src/council/stop.ts:7,47,60 Each exposed function is used by council handlers or commands.
- DEFENSE PASS packages/orch/src/council/stop.ts:49-51 Empty means and absent streak entries are states the code handles; no missing-value default hides a case.
- RESIDUE PASS packages/orch/src/council/stop.ts:1-63 No unused export, compatibility shim, commented-out code, or old-shape branch.
- NARRATION PASS packages/orch/src/council/stop.ts:1-63 Comments describe the council rule and its rationale, not a change or a restatement of a line.
- NAMES PASS packages/orch/src/council/stop.ts:7,14,26,47,60 Names use council-domain terms.
- SIZE PASS packages/orch/src/council/stop.ts:47-57 `stopReason` determines why the council stops; its conditions stay within three nesting levels.
- TESTS PASS packages/orch/test/council-handlers.test.ts:72-112 Covers round limits, target score, patience, and unscored reviews through the council handlers.
- FAILURE PASS packages/orch/src/council/stop.ts:49-56 Empty means and absent streak data produce the defined continue outcome; no thrown failure is swallowed.
- COST FAIL packages/orch/src/council/stop.ts:27-30 `roundMeans` filters all reviews once per distinct round, repeatedly scanning the growing review list on the stop path.

## Improvements

1. Clear OWNER and LOCALITY: centralize mode interpretation in one exhaustive `switch (stop.stop)` function in `council/stop.ts`, returning both the displayed rule and stop outcome. Add a `never` exhaustiveness check so a new `CouncilStop` variant cannot compile until handled; update callers and remove the duplicated mode decisions in `stopRule` and `stopReason`.
2. Clear COST: group reviews by round in one pass in `roundMeans`, then compute each mean from its group. This removes the repeated full-list filter.

## Notes

-