---
name: orch-council
description: Run a council with the orch CLI. Agents on different models score one subject, a plan, a UI or a change, round by round, and you improve it between rounds. Use when the user asks for a council, a multi-model review, or scored review rounds.
allowed-tools: Bash, Read
---

# orch-council

A council is several agents on different models that score one subject and list what would
improve it. You are the lead and the members only review. You read their reviews, improve the
subject, and send it back for the next round, until the stopping point.

You are the subject's author, so you never judge it to the members. A council is worth its
cost only when each member scores the files alone. orch tells every member that your text is
an author's claim, to check and not to trust. Write it so there is nothing to discount: what
to read, the user's goal, what changed. No praise, no case for the design, no score to aim at.

Read `orch help council` before the first command. It describes the build that is installed.

## The brief

A council costs one run per member per round, so it starts from a brief. Write these four
lines before you convene:

- **Subject.** The exact files under review, and what in them you may change.
- **Goal.** What the user wants the subject to do, in their words, as outcomes a member can
  find in the files: "a new harness is one file under `extensions/` and no edit elsewhere" is
  a goal. "Is good" is not. orch gives every member a fixed set of design checks, OWNER,
  DIRECTION, ROOT, DEPTH, LOCALITY and the rest, each PASS or FAIL with file and line, and
  the score comes from the PASS count. The goal adds only what the checks do not name.
- **Stopping point.** What ends the council before its last round, when the user named
  something: every member at 8 or above, or one round only. With nothing named, the council
  runs to the stop its `council.stop` setting gives.
- **Work.** Who makes the changes between rounds: you, a subagent, or a fleet through the
  `orch` skill. With nothing named, pick what fits the size of the work.

Take each line from the user's request. A subject or a goal the request leaves open is a
question for the user, and a guess spends every round on the wrong target. Done when all four
lines are written and the user has seen them. When nothing was open, show the brief and
convene in the same turn.

## The loop

```bash
orch council convene plan-review \
  --prompt "Review the plan in plan.md. Goal: a new harness is one file under extensions/ and no edit elsewhere." --with plan.md
orch monitor                          # arm through the Monitor tool, unless one is armed
orch council scores plan-review       # once every member is done
orch council round plan-review "Rewrote section 2 and added the rollback steps." --with plan.md
orch council close plan-review
```

1. **Convene.** First fix what you already know is wrong, and run the project's checks, so
   the rounds go to what you cannot see. Name the council for its subject. `--prompt`
   carries the brief's subject and goal and nothing else: not why the design is the way it
   is, not what you think of it, not what a member should expect to find. `--with` names
   each file a member must read. The members are the user's `council.models` setting, one
   per model, each at the thinking level the setting gives it.
   Done when the command reports round 1 sent to every member.
2. **Wait.** Arm `orch monitor` unless one is armed. Done when every member of the round has reported `DONE`.
3. **Read.** Run `orch council scores <council>`. Each member's review is `round-<n>.md` in
   its own directory, `.orch/councils/<council>/<member>/` unless the `council.directory`
   setting moves it. Its improvements are its path to the top score: one for each FAIL,
   most important first. Done when the table shows no `running` and you have read every
   member's file.
4. **Improve.** Each member's `## Checks` lists its FAILs with file and line. Fix every FAIL
   on OWNER, DIRECTION and ROOT first: each is a **core problem**, and the fix goes in the
   part that owns it, with the established pattern that fits. A plan builds that fix first,
   as its own change. Then fix each other FAIL in the subject itself. Each fix serves a state
   that exists now. Skip a FAIL when the cited line does not show it, or when it rests on a
   state that does not exist, and keep a one-line reason that cites the file or the user's
   words. A member's `## Notes` holds nits and questions, and leaves the score as it is.
   Answer each question, and take a nit only when it costs little. Spend each round on the
   FAILs: a test, helper or guard goes in when it clears a FAIL. Done when each FAIL is
   fixed or has its reason, and the subject passes its own checks: a plan reads whole, code
   passes the project's gate.

   **Workarounds are the alarm**: a subject that gains branches, adapters or copies of another
   part's internals on each round fails ROOT, whether or not a member said so. When the core
   fix reaches past what the brief lets you change, tell the user in one line, "X builds
   beside Y in Z; the fix is to change Y.", and wait.
5. **Summarize.** Tell the user in a few lines: which round this was and how many remain
   (in `score` mode: the target, and how many rounds in a row the mean has not risen),
   each member's score and the mean with the change from the round before, the checks that
   still FAIL and for which members, which core fixes you made, and what you skipped and why.
6. **Check the stopping point.** When it is reached, go to step 7. Otherwise send the next
   round in the same turn, `orch council round <council> "<what changed, what you left and
   why>"`, and go back to step 2. Each member reads the subject again, checks the FAILs of
   its own review from the round before against the change, rescores the subject, and reads
   what the others wrote in the round before.

   The round text is facts: each FAIL you fixed and where, the answer to each question in a
   member's notes, each skipped improvement and the one-line reason. Name the member that asked for a skipped one, and give the reason:
   - The other members outweighed it. Name them and their reason.
   - The subject solves the same problem another way. Say where.
   - It is outside the subject, or wrong. Say how.
   The member judges the reason and scores as it sees fit. Never ask a member to stop marking
   the subject down, never call an item settled, and never say how well a change worked. Only
   the user settles an item: quote the ruling as theirs, `The user ruled: "<their words>"`.

7. **Finish.** Report every round's scores, what moved across the rounds, and what is still
   open. The last round's changes are unscored, so say that. Ask the user one question: close
   the council, or raise the setting the refusal named and go on: `council.rounds` in `rounds`
   mode, `council.target_score` or `council.patience` in `score` mode. On their word, run
   `orch council close <council>`. The review files stay.

## The stopping point

The council reaches its stopping point at the first of these:

- The brief's stopping point is met.
- The council reached the stop its `council.stop` setting gives. `rounds`, the default, is
  a hard stop on token use: the council runs `council.rounds` rounds. `score` runs until a
  round's mean reaches `council.target_score`, or the mean fails to rise for
  `council.patience` + 1 rounds in a row; the user turns it on on purpose. The title of
  `orch council scores` names the stop, and the line under the table says when it is reached.
  orch refuses a round past it, and the user is the one who raises the setting.
- The user says stop.
- No member lists a FAIL. The subject has reached the bar, and the nits left over are yours
  to take or leave.
- A round's scores match the round before and the members list nothing new. The council has
  said what it has to say.

## A ruling mid-council

When the user rules on something the members are scoring, the members must hear it, or they
keep scoring against it.

- While a round runs: `orch council message <council> "The user ruled: \"<their words>\""`. It
  reaches every member still writing the round, and names each member that had finished.
- Between rounds, and for each member the message named: open the next round's text with the
  ruling, quoted the same way.
- A message carries the user's rulings and nothing else. It is never your argument.
- Change the subject to match the ruling before the next round.

## Ask first

Ask the user, in one message that holds every open question, and go on from the same step
once they answer:

- A subject or a goal the request leaves open.
- `council.models` is empty and `convene` says so. The user picks the members, in the
  `council.models` row of `orch settings`, in its Project view.
- Two members want opposite changes, and choosing between them changes the goal.
- An improvement most members ask for reaches outside the subject.
- A core fix that reaches past what the brief lets you change, from step 4.
- A command exits with `orch grant <id>`. Give the user that line, wait until they say it
  ran, then run the same command again.

Everything else you decide yourself, and the summary says what you decided.

## What a member can do

- A member reads files and has no shell. It runs no test, no build and no `git diff`.
- Hand it what a command would show as a file through `--with`: a saved diff, test output, a
  screenshot.
- It writes in its own directory only, one file per round.
- With `council.context` set to `fresh`, orch clears its session before round 2 and each round
  after. It remembers no round before, so the text of each round carries the whole brief again
  (the subject, the goal, the files to read) and then what changed. It still reads what the
  other members wrote in the round before.

## When something is off

- `?` in the scores: that member's file carried no score orch could read. The line under the
  table says what was wrong. Tell the member in the text of the next round.
- `-` in the scores: the round did not reach that member. The `round` command printed why.
- `orch council round` is refused while a member of the round before still runs. Wait for its
  `DONE`, or run `orch peek <member>` when it looks stuck.
- A launch is refused because a harness cannot run a read-only agent. Tell the user which
  harnesses the refusal names. The lineup is theirs to change.
- A member's name is refused as longer than 32 characters. It is the council's name and the
  model, so convene under a shorter council name.
