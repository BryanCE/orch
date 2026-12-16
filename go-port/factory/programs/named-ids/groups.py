#!/usr/bin/env python3
"""Splits errors.txt into helper groups and writes one prompt per group, plus the sites table rows.
usage: groups.py <family-type> <groups-file>
groups-file: one group per line: name<TAB>file-or-dir-prefix ... (space separated). A dir prefix ends with '/'.
A file with errors that no group names goes to group 'rest'."""
import collections
import sys

from paths import HERE, REPO
T = HERE + "/"
CELL = REPO + "/packages/orch-go/"

RULES = """You finish a type change in Go files of a copy of a repo. The ids listed below changed from plain `string` to named types of the package `orchd` (import path `github.com/BryanCE/orch/packages/orch-go/internal/orchd`, each declared like `type AgentId string`). The type checker now reports the errors listed at the end in your files. Fix each error, in your files only.

Ids of this round: {family}

Shared decisions of this round (they hold in every file):
- The agent "key" is the agent id. Wire params and records that carry an agent key, a holder, a spawner, an owner, an actor, a caller, a taker, `by`, `enqueuedBy`, `from` (of a message) or a pack id (a pack is named by its root agent's id) are now orchd.AgentId. Hand structs SpawnRegistration, HostedSpawnRegistration, AgentInput, AgentRow, AgentEnding, SessionAgentInput, TaskRow, NewTask, TaskScope, ScopeQuery, TaskScopeSelection, BackendSpawnOpts, TabSpawnSpec, PreparedAgent, PeerSummary, ControlOutcomeReport, MessagePayload, StateDetectionInput, ResultExtractionInput, SpawnOpts, AgentScopeInput, SpawnPlacementRequest, OpenFleetHomeRequest, ViewerPlanRequest now hold orchd.AgentId in those fields.
- A `target` the user typed (a name or an id) stays `string`. Resolve it to an agent first; use the resolved view's Id after that. Comparing with text: `string(view.Id) == target`.
- orchd.Entity.Key, orchd.StatusRow.Key and orchd.CloseTarget.Key stay `string`: an entity may be a pane with no agent. Where the code already knows the entity is an agent and needs its id, `orchd.AgentId(entity.Key)` is the allowed conversion, written once where the agent is taken from the entity.
- A pane id, a session id, a dispatch id, a task id, a space id stay `string` this round.
- A line reported as "redundant conversion" converts a value that already has the id type: drop the conversion.
- A held screen, a PTY hold, a screen connection (Open, Push, Source, Close) and the `Held`/`HeldTerminal` keys stay `string`: one holds a login terminal too. Pass `string(id)` into them.
- The `agent` field of a notify event (NotifyEvent*, NotifyRequest) and of a bridge notification is a label for people (a name), not an id: it stays `*string`/`string` and gets the agent's name or label, never its id.
- The command lock `holder` is display text ("pid N" or a name): `string`.
- A wire `Target` field (wire.*Params.Target, orchd.*Output.Target, orchd.CloseOutcome.Target, shared.Delivery.Target, CloseOutput.Closed) is text a person reads or types: pass `string(id)` (or a []string built from the ids) into it. This is rule 3, not a mid-code conversion.
- `types.AmbiguousCandidate.Key` and `types.HomeSubject.ID` stay `string` (they also hold groups, panes, spaces): pass `string(id)`.
- A map keyed by agent id becomes `map[orchd.AgentId]X`; a set of agent ids `[]orchd.AgentId`.

Rules:
1. Make the id type flow. Change the type of the local variable, map key or value, slice element, struct field, function parameter or result that holds the id to its named type (`orchd.AgentId`, `map[orchd.AgentId]X`, `[]orchd.AgentId`, `*orchd.AgentId`, a `func(orchd.AgentId) ...` field). That is the fix in most cases. When you change a parameter or a field, fix its uses in your files too.
2. A conversion like `orchd.AgentId(s)` is allowed only where the text enters from outside: a CLI argument or flag, an environment variable, a file, a hand-parsed JSON or text payload, a user-typed target. Never convert in the middle of the code just to silence an error.
3. `string(id)` is allowed only where the id leaves as text: building a message, a log line, a path, a key into a map of plain text, a call into a library that takes text, or a compare with a user-typed target that may be a name or an id (`string(view.Id) == target`). fmt and SQL arguments take the id as is.
4. A function or struct declared in a file NOT in your list (other than the text targets named above) that takes or holds `string` where you now have the id: do not convert. Leave that line as it is and report it (see the final message).
5. Add the orchd import where a file needs it; remove an import that becomes unused.
6. Never add a cast to `any`, `//nolint`, a panic, or a nil-check default. Never delete, skip or weaken a test. In a test an untyped string constant is fine where the id type is expected (`"a1"` converts by itself); write `orchd.AgentId("a1")` only where a variable needs the type.
7. Edit only the files listed. Run no command: no go build, no test, no gofmt. Make exact edits and keep gofmt layout (tabs).
8. Final message, short: `edited: <files>` then one line per line you left under rule 4: `left: <file>:<line> <what> needs <type> in <other file or func>`.

Your files (absolute paths):
{files}

The errors (path:line:col, then the message):
{errors}
"""


def main() -> None:
    family = sys.argv[1]
    groups = []
    for line in open(sys.argv[2]):
        line = line.rstrip("\n")
        if not line or line.startswith("#"):
            continue
        name, specs = line.split("\t")
        groups.append((name, specs.split()))
    by_file = collections.defaultdict(list)
    last = None
    for line in open(T + "errors.txt"):
        line = line.rstrip("\n")
        if line.startswith("\t"):
            if last:
                by_file[last].append(line)
            continue
        loc = line.split("\t")[0]
        last = loc.split(":")[0]
        by_file[last].append(line)
    assigned = collections.defaultdict(list)
    for path in sorted(by_file):
        owner = "rest"
        for name, specs in groups:
            if any(path == s or (s.endswith("/") and path.startswith(s) and "/" not in path[len(s):]) for s in specs):
                owner = name
                break
        assigned[owner].append(path)
    rows = []
    for owner, paths in assigned.items():
        errors = [e for p in paths for e in by_file[p]]
        text = RULES.format(family=family, files="\n".join(CELL + p for p in paths), errors="\n".join(errors))
        open(T + f"prompt-{owner}.txt", "w").write(text)
        print(f"{owner}\t{len(paths)} files\t{len(errors)} lines")
        rows.extend((p, owner) for p in paths)
    open(T + "assigned.tsv", "w").write("".join(f"{p}\t{o}\n" for p, o in rows))


if __name__ == "__main__":
    main()
