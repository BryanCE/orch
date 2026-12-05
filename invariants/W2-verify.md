# W2: try to break each invariant

Read-only. Your input is one findings file, named in your prompt. For every `## I-...` section
in it, open each file:line it cites and the code around it, and try to falsify the law:
- Is the cited line real, and does it enforce what the Statement says?
- Is there any writer, migration-free code path, raw SQL, or caller that can produce a state
  the law forbids? grep for every writer of the table, column or function involved.
- Is the Domain complete? Copy every enum member from the code.
- Is the Model complete? For a decision or state machine, re-derive every row from the code
  yourself and compare.

Write `invariants/findings/<your agent name>.md`, one section per input invariant, same id:

```markdown
## <same id> <same title>
Verdict: confirmed | corrected | false
Why: one or two lines, with file:line.
Corrected statement: only when Verdict is corrected.
Model: the full re-derived table or transition list, every row, when the input had one or
should have had one. Copy enum members from the code.
Pure function: the exported function (file:function) whose inputs are exactly the Domain,
when one exists. Otherwise "none".
```

Then add up to 5 new invariants you found in the same code, in the W1 format
(invariants/W1-survey.md), numbered `I-<your agent name>-<n>`.
