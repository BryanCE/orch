#!/usr/bin/env python3
"""The factory: the causes of go-port/todo.md, one place of work per cause, and one gate that commits.

The subject (the line `subject: <cause>` of the list) is worked in the checkout. A second cause at the same time
gets a git worktree on its own branch, and its landing is a merge. Nothing of the factory lives outside the repo.

  status                      the list, the places of work, the last full check of the checkout
  measure                     run the full check on the checkout as it is now
  cell <cause>                the place of work of a cause: the checkout for the subject, else a new git worktree
  run <cause> <dir> <cmd...>  run a command in the place of the cause, in <dir> below its root
  check <cause> [<pkg>...]    the fast check of packages (dirs below packages/orch-go); none: those changed since the last clean check
  rebase <cause>              a worktree only: put its branch on the checkout's commit
  land <cause>                pre-gate, then the gate: one full check and one commit (for a worktree, one merge)
  close                       land the subject when each of its tasks passed its check
  prove <cause>               run the proof of a cause in the checkout
  prune                       lower each guard baseline of a clean checkout to the real counts, and commit
  park <cause> <reason...>    set a cause aside, with the reason
  report                      Bryan's verb: write report.html, open it in the browser, keep it live
  hook pre|start|stop         the Claude Code hooks
"""
import fcntl
import fnmatch
import html
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import time
import urllib.parse
from concurrent.futures import ThreadPoolExecutor, wait
from contextlib import contextmanager
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parent.parent
CONFIG = json.loads((HERE / "factory.json").read_text())
# What the factory keeps for itself on this machine: locks, logs, built guards, marks. It is in the repo, and git ignores it.
STATE = REPO / CONFIG["state"]
WORKTREES, LOGS = REPO / CONFIG["worktrees"], STATE / "logs"
LEDGER, DOC, PAGE = HERE / "ledger.jsonl", HERE.parent / "todo.md", HERE / "report.html"
# The findings of the last full check of the checkout.
BASE = STATE / "checkout.json"
TOOL = "python3 go-port/factory/f.py"


# ---------- the list and the ledger

def causes():
    """The causes of the one work doc: each `### cause: <id>` block with its title, point, proof and covers lines. `covers: -` covers nothing."""
    listed = []
    for block in re.split(r"^### cause: ", DOC.read_text(), flags=re.MULTILINE)[1:]:
        name, _, body = block.partition("\n")
        fields = dict(line.split(": ", 1) for line in body.split("\n\n")[0].splitlines() if ": " in line)
        listed.append({"id": name.strip(), "title": fields["title"], "point": fields["point"], "proof": fields["proof"],
                       "opens": [pattern for pattern in fields.get("opens", "").split(", ") if pattern],
                       "covers": [name for name in fields["covers"].split() if name != "-"], "method": fields.get("method", ""),
                       "measure": fields.get("measure"), "from": int(fields.get("from", 0)), "to": int(fields.get("to", 0))})
    return listed


def cause_named(name):
    for cause in causes():
        if cause["id"] == name:
            return cause
    known = ", ".join(cause["id"] for cause in causes())
    sys.exit(f"factory: no cause '{name}'. The list is frozen: {known}.\n"
             "A finding outside the list is one line under 'Not in the list' in go-port/todo.md. It is not work.")


def events():
    """Each entry of the ledger. A last line that another process writes at this moment is not complete JSON yet, and is skipped."""
    if not LEDGER.exists():
        return []
    lines = [line for line in LEDGER.read_text().splitlines() if line.strip()]
    entries = []
    for number, line in enumerate(lines):
        try:
            entries.append(json.loads(line))
        except json.JSONDecodeError:
            if number < len(lines) - 1:
                raise
    return entries


RECORDED = []


def record(event, cause, **facts):
    entry = {"at": time.strftime("%Y-%m-%d %H:%M:%S"), "event": event, "cause": cause, **facts}
    with LEDGER.open("a") as ledger:
        ledger.write(json.dumps(entry) + "\n")
    RECORDED.append(event)


def of_cause(entry, name):
    return (entry["cause"] or "").split(".")[0] == name


def state_of(name, history):
    """done: its latest proof passed. parked: set aside. cell: it has a place of work. open: nobody works on it."""
    mine = [entry for entry in history if of_cause(entry, name)]
    proofs = [entry for entry in mine if entry["event"] in ("landed", "proved") and "proved" in entry]
    if proofs and proofs[-1]["proved"]:
        return "done"
    if mine and mine[-1]["event"] == "parked":
        return "parked"
    return "cell" if place_of(name) else "open"


def open_causes():
    history = events()
    return [cause for cause in causes() if state_of(cause["id"], history) in ("open", "cell")]


def subject():
    """The one problem in work: the outer loop. The doc names it in the line `subject: <cause>`."""
    named = re.search(r"^subject: (\S+)$", DOC.read_text(), re.MULTILINE)
    return named[1] if named else None


# ---------- git and the places of work

GIT_LOCK_TRIES = 60


def git(tree, *arguments, message=None):
    """Run git in tree, again while another git process holds the repository lock. The caller reads the exit code and the text."""
    for _ in range(GIT_LOCK_TRIES):
        done = subprocess.run(["git", "-C", str(tree), "-c", "core.quotePath=false", *arguments], capture_output=True, text=True, input=message)
        held = re.search(r"Unable to create '([^']+\.lock)'", done.stderr) if done.returncode else None
        if not held:
            return done
        clear_stale_lock(held.group(1))
        time.sleep(1)
    return done


GIT_LOCK_STALE_SECONDS = 120


def clear_stale_lock(windows_path):
    """Remove a git lock that no git process held for longer than a git write takes."""
    lock = Path(subprocess.run(["wslpath", "-u", windows_path], capture_output=True, text=True).stdout.strip() if ":" in windows_path else windows_path)
    if lock.exists() and time.time() - lock.stat().st_mtime > GIT_LOCK_STALE_SECONDS:
        lock.unlink(missing_ok=True)


class GitFailed(Exception):
    """A git command that must pass did not."""


def git_lines(tree, *arguments):
    """The lines that a git command prints. The command must pass."""
    done = git(tree, *arguments)
    if done.returncode:
        raise GitFailed(f"git {' '.join(arguments)} failed in {tree}:\n{(done.stdout + done.stderr).strip()}")
    return [line for line in done.stdout.splitlines() if line]


def checkout_commit():
    return git_lines(REPO, "rev-parse", "HEAD")[0]


def worktree_of(name):
    return WORKTREES / f"factory-{name}"


def branch_of(name):
    return f"{CONFIG['branch_prefix']}{name}"


def place_of(name):
    """Where a cause is worked: its git worktree when it has one, the checkout when it is the subject, else None."""
    tree = worktree_of(name)
    if tree.is_dir():
        return tree
    return REPO if name == subject() else None


def place(cause):
    """Where a command of the cause runs: its worktree when it has one, else the checkout, where every agent works."""
    return place_of(cause["id"]) or REPO


def places():
    """Each place of work by its cause: the subject in the checkout, and each cause that has a worktree."""
    named = {name: REPO for name in [subject()] if name}
    for tree in sorted(WORKTREES.glob("factory-*")) if WORKTREES.is_dir() else []:
        if tree.is_dir():
            named[tree.name.removeprefix("factory-")] = tree
    return named


def base_of(tree):
    """The commit that the change of a place is counted from: HEAD for the checkout; for a worktree, the commit where its branch left the checkout's."""
    return "HEAD" if tree == REPO else git_lines(tree, "merge-base", "HEAD", checkout_commit())[0]


def changed_files(tree):
    """Each gated file that the place changed, committed or not, by its path from the root."""
    gated = CONFIG["gated"]
    return sorted({*git_lines(tree, "diff", "--name-only", base_of(tree), "--", *gated),
                   *git_lines(tree, "ls-files", "--others", "--exclude-standard", "--", *gated)})


def text_at(tree, commit, path):
    """The text of a file at a commit; nothing when the commit has no such file."""
    done = git(tree, "show", f"{commit}:{path}")
    return done.stdout if done.returncode == 0 else ""


def save_round(tree, title):
    """Commit each edit of a worktree as one round on its branch. A worktree with no edit gets no commit."""
    git_lines(tree, "add", "-A")
    if git(tree, "diff", "--cached", "--quiet").returncode:
        git_lines(tree, "commit", "-m", title)


def rebase_stopped(tree):
    """Whether a rebase of the worktree waits for its owner to merge a conflict."""
    return any(Path(git_lines(tree, "rev-parse", "--path-format=absolute", "--git-path", folder)[0]).exists() for folder in ("rebase-merge", "rebase-apply"))


def unmerged(tree):
    return git_lines(tree, "diff", "--name-only", "--diff-filter=U")


MARKER = re.compile(r"^(<<<<<<<|>>>>>>>) ", re.MULTILINE)


def rebase(cause):
    """A worktree takes what landed in the checkout: `git rebase` on the checkout's commit. A conflict stays in the file with git's markers until its owner merges it; then rebase again."""
    name, tree = cause["id"], place(cause)
    if tree == REPO:
        print(f"'{name}' is the subject: it is worked in the checkout, on the checkout's branch. There is nothing to rebase.")
        return
    if rebase_stopped(tree):
        marked = [path for path in unmerged(tree) if MARKER.search(read_text(tree / path))]
        if marked:
            sys.exit("factory: merge each conflict in its file and delete the markers, then rebase again:\n  " + "\n  ".join(marked))
        git_lines(tree, "add", "-A")
        done = git(tree, "-c", "core.editor=true", "rebase", "--continue")
    else:
        save_round(tree, f"Go port: {name} round")
        done = git(tree, "rebase", checkout_commit())
    if rebase_stopped(tree):
        sys.exit(f"rebase of {name}: real conflicts. Each file holds both sides between git's markers. Merge it, delete the markers, then rebase again:\n  " + "\n  ".join(unmerged(tree)))
    if done.returncode:
        sys.exit(f"factory: the rebase of {name} failed:\n{(done.stdout + done.stderr).strip()}")
    print(f"rebased {name} on the checkout's commit {checkout_commit()[:8]}. No conflict.")


def remove_worktree(name):
    """A cause that is done leaves no worktree: its branch is in the checkout's."""
    if git(REPO, "worktree", "remove", str(worktree_of(name))).returncode == 0:
        git(REPO, "branch", "-d", branch_of(name))


@contextmanager
def locked(name, wait=True):
    """Hold the lock file `name` below the root. With wait off, it yields False at once when another process holds it."""
    STATE.mkdir(parents=True, exist_ok=True)
    with (STATE / name).open("a") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | (0 if wait else fcntl.LOCK_NB))
        except BlockingIOError:
            yield False
            return
        yield True


def one_at_a_time(wait=True):
    """The gate: one full check at a time."""
    return locked("gate.lock", wait)


def at_the_gate():
    """The cause whose landing runs now, or None."""
    mark = STATE / "landing"
    if not mark.exists():
        return None
    with one_at_a_time(wait=False) as free:
        return None if free else mark.read_text().strip()


# ---------- the check and its findings

ANSI = re.compile(r"\x1b\[[0-9;]*m")
POSITION = re.compile(r"(\.[a-z]+):\d+(:\d+)?")
DURATION = re.compile(r"\b\d+m\d+(\.\d+)?s\b|\b\d+(\.\d+)?m?s\b")
EXITED = re.compile(r"Exited with code [1-9]|exit status [1-9]")
CHATTER = re.compile(r"Exited with code|exit status|^Done in|^\s*$|\d+ new findings|^check NEXT|^check FAIL")
GATE_LINE = re.compile(r"check: (ok|FAIL)\s+(\S+)(.*)")
LATER = re.compile(r"later: (\d+) lines, shown by `(.+)`")
# A baseline line that waits for a prune is an improvement, not a finding.
STALE = re.compile(r"the count fell|gone from the code")


def labelled(printed):
    """Each line of `bun check` as (check label, content). A line no check printed is dropped."""
    for line in ANSI.sub("", printed).splitlines():
        parts = re.split(r"\s+\| ", line, maxsplit=2)
        if len(parts) < 2:
            continue
        script, rest = parts[0].strip(), parts[1:]
        named = re.fullmatch(r"\S+ check: (\S+)", rest[0].strip())
        if named and len(rest) == 2:
            yield f"{script}/{named[1]}", rest[1]
        else:
            yield script, re.sub(r"^\S+ check: ?", "", " | ".join(rest))


def tidy(line):
    return DURATION.sub("", POSITION.sub(r"\1", line)).strip()


def gate_findings(label, lines):
    """The findings of the Go gate: per failed check, its compile errors, its failed tests, or its FAIL lines."""
    found, check, tests = set(), None, []
    for line in lines:
        header = GATE_LINE.match(line.strip())
        if header:
            check = header[2] if header[1] == "FAIL" else None
            later = re.search(r"later: (\d+) lines", header[3])
            if later:
                found.update(f"{label}/{check} #{count}" for count in range(int(later[1])))
                check = None
            continue
        if check is None or CHATTER.search(line):
            continue
        if check == "vet":
            error = re.match(r"(\S+\.go):\d+(?::\d+)?: (.*)", line.strip())
            if error:
                found.add(f"{label}/vet {error[1]}: {error[2]}")
        elif check == "test":
            failed_test = re.match(r"\s*--- FAIL: (\S+)", line)
            failed_package = re.match(r"FAIL\s+(\S+)", line)
            if failed_test:
                tests.append(failed_test[1])
            elif failed_package:
                found.update(f"{label}/test {failed_package[1]}.{name}" for name in tests or ["(build)"])
                tests = []
            elif line.startswith("panic:"):
                found.add(f"{label}/test {tidy(line)}")
        elif is_finding(line):
            found.add(f"{label}/{check} {tidy(line)}")
    return found


def is_finding(line):
    """Whether a guard's line refuses a landing: a FAIL line that is no stale baseline line and no summary."""
    return "FAIL" in line and not STALE.search(line) and not CHATTER.search(line)


def later_findings(printed, tree):
    """The findings of each Go check that the gate only counted: run the command that the gate names for it."""
    later = [(f"{label}/{header[2]}", LATER.search(header[3])[2]) for label, content in labelled(printed)
             for header in [GATE_LINE.match(content.strip())] if header and LATER.search(header[3])]

    def shown(check_and_command):
        check, command = check_and_command
        done = subprocess.run(on_host(shlex.split(command)), cwd=tree / CONFIG["gate_dir"], capture_output=True, text=True)
        lines = (done.stdout + done.stderr).splitlines()
        return check, {f"{check} {tidy(line)}" for line in lines if is_finding(line)}

    with ThreadPoolExecutor() as pool:
        return dict(pool.map(shown, later))


def findings(printed):
    """What `bun check` found wrong, as a set of lines that stay the same from one run to the next."""
    by_label = {}
    for label, content in labelled(printed):
        by_label.setdefault(label, []).append(content)
    found = set()
    for label, lines in by_label.items():
        if not any(EXITED.search(line) for line in lines):
            continue
        if any(GATE_LINE.match(line.strip()) for line in lines):
            found |= gate_findings(label, lines)
        else:
            found |= {f"{label} {tidy(line)}" for line in lines if not CHATTER.search(line)}
        found.add(f"{label} failed")
    return found


def checks_that_ran(printed):
    """Each check that reported. The Go gate stops at a compile error, so its later checks do not run."""
    ran = set()
    for label, content in labelled(printed):
        ran.add(label)
        header = GATE_LINE.match(content.strip())
        if header:
            ran.add(f"{label}/{header[2]}")
    return ran


def check(tree, log):
    """Run the one check in tree. Returns its findings and the checks that ran; the full text goes to log."""
    if not (tree / "node_modules").exists():
        subprocess.run(on_host(CONFIG["install"]), cwd=tree, check=True, capture_output=True)
    LOGS.mkdir(parents=True, exist_ok=True)
    try:
        done = subprocess.run(on_host(CONFIG["check"]), cwd=tree, capture_output=True, text=True, timeout=CONFIG["check_timeout_s"])
        printed, exit_code = done.stdout + done.stderr, done.returncode
    except subprocess.TimeoutExpired as late:
        printed, exit_code = f"{late.stdout or ''}\ncheck | timed out: Exited with code 1", 1
    log.write_text(ANSI.sub("", printed))
    detailed = later_findings(printed, tree)
    found = {finding for finding in findings(printed) if finding.split(" #")[0] not in detailed}
    found = found.union(*detailed.values())
    if exit_code != 0 and not found:
        found.add("check failed and printed no finding that the factory reads")
    return {"findings": sorted(found), "ran": sorted(checks_that_ran(printed))}


def keep_measure(result):
    """Hold the result of a full check of the checkout, for the page and the status."""
    STATE.mkdir(parents=True, exist_ok=True)
    BASE.write_text(json.dumps({"at": time.strftime("%Y-%m-%d %H:%M"), "commit": checkout_commit()[:8], **result}))


def measure():
    """The lead's verb: the full check of the checkout as it is now."""
    with one_at_a_time():
        result = check(REPO, LOGS / "checkout.txt")
        keep_measure(result)
    record("measured", None, findings=len(result["findings"]))
    print(checkout_line())


# ---------- what a landing may not do

def opened(path, cause):
    return any(fnmatch.fnmatch(path, pattern) for pattern in cause.get("opens", []))


def counted(line):
    key, _, count = line.rpartition(" ")
    return (key, int(count)) if key and count.isdigit() else (line, 1)


def baseline_counts(folder):
    """The count in each guard baseline of folder, by `<stem>:<habit or linter>` for a baseline that names them, else by its stem."""
    counts = {}
    for file in sorted(folder.glob("*-baseline.json")):
        stem = file.name.removesuffix("-baseline.json")
        for key, count in map(counted, read_lines(file)):
            name = f"{stem}:{key.split()[-1]}" if stem in CONFIG["named_baselines"] else stem
            counts[name] = counts.get(name, 0) + count
    return counts


def uncovered(counts, listed):
    """Each (name, count) above 0 that no cause of the list covers: a count that the page would leave out of the percent."""
    covered = {name for cause in listed for name in cause["covers"]}
    return sorted((name, count) for name, count in counts.items() if count > 0 and name not in covered)


def has_method(cause):
    """Whether the cause names how its sites change: `program <command>`, or `hand <reason>`."""
    kind, _, rest = cause["method"].partition(" ")
    return kind in ("program", "hand") and bool(rest.strip())


def site_count(cause):
    """The sites of a cause: from minus to, or fewer when the checkout counts fewer now."""
    span = cause["from"] - cause["to"]
    return min(span, count_now(cause) - cause["to"]) if cause["measure"] else span


def without_program(listed):
    """Each cause over `program_sites` sites that names no method, with its sites."""
    return [(cause["id"], sites) for cause in listed for sites in [site_count(cause)] if sites > CONFIG["program_sites"] and not has_method(cause)]


def no_program_line():
    """The open causes that would start by hand at many sites, as one line, or None."""
    left = without_program(open_causes())
    return "NO PROGRAM: " + ", ".join(f"{name} {sites} sites" for name, sites in left) + ". Write its `method:` line in go-port/todo.md before its owner starts." if left else None


def alarms():
    """The lines that the lead reads first: counts outside the list, causes with many sites and no program."""
    return [line for line in (not_in_the_list(), no_program_line()) if line]


def not_in_the_list():
    """The counts of the checkout's guard baselines that no cause covers, as one line, or None."""
    left = uncovered(baseline_counts(REPO / CONFIG["gate_dir"]), causes())
    return "NOT IN THE LIST: " + ", ".join(f"{name} {count}" for name, count in left) + ". Each count needs a cause in go-port/todo.md whose `covers:` names it." if left else None


def baseline_grew(before, after):
    """A baseline only goes down: no new line, no higher count."""
    held = dict(counted(line) for line in before)
    return any(count > held.get(key, 0) for key, count in map(counted, after))


def lines_of(text):
    """The lines of a baseline: its JSON list of strings, or its text lines."""
    if not text.strip():
        return []
    loaded = json.loads(text)
    return [line for line in loaded if isinstance(line, str)] if isinstance(loaded, list) else text.splitlines()


def read_lines(path):
    return lines_of(read_text(path))


TEST_FILE = re.compile(r"(_test\.go|\.test\.tsx?)$")
TEST_CASE = re.compile(r"^func Test\w+\(|^\s*(test|it)\(", re.MULTILINE)
TEST_SKIP = re.compile(r"\bt\.Skip\w*\(|\b(test|it|describe)\.(skip|todo)\(")


def read_text(path):
    return path.read_text(errors="replace") if path.exists() else ""


def held_tests(changed, cause):
    """The changed test files whose test count a landing keeps. A test file that the cause opens goes with the code the cause deletes."""
    return [path for path in changed if TEST_FILE.search(path) and not opened(path, cause)]


def refusals_before_check(cause, tree, changed, base):
    """The reasons that refuse a landing before the check runs: guard files, a grown baseline, fewer tests. `base` is the commit that the change is counted from."""
    reasons = [f"guard file changed: {path}" for path in changed
               if any(fnmatch.fnmatch(path, pattern) for pattern in CONFIG["frozen"]) and not opened(path, cause)]
    reasons += [f"baseline grew: {path}" for path in changed
                if path.endswith("-baseline.json") and not opened(path, cause)
                and baseline_grew(lines_of(text_at(tree, base, path)), read_lines(tree / path))]
    tests = held_tests(changed, cause)
    before = "".join(text_at(tree, base, path) for path in tests)
    after = "".join(read_text(tree / path) for path in tests)
    if len(TEST_CASE.findall(after)) < len(TEST_CASE.findall(before)):
        reasons.append(f"fewer tests: {len(TEST_CASE.findall(before))} before, {len(TEST_CASE.findall(after))} after, in {', '.join(tests)}")
    if len(TEST_SKIP.findall(after)) > len(TEST_SKIP.findall(before)):
        reasons.append(f"a test is skipped: {', '.join(tests)}")
    return reasons


# ---------- commands

def not_ready(cause):
    """Why work on the cause may not start, or None: no decided fix, or many sites and no program."""
    name = cause["id"]
    if not (HERE / "sites" / f"{name}.tsv").exists():
        return (f"factory: banned: work with no decided fix. Find the shared point of '{name}' and write the decision per site group in "
                f"go-port/factory/sites/{name}.tsv first.")
    sites = site_count(cause)
    if sites > CONFIG["program_sites"] and not has_method(cause):
        return (f"NO PROGRAM: {name} has {sites} sites. A change at many sites is one rewrite program. "
                'Write the line "method: program <command>" in go-port/todo.md, or "method: hand <reason>".')
    return None


def make_cell(cause):
    """Give the cause its place of work and print it: the checkout when it is the subject, else a git worktree on its own branch."""
    name, tree = cause["id"], place_of(cause["id"])
    if tree is None or tree == REPO:
        refused = not_ready(cause)
        if refused:
            sys.exit(refused)
    if tree is None:
        held = [other for other in places() if places()[other] != REPO]
        if held:
            sys.exit(f"factory: one worktree at a time, and {held[0]} has it. Land it, which merges and deletes it, then make this one.")
        tree, branch = worktree_of(name), branch_of(name)
        WORKTREES.mkdir(parents=True, exist_ok=True)
        known = git(REPO, "rev-parse", "--verify", "--quiet", f"refs/heads/{branch}").returncode == 0
        made = git(REPO, "worktree", "add", str(tree), branch) if known else git(REPO, "worktree", "add", "-b", branch, str(tree), "HEAD")
        if made.returncode:
            sys.exit(f"factory: git made no worktree for '{name}':\n{(made.stdout + made.stderr).strip()}")
        subprocess.run(on_host(CONFIG["install"]), cwd=tree, capture_output=True)
    where = "checkout" if tree == REPO else "worktree"
    if not any(entry["event"] == "cell" and entry["cause"] == name and entry.get("place") == where for entry in events()):
        record("cell", name, place=where)
    said = "the checkout: this cause is the subject" if tree == REPO else f"a git worktree on the branch {branch_of(name)}: this cause is not the subject"
    print(f"place  {tree}   ({said})\ncause  {name}: {cause['title']}\npoint  {cause['point']}\nproof  {cause['proof']}\n"
          f"The shape of this cause: go-port/todo.md.\n"
          f"Edit only below {tree}/packages. Run a command there: {TOOL} run {name} packages/orch-go go test ./internal/<package>/...\n"
          f"The fast check: {TOOL} check {name}\n"
          f"Land a round: {TOOL} land {name}   (one full check; a round that passes is one commit)")


HEAVY = re.compile(r"go\s+(test|vet)\b[^;&|]*\./\.\.\.|go\s+run\s+\./tools/|bun\s+(run\s+)?check|golangci")


def take_cores(width):
    """Wait until `width` cores of the owner budget (`owner_cores`) are free, and hold them until the returned descriptors close. A long wait is said."""
    STATE.mkdir(parents=True, exist_ok=True)
    started = time.time()
    while True:
        held = []
        for number in range(CONFIG["owner_cores"]):
            core = os.open(STATE / f"core.{number}", os.O_CREAT | os.O_RDWR)
            try:
                fcntl.flock(core, fcntl.LOCK_EX | fcntl.LOCK_NB)
                os.set_inheritable(core, True)
                held.append(core)
            except BlockingIOError:
                os.close(core)
            if len(held) == width:
                waited = time.time() - started
                if waited > CONFIG["wait_said_s"]:
                    print(f"factory: waited {waited:.0f}s for {width} of the {CONFIG['owner_cores']} owner cores: the machine is the limit now.", file=sys.stderr)
                return held
        for core in held:
            os.close(core)
        time.sleep(0.5)


def owner_env():
    """The environment of an owner command: the Go tool and the programs it builds use at most `run_width` cores.
    WSLENV carries both to a tool that runs on Windows."""
    width = str(CONFIG["run_width"])
    flags = " ".join(part for part in (os.environ.get("GOFLAGS", ""), f"-p={width}") if part)
    carried = ":".join(part for part in (os.environ.get("WSLENV", ""), "GOFLAGS", "GOMAXPROCS", "CARGO_TARGET_DIR") if part)
    return {**os.environ, "GOFLAGS": flags, "GOMAXPROCS": width, "CARGO_TARGET_DIR": "target/gate", "WSLENV": carried}


def on_host(argv):
    """A tool's command as it runs on the side that owns the disk: through the host shell of factory.json when
    the checkout is on the Windows disk, else as it is."""
    shell = CONFIG.get("host_shell")
    if not shell:
        return [str(part) for part in argv]
    quoted = " ".join("'" + str(part).replace("'", "''") + "'" for part in argv)
    return [*shell, f"& {quoted}; exit $LASTEXITCODE"]


def host_path(path):
    """A path as a tool on the host side reads it."""
    if not CONFIG.get("host_shell"):
        return str(path)
    return subprocess.run(["wslpath", "-w", str(path)], capture_output=True, text=True).stdout.strip()


def run_in_place(cause, folder, command):
    tree = place(cause)
    if HEAVY.search(" ".join(command)) and not os.environ.get("FACTORY_LEAD"):
        sys.exit("factory: a worker does not run the whole-module checks or a guard: the gate runs them one time.\n"
                 f"The fast check of a package, with the guards: {TOOL} check {cause['id']} internal/<package>\n"
                 "Test only the packages you edited: go test ./internal/<package>/...\n"
                 f"When the round passes its check and those tests: {TOOL} land {cause['id']}, then end with your report.")
    take_cores(CONFIG["run_width"])
    os.chdir(tree / folder)
    low = CONFIG["low_priority"]
    os.execvpe(low[0], [*low, *command], owner_env())


# ---------- the fast check: the quick tier is the inner loop of an owner, the full tier the pre-gate of a landing

def guard_binary(tool):
    """The built program of the guard `./tools/<name>` of the checkout: built one time, and again when a source of the tools is newer. The tools are frozen, so each place has the same ones."""
    module = REPO / CONFIG["gate_dir"]
    suffix = ".exe" if CONFIG.get("host_shell") else ""
    built = STATE / "guards" / f"{Path(tool).name}{suffix}"
    newest = max(path.stat().st_mtime for path in (module / "tools").rglob("*.go"))
    if not built.exists() or built.stat().st_mtime < newest:
        built.parent.mkdir(parents=True, exist_ok=True)
        fresh = built.with_name(f"{Path(tool).name}.{os.getpid()}{suffix}")
        fresh.touch()
        subprocess.run(on_host(["go", "build", "-o", host_path(fresh), tool]), cwd=module, capture_output=True, env=owner_env())
        if fresh.exists():
            fresh.replace(built)
    return built


def guard_command(command):
    """A guard's command as it runs here: `go run ./tools/<name>` is its built program."""
    if command[:2] == ["go", "run"] and command[2].startswith("./tools/"):
        return [host_path(guard_binary(command[2])), *command[3:]]
    return command


def run_low(command, module):
    """The exit code and the text of an owner command in the module, at low priority and narrow. It writes nothing in the module."""
    done = subprocess.run([*CONFIG["low_priority"], *on_host(command)], cwd=module, capture_output=True, text=True, env=owner_env())
    return done.returncode, done.stdout + done.stderr


FIX_LINE = re.compile(r"^check:\S+ (FIX|NOT A FIX) ")


def compile_findings(printed):
    """The errors of a go build or go vet that failed, one per line: no package header, no `vet: ` prefix."""
    return [re.sub(r"^vet: ", "", line.strip()) for line in printed.splitlines() if line.strip() and not line.startswith("#")]


def guard_findings(printed):
    """The lines of a guard that refuse a landing, with the guard's FIX lines, in its order. Nothing when it found nothing."""
    lines = [line.strip() for line in ANSI.sub("", printed).splitlines()]
    if not any(is_finding(line) for line in lines):
        return []
    return [line for line in lines if is_finding(line) or FIX_LINE.match(line)]


def fast_findings(compiled, guarded):
    """The findings of one fast check, each line once: the errors of each failed compile, then each guard's findings."""
    lines = [line for code, printed in compiled if code for line in compile_findings(printed)]
    lines += [line for printed in guarded for line in guard_findings(printed)]
    return list(dict.fromkeys(lines))


def counted_findings(lines):
    """How many findings the lines hold: a FIX line explains a finding and is not one."""
    return sum(not FIX_LINE.match(line) for line in lines)


def fast_check(cell, packages, tier):
    """One tier of the fast check of the packages, on `run_width` owner cores. quick: the build beside the parser guards in turn. full: build, vet, each guard and typed, all at one time."""
    module = cell / CONFIG["gate_dir"]
    targets = [f"./{package}" for package in packages]
    compiles = ([["go", "build", "-o", "NUL" if CONFIG.get("host_shell") else os.devnull, *targets]] + ([["go", "vet", *targets]] if tier == "full" else [])) if targets else []
    guards = [*CONFIG["quick_guards"].values(), *(CONFIG["land_guards"].values() if tier == "full" else [])]
    in_turn = lambda commands: [run_low(guard_command(command), module) for command in commands]
    cores = take_cores(CONFIG["run_width"])
    try:
        if tier == "full":
            with ThreadPoolExecutor() as pool:
                ran = list(pool.map(lambda command: in_turn([command])[0], compiles + guards))
            compiled, guarded = ran[:len(compiles)], ran[len(compiles):]
        else:
            with ThreadPoolExecutor(max_workers=1) as pool:
                compiling = pool.submit(in_turn, compiles)
                guarded = in_turn(guards)
                compiled = compiling.result()
    finally:
        for core in cores:
            os.close(core)
    return fast_findings(compiled, [printed for _, printed in guarded])


def go_packages(module, folders):
    """The folders that are Go packages of the module, sorted: they hold a .go file, outside testdata."""
    return sorted({folder for folder in folders if "testdata" not in Path(folder).parts
                   and (module / folder).is_dir() and any((module / folder).glob("*.go"))})


def edited(tree, since):
    """Each folder below tree, from tree, with an entry or a file changed after the time `since`."""
    for folder, folders, files in os.walk(tree):
        folders[:] = [name for name in folders if name not in CONFIG["kept"] and not name.startswith(".")]
        if os.stat(folder).st_mtime > since or any(os.stat(os.path.join(folder, name)).st_mtime > since for name in files):
            yield Path(folder).relative_to(tree).as_posix()


def clean_mark(cause, tier):
    """The record of the cell's last clean check of the tier: its time is the start of that check, its text the packages it covered."""
    return STATE / "checked" / f"{cause['id']}.{tier}"


def clean_since(cause, cell, packages, tier):
    """The time of the last clean check of the tier when it covered the packages and no gated file of the cell changed after it, else None."""
    mark = clean_mark(cause, tier)
    if not mark.exists() or not set(packages) <= set(json.loads(mark.read_text())):
        return None
    since = mark.stat().st_mtime
    return None if any(next(edited(cell / gated, since), None) is not None for gated in CONFIG["gated"]) else since


def changed_packages(tree, changed):
    """The Go packages of the module that hold a changed Go file."""
    prefix = f"{CONFIG['gate_dir']}/"
    folders = {os.path.dirname(path.removeprefix(prefix)) or "." for path in changed if path.startswith(prefix) and path.endswith(".go")}
    return go_packages(tree / CONFIG["gate_dir"], folders)


def check_place(cause, packages):
    """The owner's verb: the quick check of the packages, or of each package edited since the last clean quick check of the place. Prints only the findings."""
    tree = place(cause)
    module, started, mark = tree / CONFIG["gate_dir"], time.time(), clean_mark(cause, "quick")
    asked = sorted({Path(folder).as_posix() for folder in packages})
    unknown = sorted(set(asked) - set(go_packages(module, asked)))
    if unknown:
        sys.exit(f"factory: no Go package {', '.join(unknown)} below {module}. Name a package by its folder below {CONFIG['gate_dir']}, for example internal/store.")
    packages = asked or (go_packages(module, edited(module, mark.stat().st_mtime)) if mark.exists() else changed_packages(tree, changed_files(tree)))
    since = clean_since(cause, tree, packages, "quick")
    if since is not None:
        print(f"check: ok (no change since {time.strftime('%H:%M:%S', time.localtime(since))})")
        return
    found = tier_findings(cause, tree, packages, "quick")
    seconds = f"{time.time() - started:.1f}s"
    print("\n".join([*found, f"check: {counted_findings(found)} findings in {seconds}" if found else f"check: ok in {seconds}"]))
    sys.exit(1 if found else 0)


def tier_findings(cause, cell, packages, tier):
    """The findings of one tier on the packages, recorded in the ledger. A clean run moves the tier's mark to its start."""
    started = time.time()
    found = fast_check(cell, packages, tier)
    record("checked", cause["id"], tier=tier, packages=packages, findings=found[:20], count=counted_findings(found))
    if not found:
        mark = clean_mark(cause, tier)
        mark.parent.mkdir(parents=True, exist_ok=True)
        mark.write_text(json.dumps(packages))
        os.utime(mark, (started, started))
    return found


# ---------- the gate: one full check, one commit

def refuse(cause, reason, details):
    record("refused", cause["id"], reason=reason, details=details[:40], count=len(details))


def run_prunes(tree):
    """Run each guard's prune in the place: a count that fell is then the baseline, before the check reads it."""
    for command in CONFIG["prunes"]:
        subprocess.run(on_host(command), cwd=tree / CONFIG["gate_dir"], capture_output=True)


def save():
    """Each loop cycle: lower each baseline to its real count and commit the checkout, so the page moves with the work
    whether or not the full check passes yet. A prune only lowers a count."""
    with one_at_a_time():
        run_prunes(REPO)
        if changed_files(REPO):
            commit("Go port: the work so far, baselines at their real counts", ["each guard baseline lowered to its real count"])
        record("progress", None, percent=overall(report(events())[0], "landed"))


def prune():
    """The lead's verb: lower each baseline of a clean checkout to the real counts, and commit them."""
    with one_at_a_time():
        waiting = [path for path in changed_files(REPO) if not path.endswith("-baseline.json")]
        if waiting:
            sys.exit(f"factory: the checkout holds {len(waiting)} uncommitted files of work. Their landing lowers the baselines: {TOOL} land <cause>")
        run_prunes(REPO)
        lowered = [path for path in changed_files(REPO) if path.endswith("-baseline.json")]
        grown = [path for path in lowered if baseline_grew(lines_of(text_at(REPO, "HEAD", path)), read_lines(REPO / path))]
    if grown:
        sys.exit("factory: a baseline grew, and a baseline only goes down: " + ", ".join(grown))
    if lowered:
        commit(f"Go port: {len(lowered)} guard baselines lowered to the real counts", [Path(path).name for path in lowered], [REPO / path for path in lowered])
    print("lowered: " + (", ".join(Path(path).name for path in lowered) or "nothing"))


def commit(title, bullets, only=None, staged=False):
    """One commit of the checkout by the factory, on Bryan's word: each change of the checkout, or only the named files.
    staged: the named files join what is already staged, and the commit takes the index as it is."""
    history = events()
    done = sum(state_of(cause["id"], history) == "done" for cause in causes())
    lines = [title[:70], "", *[f"- {bullet}" for bullet in bullets], f"- {done} of {len(causes())} causes done ({done * 100 // len(causes())}%)"]
    paths = ["--", *(str(path) for path in only)] if only else []
    added = git(REPO, "add", *(paths or ["-A"]))
    made = added if added.returncode else git(REPO, "commit", "-F", "-", *([] if staged else paths), message="\n".join(lines) + "\n")
    commit_id = checkout_commit()[:8] if made.returncode == 0 else ""
    record("committed", None, commit=commit_id, title=title[:70], failed="" if commit_id else (made.stdout + made.stderr).strip()[-300:])
    return commit_id


def landing_title(cause):
    """The title of a landing's commit, with the number of the cause when it has one."""
    counted_cause = cause["measure"] and cause["measure"] != "findings"
    return f"Go port: {cause['id']} lands" + (f"; {count_now(cause)} left, goal {cause['to']}" if counted_cause else "")


def gate(cause, tree):
    """One landing, under the gate lock. A worktree first takes the checkout's commit. Then the baselines are pruned and the one full check runs in the place.
    A check with a finding refuses, and nothing is committed. A check that passes is one commit of the checkout; for a worktree, its branch is merged first."""
    name = cause["id"]
    if tree != REPO:
        if rebase_stopped(tree):
            return refuse(cause, f"a rebase waits in the worktree. Merge its conflicts, then: {TOOL} rebase {name}", unmerged(tree))
        save_round(tree, f"Go port: {name} round")
        if git(tree, "rebase", checkout_commit()).returncode:
            conflicts = unmerged(tree)
            git(tree, "rebase", "--abort")
            return refuse(cause, f"the checkout moved below the worktree, and the rebase has a real conflict. Run: {TOOL} rebase {name}", conflicts)
    early = refusals_before_check(cause, tree, changed_files(tree), base_of(tree))
    if early:
        return refuse(cause, "the change does what no landing may do", early)
    run_prunes(tree)
    log = LOGS / f"{name}-{time.strftime('%H%M%S')}.txt"
    if tree == REPO:
        # The landing commits what it checks: an edit made while the check runs waits for the next landing.
        git(REPO, "add", "-A")
    result = check(tree, log)
    if tree == REPO:
        keep_measure(result)
    if result["findings"]:
        # A prune only lowers a count to its real value, so a refused round keeps it: the page moves with the work.
        return refuse(cause, f"the full check finds {len(result['findings'])} problems (full text: {log})", result["findings"])
    changed = changed_files(tree)
    if tree != REPO:
        save_round(tree, f"Go port: {name} baselines")
        merged = git(REPO, "merge", "--ff-only", branch_of(name))
        if merged.returncode:
            return refuse(cause, "the checkout does not take the merge of the worktree's branch. When it holds uncommitted edits of the same files, the subject lands first",
                          (merged.stdout + merged.stderr).strip().splitlines())
    whole_check = cause["proof"].split() == CONFIG["check"]
    proved = whole_check or subprocess.run(["bash", "-c", cause["proof"]], cwd=tree, capture_output=True).returncode == 0
    record("landed", name, files=changed[:60], file_count=len(changed), proved=proved)
    whole, _ = report(events())
    record("progress", None, percent=overall(whole, "landed"), counts={row["id"]: row["now"] for row in whole if row["now"] is not None})
    if not commit(landing_title(cause), [f"{name}: {cause['title']} ({len(changed)} files)"], [LEDGER, PAGE], staged=tree == REPO):
        failed = [entry for entry in events() if entry["event"] == "committed"][-1]["failed"]
        return refuse(cause, "the full check passes, but git made no commit", failed.splitlines())
    if tree != REPO:
        # Bryan's rule: a worktree is temporary. Its work is merged, so it goes now.
        remove_worktree(name)


def tasks(name):
    """The inner loop of a subject: each owner of its site table with the files it owns. A row with owner `-` stays as it is."""
    owned = {}
    table_file = HERE / "sites" / f"{name}.tsv"
    for line in (table_file.read_text().splitlines()[1:] if table_file.exists() else []):
        file, _, _, owner = line.split("\t")
        if owner != "-":
            owned.setdefault(owner, []).extend(part.strip() for part in file.split(",") if "/" in part)
    return owned


def task_states(name):
    """The last fast check of the subject's cell that covered each task's packages: `verified`, `failed`, or `open` when none did."""
    folders = {owner: {os.path.dirname(file) for file in files} for owner, files in tasks(name).items()}
    states = {owner: {"state": "open"} for owner in folders}
    for entry in events():
        if entry["event"] == "checked" and entry["cause"] == name:
            for owner in folders:
                if folders[owner] <= set(entry["packages"]):
                    states[owner] = {"state": "failed" if entry["findings"] else "verified", "errors": entry["findings"]}
    return states


def close_subject():
    """End of the outer loop: each task is verified, then the subject lands through the gate and is committed."""
    name = subject()
    unverified = [owner for owner, last in task_states(name).items() if last["state"] != "verified"]
    if unverified:
        sys.exit(f"factory: the subject '{name}' is not ready. Tasks without a passed check: {', '.join(unverified)}. Run: {TOOL} check {name} <the package folders of the task>")
    land(cause_named(name))


def loop_lines():
    name = subject()
    if not name:
        return ["subject: none. Name one in go-port/todo.md with the line `subject: <cause>`."]
    return [f"subject: {name}, worked in the checkout {REPO}. Fast check: {TOOL} check {name} <package folders>. Land: {TOOL} land {name}"]


def outcome(cause):
    """The last landing or refusal of the cause, as the text its owner reads."""
    mine = [entry for entry in events() if entry["cause"] == cause["id"] and entry["event"] in ("landed", "refused")]
    if not mine:
        return 1, f"factory: '{cause['id']}' has no landing and no refusal yet. Run land again."
    last = mine[-1]
    if last["event"] == "refused":
        shown = "\n  ".join(last["details"])
        return 1, f"REFUSED {cause['id']} at {last['at'][11:]}: {last['reason']}\n  {shown}\nNothing was committed. Fix it in the place of work and land again."
    proof = "DONE: the proof passes." if last["proved"] else f"The proof does not pass yet: {cause['proof']}"
    return 0, f"LANDED {cause['id']} at {last['at'][11:]}: {last['file_count']} files, the full check passes, committed.\n{proof}"


def pre_gate(cause, tree, changed):
    """The refusals that a landing can see in seconds: the full tier of the fast check on each changed package."""
    packages = changed_packages(tree, changed)
    return [] if clean_since(cause, tree, packages, "full") is not None else tier_findings(cause, tree, packages, "full")


def land(cause):
    """The pre-gate, then the gate when the pre-gate finds nothing. It waits for its turn at the gate and for the verdict."""
    name, tree = cause["id"], place(cause)
    changed = changed_files(tree)
    if not changed:
        sys.exit(f"factory: '{name}' holds no change in {tree} now. Its last result:\n{outcome(cause)[1]}")
    started = time.time()
    found = pre_gate(cause, tree, changed)
    if found:
        record("prechecked", name, findings=found[:40], count=counted_findings(found))
        sys.exit("\n".join([f"NOT AT THE GATE: {name}. The pre-gate found {counted_findings(found)} findings in {time.time() - started:.1f}s:", *found,
                             f"Fix them, check with {TOOL} check {name}, then land again."]))
    print(f"AT THE GATE: {name} (pre-gate clean in {time.time() - started:.1f}s). One full check runs at a time: this command waits for its turn and for the verdict. "
          f"Do not edit {tree} meanwhile.", flush=True)
    with one_at_a_time():
        mark = STATE / "landing"
        mark.write_text(name)
        try:
            gate(cause, tree)
        finally:
            mark.unlink(missing_ok=True)
    code, verdict = outcome(cause)
    print(verdict)
    sys.exit(code)


def park(cause, reason):
    if not reason:
        sys.exit("factory: a parked cause needs its reason.")
    record("parked", cause["id"], reason=reason)
    print(f"parked {cause['id']}: {reason}")


# ---------- status and report

def rows():
    history = events()
    for cause in causes():
        mine = [entry for entry in history if of_cause(entry, cause["id"])]
        yield {"id": cause["id"], "title": cause["title"], "state": state_of(cause["id"], history),
               "landed": sum(entry["event"] == "landed" for entry in mine),
               "refused": sum(entry["event"] == "refused" for entry in mine),
               "last": mine[-1]["at"][5:16] if mine else "", "proof": cause["proof"]}


def checkout_line():
    if not BASE.exists():
        return f"checkout: no full check on this machine yet. Run it: {TOOL} measure"
    base = json.loads(BASE.read_text())
    by_check = {}
    for finding in base["findings"]:
        by_check[finding.split(" ")[0]] = by_check.get(finding.split(" ")[0], 0) + 1
    parts = ", ".join(f"{name} {count}" for name, count in sorted(by_check.items()))
    return f"checkout at its last full check ({base['at']}, commit {base['commit']}): {len(base['findings'])} findings" + (f" ({parts})" if parts else " (bun check passes)")


def agents_in(state):
    """The orch agents in state (asking, working), each with its task text."""
    listed = subprocess.run(["orch", "status", "--json"], capture_output=True, text=True).stdout
    rows = json.loads(listed or "{}").get("rows", [])
    return {row["name"]: row.get("task") or "" for row in rows if row.get("state") == state}


def open_refusals(history):
    """The causes whose last landing try was refused."""
    last = {}
    for entry in history:
        if entry["event"] in ("refused", "landed") and entry.get("cause"):
            last[entry["cause"]] = entry
    landed = max((entry["at"] for entry in history if entry["event"] == "landed"), default="")
    return [entry for entry in last.values() if entry["event"] == "refused" and entry["at"] > landed and state_of(entry["cause"], history) != "done"]


def next_actions():
    """The next actions, in the fixed order: an agent that asks, a refused landing, the open cause with the lowest bar."""
    history = events()
    actions = [f"answer agent {name}: orch questions" for name in agents_in("asking")]
    actions += [f"fix the refused landing of {entry['cause']}: {entry.get('reason', '')}" for entry in open_refusals(history)]
    bars = sorted((row["landed"], row["id"]) for row in progress(history, {}) if row["landed"] < 100)
    subject = re.search(r"^subject: (\S+)", (REPO / "go-port/todo.md").read_text(), re.M)
    working = agents_in("working")
    named = {name for _, name in bars if any(name in task for task in working.values())}
    covered = named | ({subject.group(1)} if subject and working else set())
    actions += [f"design the next exact tasks of {name} ({percent}%), the lowest bar no agent works on" for percent, name in bars if name not in covered][:1]
    return actions


def status():
    lines = ["FACTORY: the list is go-port/todo.md. Work in the checkout, in git, never in a temp dir or a copy. Fix the code directly. One gate, one commit per landing. A claim has its output.",
             *alarms(), *loop_lines(), checkout_line()]
    for row in rows():
        lines.append(f"  {row['state']:6} {row['id']:18} landed {row['landed']}  refused {row['refused']}  {row['title']}")
    worked = ", ".join(f"{name} in {'the checkout' if tree == REPO else tree}" for name, tree in places().items())
    lines.append(f"places of work: {worked or 'none'}")
    lines += [f"  {entry['at'][5:16]} {entry['event']:8} {entry['cause'] or ''} {entry.get('reason', '')}"[:150] for entry in events()[-5:]]
    lines.append(f"commands: {TOOL} cell|run|check|rebase|land|park|report. "
                 "The subject is worked in the checkout; a second problem gets a git worktree. Bryan's page: bun factory (runs in his terminal; Ctrl+C stops it).")
    return "\n".join(lines)


def habit_counts():
    """The count of each habit in the baseline of the checkout: the sites that the chunks remove."""
    counts = {}
    for line in json.loads((REPO / CONFIG["gate_dir"] / "habits-baseline.json").read_text()):
        _, kind, count = line.rsplit(" ", 2)
        counts[kind] = counts.get(kind, 0) + int(count)
    return sorted(counts.items(), key=lambda pair: -pair[1])


def table(head, body):
    cell = lambda text: f"<td>{html.escape(str(text))}</td>"
    lines = "".join(f"<tr class='{html.escape(str(line[0]))}'>" + "".join(cell(text) for text in line) + "</tr>" for line in body)
    return "<table><tr>" + "".join(f"<th>{name}</th>" for name in head) + f"</tr>{lines}</table>"


def count_now(cause):
    """The count of the cause in the checkout: the findings of its last full check, or what its measure command prints."""
    if cause["measure"] == "findings":
        return len(json.loads(BASE.read_text())["findings"]) if BASE.exists() else cause["from"]
    printed = subprocess.run(["bash", "-c", cause["measure"]], cwd=REPO, capture_output=True, text=True).stdout.strip()
    return int(printed) if printed.isdigit() else cause["from"]


def counted_place(tree, name):
    """A folder that holds the habit counts of the place's code as it is now. The guard's own program writes them; the place is not changed. One count per place each 20 seconds."""
    module = CONFIG["gate_dir"]
    folder = STATE / "live" / name
    written = folder / module / "habits-baseline.json"
    if written.exists() and time.time() - written.stat().st_mtime < 20:
        return folder
    written.parent.mkdir(parents=True, exist_ok=True)
    fresh = written.with_suffix(".new")
    fresh.unlink(missing_ok=True)
    run_low(guard_command([*CONFIG["quick_guards"]["habits"], "-baseline", str(fresh), "-prune"]), tree / module)
    if fresh.exists():
        fresh.replace(written)
    return folder


def count_live(cause):
    """The count of the cause in its place of work, as the code is at this moment. None when the cause has no place."""
    tree = place_of(cause["id"])
    if tree is None or cause["measure"] == "findings":
        return None
    where = counted_place(tree, cause["id"]) if "habits-baseline.json" in cause["measure"] else tree
    printed = subprocess.run(["bash", "-c", cause["measure"]], cwd=where, capture_output=True, text=True).stdout.strip()
    return int(printed) if printed.isdigit() else None


def live_doubt(cause, history):
    """Why the count of the place of work is not used, or None: it is used only when the last check of the place passed and nothing below it changed after."""
    mine = [entry for entry in history if entry["cause"] == cause["id"]]
    started = max((number for number, entry in enumerate(mine) if entry["event"] == "cell"), default=0)
    # A check of an earlier place of work says nothing of this one.
    checks = [entry for entry in mine[started:] if entry["event"] == "checked"]
    if not checks:
        return "work copy has no check yet"
    if checks[-1]["count"]:
        return f"work copy does not pass its check ({checks[-1]['count']} findings at {checks[-1]['at'][11:19]})"
    since = time.mktime(time.strptime(checks[-1]["at"], "%Y-%m-%d %H:%M:%S"))
    changed = any(next(edited(place_of(cause["id"]) / gated, since), None) is not None for gated in CONFIG["gated"])
    return "work copy changed after its last check" if changed else None


def place_changes():
    """Each place of work by its cause, with the files it changed. One read of git per place."""
    return {name: (tree, changed_files(tree)) for name, tree in places().items()}


def overall(listed, key):
    """The page's number: the share of every finding fixed, each cause weighted by its count of findings at the start.
    A cause without a count weighs one finding."""
    weights = [(row[key], max(row.get("span") or 1, 1)) for row in listed]
    return round(sum(share * weight for share, weight in weights) / max(sum(weight for _, weight in weights), 1), 1)


def progress(history, changes):
    """Each cause with its count in the checkout's baselines (`now`, `landed`) and in its place of work (`live`, `percent`). A cause without a count is 0 or 100 by its proof."""
    for cause in causes():
        done = state_of(cause["id"], history) == "done"
        if done or not cause["measure"]:
            yield {**cause, "now": None, "live": None, "landed": 100 if done else 0, "percent": 100 if done else 0}
            continue
        now, span = count_now(cause), cause["from"] - cause["to"]
        # A place that holds no change counts what the checkout counts.
        worked = bool(changes.get(cause["id"], (None, []))[1])
        doubt = live_doubt(cause, history) if worked else None
        live = count_live(cause) if worked and not doubt else None
        live = now if live is None else min(now, live)
        share = lambda count: max(0, min(100, (cause["from"] - count) * 100 // span))
        yield {**cause, "now": now, "live": live, "landed": share(now), "percent": share(live), "doubt": doubt, "span": span}


def activity(changes):
    """Each place of work that is edited now: how many files it changed, and how long ago the last edit was."""
    rows = []
    for name, (tree, changed) in changes.items():
        stamps = [(tree / path).lstat().st_mtime for path in changed if (tree / path).exists()]
        if stamps and time.time() - max(stamps) < 1800:
            rows.append((name, len(stamps), int(time.time() - max(stamps))))
    return sorted(rows, key=lambda row: row[2])


def moving(active):
    rows = "".join(f"<div class='task {'ok' if idle < 90 else 'wait'}'><b>{html.escape(name)}</b>{edited} files changed<span style='color:#aaa'>last edit {idle}s ago</span></div>"
                   for name, edited, idle in active)
    return ("<h2>Places of work that owners edit now (the checkout for the subject; a git worktree for a second problem)</h2>"
            f"<div class='tasks'>{rows or 'no place of work was edited in the last 30 minutes'}</div>")


def loops(listed):
    """The outer loop as one row of subjects in the order of the list, and the inner loop as the tasks of the subject in work."""
    name = subject()
    steps = "".join(f"<div class='step {'now' if row['id'] == name else 'past' if row['percent'] == 100 else ''}'><b>{html.escape(row['id'])}</b>{row['percent']}%</div>" for row in listed)
    inner = ""
    if name:
        marks = {"verified": "ok", "failed": "bad", "open": "wait"}
        inner = "".join(f"<div class='task {marks[last['state']]}'><b>{html.escape(owner)}</b>{last['state']}<span>{html.escape(' | '.join(last.get('errors', [])[:2]))}</span></div>"
                        for owner, last in task_states(name).items())
    return (f"<h2>Outer loop: one owner per problem</h2><div class='steps'>{steps}</div>"
            f"<h2>Inner loop: the tasks of '{html.escape(name or 'no subject')}', one fast check each</h2><div class='tasks'>{inner}</div>")


def track(row, size=""):
    """One bar: bright for what is in the checkout, dim for what is fixed in the cell and waits for its landing."""
    return (f"<div class='track {size}'><div class='fill' style='width:{row['landed']}%'></div>"
            f"<div class='fill cell' style='width:{row['percent'] - row['landed']}%'></div></div>")


def counts_line(row):
    """The count of a cause in words: what is committed, what an owner fixed that waits for its landing, what is left to do."""
    waiting = row["now"] - row["live"]
    return " · ".join([f"committed: {row['from'] - row['now']} of {row['from'] - row['to']}",
                       *([f"fixed by the owner, not committed yet: {waiting}"] if waiting > 0 else []), f"{row['live'] - row['to']} to do",
                       *([row["doubt"]] if row.get("doubt") else [])])


def bars(listed):
    whole = {key: overall(listed, key) for key in ("percent", "landed")}
    lines = "".join(
        f"<div class='bar'><label>{html.escape(row['id'])}</label>{track(row)}<b>{row['percent']}%</b><span>{html.escape(row['title'])}"
        + (f" &nbsp; {html.escape(counts_line(row))}" if row["now"] is not None else "")
        + "</span></div>" for row in listed)
    return (f"<div class='whole'><b>{whole['percent']}%</b>{track(whole, 'big')}"
            "</div><div class='legend'><i class='fill'></i>committed: the full check passed"
            "<i class='fill cell'></i>fixed by the owner, passes its quick check; waits for the full check and its commit<i class='todo'></i>to do</div>"
            "<p>A row is done only when it is all bright green and reads 100%.</p>"
            "<p>The subject is worked in the checkout. A landing is one full check and one commit. A second problem at the same time gets a git worktree on its own branch, and its landing is a merge.</p>"
            f"<div class='bars'>{lines}</div>")


COLUMNS = (("open", "Not started"), ("work", "In work"), ("line", "At the gate now"),
           ("refused", "Refused by the gate"), ("landed", "Landed in the checkout"), ("done", "Done: the proof passes"))


def cards():
    """One card per cause, and per piece of the ledger's older landings: its column, its name, its title and the fact of its last event."""
    history, titles = events(), {cause["id"]: cause["title"] for cause in causes()}
    landing = at_the_gate()
    last = {}
    for entry in history:
        if entry["cause"] and entry["event"] in ("cell", "landed", "refused"):
            last[entry["cause"]] = entry
    for cause in causes():
        state = state_of(cause["id"], history)
        if state == "done":
            yield {"column": "done", "name": cause["id"], "title": cause["title"], "fact": ""}
        elif not any(name.split(".")[0] == cause["id"] for name in last):
            yield {"column": "open", "name": cause["id"], "title": cause["title"], "fact": "parked" if state == "parked" else ""}
    for name, entry in sorted(last.items(), key=lambda pair: pair[1]["at"], reverse=True):
        if state_of(name.split(".")[0], history) == "done":
            continue
        column = "line" if name == landing else {"cell": "work", "refused": "refused", "landed": "landed"}[entry["event"]]
        fact = {"cell": f"since {entry['at'][11:16]}",
                "refused": f"{entry['at'][11:16]}  {entry.get('reason', '').split(' (full text')[0]}",
                "landed": f"{entry['at'][11:16]}  {entry.get('file_count', 0)} files"}[entry["event"]]
        yield {"column": column, "name": name, "title": titles.get(name.split(".")[0], ""), "fact": fact}


def board():
    listed = list(cards())
    columns = ""
    for key, title in COLUMNS:
        mine = [card for card in listed if card["column"] == key]
        body = "".join(f"<div class='card'><b>{html.escape(card['name'])}</b><i>{html.escape(card['title'])}</i>"
                       f"<span>{html.escape(card['fact'])}</span></div>" for card in mine)
        columns += f"<section class='col {key}'><h3>{title} <em>{len(mine)}</em></h3>{body}</section>"
    return f"<div class='board'>{columns}</div>"


def headline(found, history):
    counts = dict(habit_counts())
    done = sum(state_of(cause["id"], history) == "done" for cause in causes())
    tiles = (("Findings of bun check", len(found), "0 is green"), ("Causes done", f"{done} / {len(causes())}", "the list of todo.md"),
             ("any", counts.get("any", 0), "chunk 2, baseline"), ("pointer fields", counts.get("pointer-field", 0), "chunk 3, baseline"),
             ("plain string ids", counts.get("string-id", 0), "named ids, baseline"), ("panics", counts.get("panic", 0), "baseline"))
    body = "".join(f"<div class='tile'><b>{html.escape(str(number))}</b><span>{name}</span><i>{note}</i></div>" for name, number, note in tiles)
    return f"<div class='tiles'>{body}</div>"


STYLE = """body{font:14px system-ui;margin:20px;background:#111;color:#ddd}h1{margin:0 0 4px}h3{margin:0 0 8px;font-size:13px}
table{border-collapse:collapse;margin:12px 0 28px}td,th{border:1px solid #333;padding:4px 8px;text-align:left;vertical-align:top}
.done td,.landed td{color:#6c6}.parked td{color:#888}.in td{color:#fc6}.refused td{color:#f77}
pre{background:#1a1a1a;padding:12px;max-height:420px;overflow:auto}
.tiles{display:flex;gap:10px;margin:14px 0;flex-wrap:wrap}.tile{background:#1b1b1b;border:1px solid #333;border-radius:8px;padding:10px 16px;min-width:120px}
.tile b{display:block;font-size:30px;color:#fff}.tile span{display:block}.tile i{color:#777;font-size:12px}
.board{display:grid;grid-template-columns:repeat(6,1fr);gap:10px;align-items:start;margin:8px 0 30px}
.col{background:#181818;border:1px solid #2c2c2c;border-radius:8px;padding:10px;border-top:4px solid #555}.col em{color:#888;font-style:normal}
.col.work{border-top-color:#fc6}.col.line{border-top-color:#6af}.col.refused{border-top-color:#f55}.col.landed{border-top-color:#6c6}.col.done{border-top-color:#2f2}
.card{background:#232323;border-radius:6px;padding:7px 9px;margin:0 0 7px}.card b{display:block;color:#fff}.card i{display:block;color:#aaa;font-size:12px}
.whole{display:flex;align-items:center;gap:14px;margin:12px 0 6px}.whole b{font-size:44px;color:#fff}.whole span{color:#999}
.track{background:#2a2a2a;border-radius:6px;height:10px;width:220px;overflow:hidden}.track.big{height:22px;width:520px}.track{display:flex}.fill{background:#4c4;height:100%}.fill.cell{background:#2f6f2f}.legend{display:flex;align-items:center;gap:8px;color:#aaa;margin:4px 0}.legend i{display:inline-block;width:18px;height:12px;border-radius:3px;margin-left:12px}.legend i.todo{background:#2a2a2a;border:1px solid #444}.bar u{color:#fff;text-decoration:none}
.bars{margin:0 0 18px}.bar{display:flex;align-items:center;gap:10px;margin:3px 0}.bar label{width:150px;color:#fff}.bar b{width:44px;text-align:right}.bar span{color:#888;font-size:12px}
.steps,.tasks{display:flex;gap:8px;flex-wrap:wrap;margin:6px 0 16px}.step,.task{background:#1b1b1b;border:1px solid #333;border-radius:8px;padding:8px 12px;color:#999}
.step b,.task b{display:block;color:#ddd}.step.past{border-color:#4c4;color:#6c6}.step.now{border:2px solid #fc6;background:#2a2410;color:#fc6}.step.now b{color:#fff}
.task.ok{border-color:#4c4;color:#6c6}.task.bad{border-color:#f55;color:#f77}.task.wait{border-color:#fc6;color:#fc6}.task span{display:block;font-size:11px;color:#f99;max-width:340px}
h2{font-size:15px;margin:14px 0 4px}.missing{background:#3a1010;border:2px solid #f55;color:#f77;font-weight:600;padding:10px 14px;border-radius:8px;margin:10px 0}
.card span{display:block;color:#888;font-size:12px}.refused .card span{color:#f99}details{margin:10px 0}summary{cursor:pointer;font-size:16px;font-weight:600}"""


# The state of a cause in Bryan's words: he reads "work copy", never "cell".
SHOWN_STATE = {"cell": "in work"}


def report(history):
    """Write the page from the ledger and the progress of each cause. Returns the progress rows and the places edited now."""
    changes = place_changes()
    listed, active = list(progress(history, changes)), activity(changes)
    found = json.loads(BASE.read_text())["findings"] if BASE.exists() else []
    causes_table = table(("State", "Cause", "Title", "Landed", "Refused", "Last", "Proof"),
                         [[SHOWN_STATE.get(row["state"], row["state"]), *(row[key] for key in ("id", "title", "landed", "refused", "last", "proof"))] for row in rows()])
    ledger_table = table(("At", "Event", "Cause", "Facts"),
                         [[entry["at"], entry["event"], entry["cause"] or "",
                           json.dumps({key: entry[key] for key in entry if key not in ("at", "event", "cause")})[:600]] for entry in reversed(history)])
    page = f"""<!doctype html><meta charset="utf-8"><meta http-equiv="refresh" content="5"><title>Factory</title><style>{STYLE}</style>
<h1>Factory: Go port</h1><p>Written {time.strftime('%H:%M:%S')}. Each owner command rewrites it; <code>bun factory</code> in your terminal keeps it live too.</p>
{bars(listed)}{headline(found, history)}{moving(active)}{loops(listed)}{board()}
<details open><summary>Findings of bun check on the checkout ({len(found)})</summary><pre>{html.escape(chr(10).join(found))}</pre></details>
<details><summary>Causes and proofs</summary>{causes_table}</details>
<details><summary>Habit sites in the baseline of the checkout</summary>{table(("Habit", "Sites"), habit_counts())}</details>
<details><summary>Ledger, newest first</summary>{ledger_table}</details>"""
    fresh = PAGE.with_name("report.html.new")
    fresh.write_text(page)
    fresh.replace(PAGE)
    return listed, active


def page_fresh():
    page = PAGE
    return page.exists() and time.time() - page.stat().st_mtime < CONFIG["page_age_s"]


def refresh_page():
    """Write Bryan's page in a child process that the command does not wait for, when the page is older than `page_age_s`. It never fails the command."""
    try:
        if not page_fresh():
            subprocess.Popen([*CONFIG["low_priority"], sys.executable, str(Path(__file__).resolve()), "page"], cwd=REPO, start_new_session=True,
                             stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    except Exception:
        pass


def write_page():
    """The child of refresh_page: one writer at a time; a second one leaves at once."""
    STATE.mkdir(parents=True, exist_ok=True)
    with (STATE / "page.lock").open("w") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            return
        if not page_fresh():
            report(events())


def page_cycle():
    """One cycle of the live page: write the page and return the status line."""
    listed, active = report(events())
    done = overall(listed, "percent")
    landed = overall(listed, "landed")
    found = len(json.loads(BASE.read_text())["findings"]) if BASE.exists() else 0
    editing = ", ".join(name for name, _, idle in active if idle < 120) or "none"
    return f"{done}% live  {landed}% committed  {found} findings  owners that edit now: {editing}"


def keep_live(cycle, held, pause, say):
    """While held() is true: one line with the time each `pause` seconds. A cycle that fails or is slow says so, and the loop goes on."""
    shown, running = "starting", None
    pool = ThreadPoolExecutor(max_workers=1)
    try:
        while held():
            running = running or pool.submit(cycle)
            finished, _ = wait([running], timeout=pause)
            now = time.strftime("%H:%M:%S")
            if not finished:
                say(f"{now}  {shown}  (this cycle still writes the page)")
                continue
            try:
                shown = running.result()
                say(f"{now}  {shown}")
            except Exception as error:
                say(f"{now}  page not written this cycle: {error!r}"[:300])
            running = None
            time.sleep(pause)
    finally:
        pool.shutdown(wait=False, cancel_futures=True)


def page_held(mark):
    """Whether this command keeps the page: no newer `bun factory` wrote its id in the mark. A missing or unreadable mark is written again."""
    try:
        return mark.read_text() == str(os.getpid())
    except OSError:
        mark.parent.mkdir(parents=True, exist_ok=True)
        mark.write_text(str(os.getpid()))
        return True


def file_url(windows_path):
    """The file URL of a Windows path: a path on a drive, or a network path such as the one of a WSL disk."""
    path = urllib.parse.quote(windows_path.replace("\\", "/"), safe="/:$")
    return f"file:{path}" if path.startswith("//") else f"file:///{path}"


def page_url():
    """The page as a file URL that a browser on the Windows side opens, or None on a machine with no Windows side."""
    if not shutil.which("wslpath"):
        return None
    shown = subprocess.run(["wslpath", "-w", str(PAGE)], capture_output=True, text=True).stdout.strip()
    return file_url(shown) if shown else None


def open_page():
    """Open the page with the command `open_page` of factory.json: Chrome on the Windows side. Returns the URL, or None when this machine has no such command."""
    url, command = page_url(), CONFIG["open_page"]
    program = shutil.which(command[0])
    if not url or not program:
        return None
    subprocess.Popen([program, *command[1:], url], cwd=Path(program).parent, start_new_session=True,
                     stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    return url


def show_report():
    """Bryan's verb: write the page, open it in the browser, then keep it live from this terminal. Only Ctrl+C or a newer `bun factory` ends it."""
    mark = STATE / "watch.pid"
    mark.parent.mkdir(parents=True, exist_ok=True)
    mark.write_text(str(os.getpid()))
    url = open_page()
    print(f"factory page: {PAGE}\n" + (f"opened in the browser: {url}\n" if url else "no browser command on this machine: open the file yourself\n")
          + "Live while this command runs, one line each 5 seconds. Ctrl+C stops it.", flush=True)
    try:
        keep_live(page_cycle, lambda: page_held(mark), 5, lambda line: print(line, flush=True))
        print("A newer `bun factory` keeps the page live now. This one stops.")
    except KeyboardInterrupt:
        print("\nStopped. The page stays as written; it is not live now.")


# ---------- hooks

FILE_TOOLS = ("Edit", "Write", "MultiEdit", "NotebookEdit")
AGENT_TOOLS = ("Agent", "Task")
OWNED = ("go-port/factory/ledger.jsonl", "go-port/factory/report.html")
DOCS = ("go-port/SYSTEM.md", "go-port/todo.md")


def denial(tool, asked, cwd):
    """Why the factory refuses this tool call, or None."""
    if tool in FILE_TOOLS:
        target = asked.get("file_path") or asked.get("notebook_path") or ""
        path = Path(os.path.normpath(target if os.path.isabs(target) else os.path.join(cwd, target)))
        inside = path.relative_to(REPO).as_posix() if path.is_relative_to(REPO) else ""
        if inside in OWNED:
            return f"{inside} is not yours to edit. It is written by {TOOL}."
        if tool == "Write" and inside.startswith("go-port/") and inside.endswith(".md") and inside not in DOCS and not path.exists():
            return "A new document below go-port/: the list is go-port/todo.md. Put the text there."
    if tool in AGENT_TOOLS and asked.get("subagent_type") == "fork":
        return "A fork runs on Fable. No Fable sub agent runs unless Bryan names one."
    if tool in AGENT_TOOLS and asked.get("model") not in CONFIG["agent_models"]:
        return f"A sub agent names its model, and the model is one of: {', '.join(CONFIG['agent_models'])}. This call has model={asked.get('model')!r}."
    if tool == "Bash":
        model = re.search(r"\borch(?:-go)?\s+spawn\b.*?--model[= ](\S+)", asked.get("command", ""), re.DOTALL)
        if model and re.search(CONFIG["spawn_models_banned"], model[1], re.IGNORECASE):
            return f"orch spawn with --model {model[1]}: this model is never a sub agent."
    return None


def hook(event):
    asked = json.loads(sys.stdin.read() or "{}")
    if event == "pre":
        reason = denial(asked.get("tool_name", ""), asked.get("tool_input", {}), asked.get("cwd") or os.getcwd())
        if reason:
            print(json.dumps({"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": f"Factory: {reason}"}}))
    elif os.environ.get("ORCH_AGENT_ID"):
        return
    elif event == "start":
        print(status())
    elif event == "stop":
        actions = [] if asked.get("stop_hook_active") or bryan_spoke_last(asked.get("transcript_path")) else next_actions()
        if actions:
            print(json.dumps({"decision": "block", "reason": "Factory next, in this order:\n" + "\n".join(actions)}))


SCHEDULED_PROMPTS = ("<task-notification", "REMINDER, read before", "FACTORY NEXT")


def bryan_spoke_last(transcript):
    """Whether the last user entry of the transcript is Bryan's own words: then the turn answers him and ends."""
    if not transcript or not Path(transcript).exists():
        return False
    for line in reversed(Path(transcript).read_text(errors="replace").splitlines()):
        entry = json.loads(line) if line.startswith("{") else {}
        if entry.get("type") != "user":
            continue
        content = entry.get("message", {}).get("content")
        texts = [content] if isinstance(content, str) else [part.get("text", "") for part in content or [] if part.get("type") == "text"]
        if not texts:
            return False
        return not any(text.lstrip().startswith(SCHEDULED_PROMPTS) for text in texts)
    return False


def main(arguments):
    verbs = {"status": 0, "next": 0, "save": 0, "measure": 0, "report": 0, "page": 0, "prune": 0, "tasks": 0, "close": 0, "prove": 1, "check": 1, "commit": 1, "hook": 1, "cell": 1, "rebase": 1, "land": 1, "park": 2, "run": 3}
    if not arguments or arguments[0] not in verbs or len(arguments) - 1 < verbs[arguments[0]]:
        sys.exit(__doc__)
    try:
        run_verb(arguments[0], arguments[1:])
    except GitFailed as failed:
        sys.exit(f"factory: {failed}")
    finally:
        if RECORDED:
            refresh_page()


def run_verb(verb, rest):
    if verb == "status":
        print(status())
    elif verb == "save":
        save()
    elif verb == "next":
        print("\n".join(next_actions()) or "nothing for the lead now: agents work, and the landing loop lands")
    elif verb == "prove":
        cause = cause_named(rest[0])
        passed = subprocess.run(["bash", "-c", cause["proof"]], cwd=REPO, capture_output=True).returncode == 0
        record("proved", cause["id"], proved=passed)
        print(f"{cause['id']}: " + ("DONE: the proof passes in the checkout." if passed else f"the proof does not pass yet: {cause['proof']}"))
    elif verb == "measure":
        measure()
    elif verb == "report":
        show_report()
    elif verb == "page":
        write_page()
    elif verb == "hook":
        hook(rest[0])
    elif verb == "cell":
        make_cell(cause_named(rest[0]))
    elif verb == "run":
        run_in_place(cause_named(rest[0]), rest[1], rest[2:])
    elif verb == "rebase":
        rebase(cause_named(rest[0]))
    elif verb == "commit":
        print(commit(rest[0], rest[1:]) or "factory: the commit failed; see the last ledger line.")
    elif verb == "tasks":
        print("\n".join(loop_lines()))
    elif verb == "check":
        check_place(cause_named(rest[0]), rest[1:])
    elif verb == "close":
        close_subject()
    elif verb == "prune":
        prune()
    elif verb == "land":
        land(cause_named(rest[0]))
    elif verb == "park":
        park(cause_named(rest[0]), " ".join(rest[1:]))


if __name__ == "__main__":
    main(sys.argv[1:])
