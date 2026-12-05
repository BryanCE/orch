# W3: one catalog

Read every file in invariants/findings/. Files named `inv-*.md` and `tests-*.md` hold
invariants; files named `chk-*.md` hold verdicts on them (same ids). Where a verdict says
corrected, the corrected statement replaces the original. Drop every invariant judged false.
Merge duplicates across files (same law, different ids) into one entry that lists every id.

Write invariants/findings/CATALOG.md with three sections, in this order:

## Rule laws
Invariants that are a fact read off the source text: imports, banned calls, constants, file
layout. One line each: `- <ids>: <law>. Fact to extract: <exactly what a script must grep or
parse, and where>.`

## Model laws
Decision functions and state machines with a finite domain. Per entry:
```
### <ids> <law>
Pure function: file:function, or "sql view: <name>", or "none"
Domain: every input and its values, copied from the source entries
Model: every row, copied from the source entries
Properties: the general claims worth proving over the model (one line each)
```

## Data laws
Schema constraints (CHECK, UNIQUE, partial index, FK). One line each:
`- <ids>: <table>: <constraint> (<schema.ts line>)`.

## Open
Every `## Questions` line from every file, deduplicated, with the file it came from.
