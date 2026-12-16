#!/usr/bin/env python3
"""The factory: the causes of go-port/todo.md, one cell per cause, and one gate into the checkout.

  status                      the list, the open cells, the measured state of the checkout
  measure                     run the check on the checkout as it is now, in a mirror
  cell <cause>[.<piece>]      make a cell: a copy of the checkout on the Linux disk. A piece is one part of a cause with its own cell
  run <cause> <dir> <cmd...>  run a command in the cell, in <dir> below the cell root
  check <cause> [<pkg>...]    the fast check of packages of the cell (dirs below packages/orch-go); none: those changed since its last clean check
  rebase <cause>              bring the landings of other causes into the cell
  land <cause>                pre-gate, then into the line; it waits for the gate's verdict on this piece and runs the gate when no one does
  park <cause> <reason...>    set a cause aside, with the reason
  report                      write report.html
  hook pre|start|stop         the Claude Code hooks
"""
import fcntl
import fnmatch
import hashlib
import html
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import time
from concurrent.futures import ThreadPoolExecutor, wait
from contextlib import contextmanager
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parent.parent
CONFIG = json.loads((HERE / "factory.json").read_text())
ROOT = Path(CONFIG["root"])
MAIN, GATE, CELLS, LOGS = ROOT / "main", ROOT / "gate", ROOT / "cells", ROOT / "logs"
LEDGER, DOC, BASE = HERE / "ledger.jsonl", HERE.parent / "todo.md", ROOT / "base.json"
QUEUE, BATCH = ROOT / "queue", ROOT / "batch"
TOOL = "python3 go-port/factory/f.py"
# The way findings are read. A base that was read another way is measured again.
READS = 3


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
        if cause["id"] == name.split(".")[0]:
            return {**cause, "cell": name}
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


def cells_of(name):
    """The cells of a cause: one for the cause, or one per piece named <cause>.<piece>."""
    return sorted(path.name for path in CELLS.glob("*") if path.is_dir() and path.name.split(".")[0] == name) if CELLS.is_dir() else []


def state_of(name, history):
    """done: its proof passed. parked: set aside. cell: in work. open: nobody works on it."""
    mine = [entry for entry in history if of_cause(entry, name)]
    if any(entry["event"] in ("landed", "proved") and entry.get("proved") for entry in mine):
        return "done"
    if mine and mine[-1]["event"] == "parked":
        return "parked"
    return "cell" if cells_of(name) else "open"


def open_causes():
    history = events()
    return [cause for cause in causes() if state_of(cause["id"], history) in ("open", "cell")]


# ---------- trees

def sync(source, target):
    """Make target the same as source. A kept directory stays as it is on each side."""
    target.mkdir(parents=True, exist_ok=True)
    kept = [flag for name in CONFIG["kept"] for flag in ("--exclude", name)]
    subprocess.run(["rsync", "-a", "--delete", *kept, f"{source}/", f"{target}/"], check=True)


def snapshot(tree):
    """The content hash of each gated file below tree, by its path from the tree root."""
    hashes = {}
    for gated in CONFIG["gated"]:
        for folder, folders, files in os.walk(tree / gated):
            folders[:] = [name for name in folders if name not in CONFIG["kept"]]
            for name in files:
                path = Path(folder) / name
                if path.is_symlink() or any(fnmatch.fnmatch(name, skipped) for skipped in CONFIG["skipped"]):
                    continue
                hashes[path.relative_to(tree).as_posix()] = digest(path)
    return hashes


def digest(path):
    return hashlib.sha1(path.read_bytes()).hexdigest()


def present(hashes):
    """The files of {path: hash} that exist: a path with no hash is a file that is gone."""
    return {path: sha for path, sha in hashes.items() if sha}


def changes(before, after):
    return sorted(path for path in before.keys() | after.keys() if before.get(path) != after.get(path))


def overlay(source, target, paths):
    """Give target the source's copy of each path; a path the source lacks is deleted."""
    for path in paths:
        if (source / path).exists():
            put(source / path, target / path)
        else:
            (target / path).unlink(missing_ok=True)


def put(source, target, content=None):
    """Give target the content of source (or `content`, with the mode of source) by a rename: a hard link to the old target keeps the old text."""
    target.parent.mkdir(parents=True, exist_ok=True)
    fresh = target.with_name(f".{target.name}.{os.getpid()}.new")
    if source.exists():
        shutil.copy(source, fresh)
    if content is not None:
        fresh.write_bytes(content)
    fresh.replace(target)


def base_of(name):
    """The base of a cell: the gated files of the checkout as the cell last took them, for a three-way merge."""
    return ROOT / "bases" / name


def link_copy(source, target):
    """Make target a hard-link copy of the gated folders of source. It holds each file as it is now, because the tool only ever replaces a file, never writes it in place."""
    for gated in CONFIG["gated"]:
        (target / gated).mkdir(parents=True, exist_ok=True)
        kept = [flag for folder in CONFIG["kept"] for flag in ("--exclude", folder)]
        subprocess.run(["rsync", "-a", "--delete", *kept, f"--link-dest={source / gated}", f"{source / gated}/", f"{target / gated}/"], check=True)


def keep_base(name):
    """Make the cell's base the copy of the checkout as it is now."""
    link_copy(MAIN, base_of(name))


def held_texts(wanted):
    """The content of each file at its held digest, found in the last `history_depth` commits of the checkout (git, read only): {path: bytes}."""
    revs = subprocess.run(["git", "-C", REPO, "rev-list", "-n", str(CONFIG["history_depth"]), "HEAD"], capture_output=True, text=True).stdout.split()
    asked = [(rev, path) for rev in revs for path in wanted]
    if not asked:
        return {}
    stream = subprocess.run(["git", "-C", REPO, "cat-file", "--batch"], input="".join(f"{rev}:{path}\n" for rev, path in asked).encode(), capture_output=True).stdout
    found, position = {}, 0
    for _, path in asked:
        end = stream.find(b"\n", position)
        if end < 0:
            break
        header, position = stream[position:end].split(), end + 1
        if len(header) == 3 and header[1] == b"blob":
            content, position = stream[position:position + int(header[2])], position + int(header[2]) + 1
            if hashlib.sha1(content).hexdigest() == wanted[path]:
                found.setdefault(path, content)
    return found


def recover_base(name, held, late):
    """Give a cell made before bases its base: the checkout copy, and for each file the checkout changed below the cell, its content at the held digest. A file not found there has no base."""
    keep_base(name)
    base = base_of(name)
    found = held_texts({path: held[path] for path in late if held.get(path)})
    for path in late:
        if path in found:
            put(base / path, base / path, found[path])
        else:
            (base / path).unlink(missing_ok=True)


def same_file(first, second):
    """Whether two paths hold the same bytes; two missing files are the same."""
    if first.exists() != second.exists():
        return False
    return not first.exists() or first.read_bytes() == second.read_bytes()


def back_up(name, cell):
    """Save the cell as hard links below <root>/backups before a rebase writes in it, and keep the last `backups_kept` of it. Returns the path."""
    saved = ROOT / "backups" / f"{name}-{time.strftime('%H%M%S')}"
    link_copy(cell, saved)
    mine = sorted((folder for folder in saved.parent.iterdir() if folder.name.rsplit("-", 1)[0] == name), key=lambda folder: folder.stat().st_mtime)
    for gone in mine[:-CONFIG["backups_kept"]]:
        shutil.rmtree(gone)
    return saved


def theirs_left(cell):
    """Each `.theirs` copy in the cell: a conflict that the owner has not merged yet."""
    return sorted(path.relative_to(cell).as_posix() for gated in CONFIG["gated"] for path in (cell / gated).rglob("*.theirs"))


def three_way(mine, base, theirs):
    """The three-way merge of one file with diff3: the merged bytes, or None on a real conflict or a side that lacks the file."""
    if mine.exists() and theirs.exists() and mine.read_bytes() == theirs.read_bytes():
        return theirs.read_bytes()
    if not (mine.exists() and base.exists() and theirs.exists()):
        return None
    done = subprocess.run(["diff3", "-m", "-E", mine, base, theirs], capture_output=True)
    return done.stdout if done.returncode == 0 else None


def merge_behind(name, cell, late, checkout_tree):
    """The merge of each file that the checkout changed below the cell: {path: merged bytes}, and the paths that conflict. A cell with no base yet, or a file whose `.theirs` copy waits, conflicts."""
    base, merges, conflicts = base_of(name), {}, []
    for path in late:
        unmerged = not base.is_dir() or (cell / f"{path}.theirs").exists()
        merged = None if unmerged else three_way(cell / path, base / path, checkout_tree / path)
        if merged is None:
            conflicts.append(path)
        else:
            merges[path] = merged
    return merges, conflicts


@contextmanager
def locked(name, wait=True):
    """Hold the lock file `name` below the root. With wait off, it yields False at once when another process holds it."""
    ROOT.mkdir(parents=True, exist_ok=True)
    with (ROOT / name).open("a") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | (0 if wait else fcntl.LOCK_NB))
        except BlockingIOError:
            yield False
            return
        yield True


def one_at_a_time(wait=True):
    """The line of landings: one gate run at a time."""
    return locked("lock", wait)


def main_held():
    """The short lock on the copy of the checkout. A cell and a rebase take only this, so they do not wait for a check."""
    return locked("main.lock")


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
        done = subprocess.run(shlex.split(command), cwd=tree / CONFIG["gate_dir"], capture_output=True, text=True)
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
        subprocess.run(CONFIG["install"], cwd=tree, check=True, capture_output=True)
    LOGS.mkdir(parents=True, exist_ok=True)
    try:
        done = subprocess.run(CONFIG["check"], cwd=tree, capture_output=True, text=True, timeout=CONFIG["check_timeout_s"])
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


def measured_checkout():
    """The checkout as it is now and the findings of the check on it. A checkout that changed outside the gate is measured again."""
    with main_held():
        sync(REPO, MAIN)
        checkout = snapshot(MAIN)
        sync(MAIN, GATE)
    base = json.loads(BASE.read_text()) if BASE.exists() else None
    if base is None or base.get("reads") != READS or base["manifest"] != checkout:
        drifted = changes(base["manifest"], checkout) if base else []
        base = {"manifest": checkout, "reads": READS, **check(GATE, LOGS / "base.txt")}
        BASE.write_text(json.dumps(base))
        record("measured", None, findings=len(base["findings"]), changed_outside_the_gate=drifted[:40], changed_count=len(drifted))
    return checkout, base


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


def read_lines(path):
    if not path.exists():
        return []
    loaded = json.loads(path.read_text())
    return [line for line in loaded if isinstance(line, str)] if isinstance(loaded, list) else path.read_text().splitlines()


TEST_FILE = re.compile(r"(_test\.go|\.test\.tsx?)$")
TEST_CASE = re.compile(r"^func Test\w+\(|^\s*(test|it)\(", re.MULTILINE)
TEST_SKIP = re.compile(r"\bt\.Skip\w*\(|\b(test|it|describe)\.(skip|todo)\(")


def read_text(path):
    return path.read_text(errors="replace") if path.exists() else ""


def held_tests(changed, cause):
    """The changed test files whose test count a landing keeps. A test file that the cause opens goes with the code the cause deletes."""
    return [path for path in changed if TEST_FILE.search(path) and not opened(path, cause)]


def refusals_before_check(cause, cell, changed):
    """The reasons that refuse a landing before the check runs: guard files, a grown baseline, fewer tests."""
    reasons = [f"guard file changed: {path}" for path in changed
               if any(fnmatch.fnmatch(path, pattern) for pattern in CONFIG["frozen"]) and not opened(path, cause)]
    reasons += [f"baseline grew: {path}" for path in changed
                if path.endswith("-baseline.json") and not opened(path, cause)
                and baseline_grew(read_lines(MAIN / path), read_lines(cell / path))]
    tests = held_tests(changed, cause)
    before = "".join(read_text(MAIN / path) for path in tests)
    after = "".join(read_text(cell / path) for path in tests)
    if len(TEST_CASE.findall(after)) < len(TEST_CASE.findall(before)):
        reasons.append(f"fewer tests: {len(TEST_CASE.findall(before))} before, {len(TEST_CASE.findall(after))} after, in {', '.join(tests)}")
    if len(TEST_SKIP.findall(after)) > len(TEST_SKIP.findall(before)):
        reasons.append(f"a test is skipped: {', '.join(tests)}")
    return reasons


# ---------- commands

def cell_of(cause):
    cell, held = CELLS / cause["cell"], CELLS / f"{cause['cell']}.json"
    if not cell.is_dir() or not held.exists():
        sys.exit(f"factory: no cell for '{cause['cell']}'. Make it: {TOOL} cell {cause['cell']}")
    return cell, held


def make_cell(cause):
    cell = CELLS / cause["cell"]
    if not cell.is_dir() and cause["cell"] != cause["id"]:
        sys.exit(f"factory: banned: a cell per piece ('{cause['cell']}'). One problem has one cell, named for the problem, and one owner: {TOOL} cell {cause['id']}. See go-port/SYSTEM.md.")
    if not cell.is_dir() and not (HERE / "sites" / f"{cause['id']}.tsv").exists():
        sys.exit(f"factory: banned: work with no decided fix. Find the shared point of '{cause['id']}' and write the decision per site group in "
                 f"go-port/factory/sites/{cause['id']}.tsv first. See go-port/SYSTEM.md, outer loop, steps 1 and 2.")
    sites = site_count(cause)
    if not cell.is_dir() and sites > CONFIG["program_sites"] and not has_method(cause):
        sys.exit(f"NO PROGRAM: {cause['id']} has {sites} sites. A change at many sites is one rewrite program (go-port/SYSTEM.md, \"The lesson of optionals\"). "
                 'Write the line "method: program <command>" in go-port/todo.md, or "method: hand <reason>".')
    if not cell.is_dir():
        with main_held():
            sync(REPO, MAIN)
            sync(MAIN, cell)
            if (GATE / "node_modules").exists():
                subprocess.run(["cp", "-al", GATE / "node_modules", cell / "node_modules"], check=True)
            (CELLS / f"{cause['cell']}.json").write_text(json.dumps(snapshot(cell)))
            keep_base(cause["cell"])
            record("cell", cause["cell"])
    print(f"cell   {cell}\ncause  {cause['cell']}: {cause['title']}\npoint  {cause['point']}\nproof  {cause['proof']}\n"
          f"The system and the rules: go-port/SYSTEM.md. The shape of this cause: go-port/todo.md.\n"
          f"Edit only below the cell. Run a command in it: {TOOL} run {cause['cell']} packages/orch-go go test ./internal/...\n"
          f"Land a piece: {TOOL} land {cause['cell']}   (the check decides; a piece that makes nothing worse goes in)")


HEAVY = re.compile(r"go\s+(test|vet)\b[^;&|]*\./\.\.\.|go\s+run\s+\./tools/|bun\s+(run\s+)?check|golangci")


def take_cores(width):
    """Wait until `width` cores of the owner budget (`owner_cores`) are free, and hold them until the returned descriptors close. A long wait is said."""
    ROOT.mkdir(parents=True, exist_ok=True)
    started = time.time()
    while True:
        held = []
        for number in range(CONFIG["owner_cores"]):
            core = os.open(ROOT / f"core.{number}", os.O_CREAT | os.O_RDWR)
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
    """The environment of an owner command: the Go tool and the programs it builds use at most `run_width` cores."""
    width = str(CONFIG["run_width"])
    flags = " ".join(part for part in (os.environ.get("GOFLAGS", ""), f"-p={width}") if part)
    return {**os.environ, "GOFLAGS": flags, "GOMAXPROCS": width}


def run_in_cell(cause, folder, command):
    cell, _ = cell_of(cause)
    if HEAVY.search(" ".join(command)) and not os.environ.get("FACTORY_LEAD"):
        sys.exit("factory: a worker does not run the whole-module checks or a guard: the lead runs them one time at the gate.\n"
                 f"The fast check of a package, with the guards: {TOOL} check {cause['cell']} internal/<package>\n"
                 "Test only the packages you edited: go test ./internal/<package>/...\n"
                 f"When the piece passes its check and those tests: {TOOL} land {cause['cell']}   (it puts the piece in the line), then end with your report.")
    take_cores(CONFIG["run_width"])
    os.chdir(cell / folder)
    low = CONFIG["low_priority"]
    os.execvpe(low[0], [*low, *command], owner_env())


# ---------- the fast check: the quick tier is the inner loop of an owner, the full tier the pre-gate of a landing

def guard_binary(tool):
    """The built program of the guard `./tools/<name>` of the gate copy: built one time, and again when a source of the tools is newer."""
    module = GATE / CONFIG["gate_dir"]
    built = ROOT / "guards" / Path(tool).name
    newest = max(path.stat().st_mtime for path in (module / "tools").rglob("*.go"))
    if not built.exists() or built.stat().st_mtime < newest:
        built.parent.mkdir(parents=True, exist_ok=True)
        fresh = built.with_name(f"{built.name}.{os.getpid()}")
        subprocess.run(["go", "build", "-o", fresh, tool], cwd=module, capture_output=True, env=owner_env())
        if fresh.exists():
            fresh.replace(built)
    return built


def guard_command(command):
    """A guard's command as it runs here: `go run ./tools/<name>` is its built program."""
    if command[:2] == ["go", "run"] and command[2].startswith("./tools/"):
        return [str(guard_binary(command[2])), *command[3:]]
    return command


def run_low(command, module):
    """The exit code and the text of an owner command in the module, at low priority and narrow. It writes nothing in the module."""
    done = subprocess.run([*CONFIG["low_priority"], *command], cwd=module, capture_output=True, text=True, env=owner_env())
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
    compiles = ([["go", "build", "-o", os.devnull, *targets]] + ([["go", "vet", *targets]] if tier == "full" else [])) if targets else []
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
    return ROOT / "checked" / f"{cause['cell']}.{tier}"


def clean_since(cause, cell, packages, tier):
    """The time of the last clean check of the tier when it covered the packages and no gated file of the cell changed after it, else None."""
    mark = clean_mark(cause, tier)
    if not mark.exists() or not set(packages) <= set(json.loads(mark.read_text())):
        return None
    since = mark.stat().st_mtime
    return None if any(next(edited(cell / gated, since), None) is not None for gated in CONFIG["gated"]) else since


def check_cell(cause, packages):
    """The owner's verb: the quick check of the packages, or of each package edited since the cell's last clean quick check. Prints only the findings."""
    cell, held_file = cell_of(cause)
    module, started, mark = cell / CONFIG["gate_dir"], time.time(), clean_mark(cause, "quick")
    asked = sorted({Path(folder).as_posix() for folder in packages})
    unknown = sorted(set(asked) - set(go_packages(module, asked)))
    if unknown:
        sys.exit(f"factory: no Go package {', '.join(unknown)} below {module}. Name a package by its folder below {CONFIG['gate_dir']}, for example internal/store.")
    packages = asked or go_packages(module, edited(module, (mark if mark.exists() else held_file).stat().st_mtime))
    since = clean_since(cause, cell, packages, "quick")
    if since is not None:
        print(f"check: ok (no change since {time.strftime('%H:%M:%S', time.localtime(since))})")
        return
    found = tier_findings(cause, cell, packages, "quick")
    seconds = f"{time.time() - started:.1f}s"
    print("\n".join([*found, f"check: {counted_findings(found)} findings in {seconds}" if found else f"check: ok in {seconds}"]))
    sys.exit(1 if found else 0)


def tier_findings(cause, cell, packages, tier):
    """The findings of one tier on the packages, recorded in the ledger. A clean run moves the tier's mark to its start."""
    started = time.time()
    found = fast_check(cell, packages, tier)
    record("checked", cause["cell"], tier=tier, packages=packages, findings=found[:20], count=counted_findings(found))
    if not found:
        mark = clean_mark(cause, tier)
        mark.parent.mkdir(parents=True, exist_ok=True)
        mark.write_text(json.dumps(packages))
        os.utime(mark, (started, started))
    return found



def rebase(cause):
    """Take what other causes landed. A file that equals its base takes the checkout's copy; an edited one is merged three ways; on a real conflict the owner's copy stays and the checkout's goes beside it as <file>.theirs."""
    cell, held_file = cell_of(cause)
    waiting = theirs_left(cell)
    if waiting:
        sys.exit("factory: merge each .theirs copy into its file and delete the copy, then rebase again:\n  " + "\n  ".join(waiting))
    taken, merged, conflicts = [], [], []
    with main_held():
        sync(REPO, MAIN)
        saved = back_up(cause["cell"], cell)
        held, checkout, base = json.loads(held_file.read_text()), snapshot(MAIN), base_of(cause["cell"])
        late = changes(held, checkout)
        if not base.is_dir():
            recover_base(cause["cell"], held, late)
        for path in late:
            untouched = same_file(cell / path, base / path)
            text = None if untouched else three_way(cell / path, base / path, MAIN / path)
            if untouched or text is not None:
                (taken if untouched else merged).append(path)
                if untouched:
                    overlay(MAIN, cell, [path])
                else:
                    put(cell / path, cell / path, text)
                held[path] = checkout.get(path)
                overlay(MAIN, base, [path])
                continue
            conflicts.append(path)
            put(MAIN / path, cell / f"{path}.theirs", None if (MAIN / path).exists() else b"")
            if not (base / path).exists():
                overlay(MAIN, base, [path])
        held_file.write_text(json.dumps(present(held)))
    print(f"rebased {cause['cell']}. The cell before it: {saved}. {len(taken)} files taken from the checkout, {len(merged)} merged three ways. "
          + (f"{len(conflicts)} real conflicts: your copy stays, and the checkout's copy is beside it as <file>.theirs. Merge it into yours, delete the .theirs copy, then rebase again:\n  "
             + "\n  ".join(conflicts) if conflicts else "No conflict."))


def refuse(piece, reason, details):
    record("refused", piece["cell"], reason=reason, details=details[:40], count=len(details))
    (QUEUE / piece["cell"]).unlink(missing_ok=True)


def queued():
    """The cells in the line, oldest ticket first. A ticket that leaves while it is read is not in it."""
    stamped = []
    for ticket in QUEUE.iterdir() if QUEUE.is_dir() else []:
        try:
            stamped.append((ticket.stat().st_mtime, ticket.name))
        except FileNotFoundError:
            continue
    return [name for _, name in sorted(stamped)]


def waiting_pieces():
    """Each cell that asked to land, with its change. A cell with no change leaves the line."""
    pieces = []
    for name in queued():
        ticket = QUEUE / name
        cause = cause_named(name)
        cell, held_file = cell_of(cause)
        mine = snapshot(cell)
        changed = changes(json.loads(held_file.read_text()), mine)
        if not changed:
            ticket.unlink(missing_ok=True)
            continue
        pieces.append({**cause, "tree": cell, "held_file": held_file, "mine": mine, "changed": changed})
    return pieces


def behind(changed, held, checkout):
    """The changed files whose copy in the checkout is not the one the cell started from."""
    return [path for path in changed if checkout.get(path) != held.get(path)]


def may_enter(piece, checkout):
    """Refuse a piece that is behind the checkout or does what no landing may do. True when the piece can go to the check."""
    late = behind(piece["changed"], json.loads(piece["held_file"].read_text()), checkout)
    merges, conflicts = merge_behind(piece["cell"], piece["tree"], late, MAIN)
    if conflicts:
        refuse(piece, f"the checkout changed below the cell, and the three-way merge has a real conflict. Run: {TOOL} rebase {piece['cell']}", conflicts)
        return False
    if merges:
        merge_piece(piece, merges)
    early = refusals_before_check(piece, piece["tree"], piece["changed"])
    if early:
        refuse(piece, "the change does what no landing may do", early)
    return not early


def merge_piece(piece, merges):
    """Give the piece a scratch tree: the cell's changed files with each merge in place. The piece then lands the merged text."""
    scratch = ROOT / "merged" / piece["cell"]
    shutil.rmtree(scratch, ignore_errors=True)
    for path in piece["changed"]:
        if (piece["tree"] / path).exists():
            put(piece["tree"] / path, scratch / path, merges.get(path))
    piece["merges"] = {path: piece["mine"].get(path) for path in merges}
    piece["mine"] = {**piece["mine"], **{path: hashlib.sha1(text).hexdigest() for path, text in merges.items()}}
    piece["tree"] = scratch


def settle(piece):
    """After a landing: the cell and its base hold what landed. A merged file goes into the cell only when the owner did not edit it after the landing began."""
    cell = CELLS / piece["cell"]
    for path, before in piece.get("merges", {}).items():
        if (cell / path).exists() and digest(cell / path) == before:
            put(GATE / path, cell / path)
    if base_of(piece["cell"]).is_dir():
        overlay(GATE, base_of(piece["cell"]), piece["changed"])


def apart(pieces):
    """Split pieces into those that change different files, and those that share a file with an earlier one."""
    together, later, taken = [], [], set()
    for piece in pieces:
        if taken & set(piece["changed"]):
            later.append(piece)
        else:
            together.append(piece)
            taken |= set(piece["changed"])
    return together, later


def land_together(pieces):
    """Land pieces with one check. When the check finds a new problem, each half is tried alone, so one bad piece does not stop the others."""
    if not pieces:
        return
    checkout, base = measured_checkout()
    together, later = apart([piece for piece in pieces if may_enter(piece, checkout)])
    if together:
        for piece in together:
            overlay(piece["tree"], GATE, piece["changed"])
        run_prunes()
        names = "+".join(piece["cell"] for piece in together)
        log = LOGS / f"{names[:80]}-{time.strftime('%H%M%S')}.txt"
        measure = check(GATE, log)
        found, ran_before = measure["findings"], set(base["ran"])
        # A finding of a check that did not run on the checkout was hidden there, not made by this change.
        worse = sorted(finding for finding in set(found) - set(base["findings"])
                       if finding.split(" ")[0] in ran_before or not finding.startswith("check:"))
        if worse and len(together) > 1:
            half = len(together) // 2
            land_together(together[:half])
            land_together(together[half:])
        elif worse:
            refuse(together[0], f"the check finds {len(worse)} new problems (full text: {log})", worse)
        else:
            enter(together, checkout, base, measure)
    land_together(later)


def enter(pieces, checkout, base, measure):
    """Copy each piece into the checkout and record it. The check passed on all of them together."""
    landed = dict(checkout)
    with main_held():
        for piece in pieces:
            overlay(GATE, REPO, piece["changed"])  # the copy that the check read, not the tree that an owner can edit meanwhile
            landed.update({path: piece["mine"].get(path) for path in piece["changed"]})
    BASE.write_text(json.dumps({"manifest": present(landed), "reads": READS, **measure}))
    fixed = len(set(base["findings"]) - set(measure["findings"]))
    for piece in pieces:
        whole_check = piece["proof"].split() == CONFIG["check"]
        proved = not measure["findings"] if whole_check else subprocess.run(["bash", "-c", piece["proof"]], cwd=GATE, capture_output=True).returncode == 0
        landed = {path: digest(GATE / path) if (GATE / path).exists() else None for path in piece["changed"]}
        held = {**json.loads(piece["held_file"].read_text()), **landed}
        piece["held_file"].write_text(json.dumps(present(held)))
        settle(piece)
        record("landed", piece["cell"], files=piece["changed"][:60], file_count=len(piece["changed"]), fixed=fixed,
               left=len(measure["findings"]), proved=proved, together=[other["cell"] for other in pieces if other is not piece])
        (QUEUE / piece["cell"]).unlink(missing_ok=True)
    lower_baselines()
    whole = list(progress(events()))
    record("progress", None, percent=sum(row["landed"] for row in whole) // len(whole), counts={row["id"]: row["now"] for row in whole if row["now"] is not None})
    commit_landed(pieces, len(measure["findings"]))


def run_prunes():
    """Run each guard's prune in the gate copy: a count that fell is then the baseline, before the check reads it."""
    for command in CONFIG["prunes"]:
        subprocess.run(command, cwd=GATE / CONFIG["gate_dir"], capture_output=True)


def lower_baselines():
    """Run each guard's prune in the gate copy and take each baseline that only went down into the checkout. The counts are then the real counts."""
    folder = GATE / CONFIG["gate_dir"]
    base, lowered = json.loads(BASE.read_text()), []
    with main_held():
        for file in sorted(folder.glob("*-baseline.json")):
            path = file.relative_to(GATE).as_posix()
            before, after = read_lines(REPO / path), read_lines(file)
            if before != after and not baseline_grew(before, after):
                put(file, REPO / path)
                put(file, MAIN / path)
                base["manifest"][path] = digest(file)
                lowered.append(path)
    BASE.write_text(json.dumps(base))
    return lowered


def prune():
    """The lead's verb: lower each baseline of the checkout to the real counts, and commit."""
    with one_at_a_time():
        measured_checkout()
        run_prunes()
        lowered = lower_baselines()
    if lowered:
        commit(f"Go port: {len(lowered)} guard baselines lowered to the real counts", [Path(path).name for path in lowered])
    print("lowered: " + (", ".join(Path(path).name for path in lowered) or "nothing"))


def commit(title, bullets):
    """One commit of the checkout, on the Windows side, with the alias that adds each change. Bryan's word: the factory commits each landing."""
    history = events()
    done = sum(state_of(cause["id"], history) == "done" for cause in causes())
    lines = [title[:70], "", *[f"- {bullet}" for bullet in bullets], f"- {done} of {len(causes())} causes done ({done * 100 // len(causes())}%)"]
    script = ROOT / "commit.ps1"
    script.write_text("Set-Location " + windows_path(REPO) + "\n$message = @'\n" + "\n".join(lines).replace("'@", "' @") + "\n'@\n"
                      "git cmt $message\ngit log -1 --format=%h\n")
    done_run = subprocess.run([CONFIG["powershell"], "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", windows_path(script)],
                              capture_output=True, text=True)
    commit_id = done_run.stdout.strip().splitlines()[-1] if done_run.returncode == 0 and done_run.stdout.strip() else ""
    record("committed", None, commit=commit_id, title=title[:70], failed=done_run.stderr.strip()[-300:] if not commit_id else "")
    return commit_id


def windows_path(path):
    return subprocess.run(["wslpath", "-w", str(path)], capture_output=True, text=True, check=True).stdout.strip()


def commit_landed(pieces, left):
    names = ", ".join(piece["cell"] for piece in pieces)
    return commit(f"Go port: {names} land; {left} findings left" if len(names) < 36 else f"Go port: {len(pieces)} pieces land; {left} findings left",
                  [f"{piece['cell']}: {piece['title']} ({len(piece['changed'])} files)" for piece in pieces])


def subject():
    """The one problem in work: the outer loop. The doc names it in the line `subject: <cause>`."""
    named = re.search(r"^subject: (\S+)$", DOC.read_text(), re.MULTILINE)
    return named[1] if named else None


def tasks(name):
    """The inner loop of a subject: each owner of its site table with the files it owns. A row with owner `-` stays as it is."""
    owned = {}
    for line in (HERE / "sites" / f"{name}.tsv").read_text().splitlines()[1:]:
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
    states = task_states(name)
    return [f"SUBJECT (outer loop): {name}. Tasks (inner loop): " + ", ".join(f"{owner} {last['state']}" for owner, last in states.items()),
            f"  one task: edit its files in {CELLS / name}, then {TOOL} check {name} <its package folders>. All verified: {TOOL} close"]


def outcome(cause):
    """The last landing or refusal of the cell, as the text its worker reads."""
    mine = [entry for entry in events() if entry["cause"] == cause["cell"] and entry["event"] in ("landed", "refused")]
    if not mine:
        return 1, f"factory: '{cause['cell']}' has no landing and no refusal yet. Run land again."
    last = mine[-1]
    if last["event"] == "refused":
        shown = "\n  ".join(last["details"])
        return 1, f"REFUSED {cause['cell']} at {last['at'][11:]}: {last['reason']}\n  {shown}\nNothing went into the checkout. Fix the cell and land again."
    proof = "DONE: the proof passes." if last["proved"] else f"The proof does not pass yet: {cause['proof']}"
    return 0, (f"LANDED {cause['cell']} at {last['at'][11:]}: {last['file_count']} files, {last['fixed']} findings gone, "
               f"{last['left']} left in the checkout.\n{proof}")


def pre_gate(cause, cell, held, changed):
    """The refusals that a landing can see in seconds: a file that the checkout changed below the cell with a real conflict, then the full tier of the fast check on each changed package."""
    on_disk = [path for path in changed if (REPO / path).exists()]
    _, conflicts = merge_behind(cause["cell"], cell, behind(changed, held, {path: digest(REPO / path) for path in on_disk}), REPO)
    found = [f"the checkout changed below the cell in {', '.join(conflicts)}, and the three-way merge has a real conflict. Run: {TOOL} rebase {cause['cell']}"] if conflicts else []
    prefix = f"{CONFIG['gate_dir']}/"
    folders = {os.path.dirname(path.removeprefix(prefix)) for path in changed if path.startswith(prefix) and path.endswith(".go")}
    packages = go_packages(cell / CONFIG["gate_dir"], folders)
    return found + ([] if clean_since(cause, cell, packages, "full") is not None else tier_findings(cause, cell, packages, "full"))


def land(cause):
    """Put the piece in the line, when the pre-gate finds nothing. The lead's gate checks each waiting piece with one check."""
    cell, held_file = cell_of(cause)
    held = json.loads(held_file.read_text())
    changed = changes(held, snapshot(cell))
    if not changed:
        sys.exit(f"factory: the cell of '{cause['cell']}' holds no change now. Its last result:\n{outcome(cause)[1]}")
    started = time.time()
    found = pre_gate(cause, cell, held, changed)
    if found:
        record("prechecked", cause["cell"], findings=found[:40], count=counted_findings(found))
        sys.exit("\n".join([f"NOT IN THE LINE: {cause['cell']}. The pre-gate found {counted_findings(found)} findings in {time.time() - started:.1f}s:", *found,
                             f"Fix them in the cell, check with {TOOL} check {cause['cell']}, then land again."]))
    QUEUE.mkdir(parents=True, exist_ok=True)
    (QUEUE / cause["cell"]).write_text(time.strftime("%H:%M:%S"))
    print(f"IN THE LINE: {cause['cell']} (pre-gate clean in {time.time() - started:.1f}s). This command waits for the verdict of this piece. Do not edit the cell meanwhile.", flush=True)
    code, verdict = await_verdict(cause)
    print(verdict)
    sys.exit(code)


def run_batch():
    """One gate run: each piece that waits when it starts goes to one check. The time of the batch file says when it started."""
    BATCH.touch()
    land_together(waiting_pieces())


def running_since():
    return int(time.time() - BATCH.stat().st_mtime) if BATCH.exists() else 0


def await_verdict(cause):
    """Wait until the piece leaves the line: run the gate while no other process does, else watch and say where the piece stands. Returns its outcome."""
    ticket, said = QUEUE / cause["cell"], time.time()
    while ticket.exists():
        with one_at_a_time(wait=False) as free:
            if free:
                run_batch()
                continue
        if time.time() - said >= CONFIG["line_said_s"]:
            line = queued()
            ahead = line.index(cause["cell"]) if cause["cell"] in line else len(line)
            print(f"in the line: {ahead} pieces before yours, the check runs since {running_since()}s", flush=True)
            said = time.time()
        time.sleep(1)
    return outcome(cause)


def gate():
    """The lead's verb: one gate run and the result of each piece, or at once the state of the line when a run is in progress. It never queues."""
    asked = queued()
    with one_at_a_time(wait=False) as free:
        if not free:
            print(f"a gate run is in progress since {running_since()}s. In the line: {', '.join(asked) or 'nothing'}. Each `land` waits for the verdict of its own piece.")
            return
        run_batch()
    for name in asked:
        print(outcome(cause_named(name))[1] + "\n")
    print(checkout_line())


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
        return "checkout: not measured yet"
    found = json.loads(BASE.read_text())["findings"]
    by_check = {}
    for finding in found:
        by_check[finding.split(" ")[0]] = by_check.get(finding.split(" ")[0], 0) + 1
    parts = ", ".join(f"{name} {count}" for name, count in sorted(by_check.items()))
    return f"checkout at the last landing: {len(found)} findings" + (f" ({parts})" if parts else " (bun check passes)")


def status():
    lines = ["FACTORY: read go-port/SYSTEM.md first: the system and what is banned. The list is go-port/todo.md. One problem, one owner, small checked tasks, one gate, one commit per landing.",
             *alarms(), *loop_lines(), checkout_line()]
    for row in rows():
        lines.append(f"  {row['state']:6} {row['id']:18} landed {row['landed']}  refused {row['refused']}  {row['title']}")
    cells = sorted(path.name for path in CELLS.glob("*") if path.is_dir()) if CELLS.is_dir() else []
    lines.append(f"cells: {', '.join(cells) or 'none'}  (below {CELLS})")
    lines += [f"  {entry['at'][5:16]} {entry['event']:8} {entry['cause'] or ''} {entry.get('reason', '')}"[:150] for entry in events()[-5:]]
    lines.append(f"commands: {TOOL} cell|run|rebase|land|park|report. An owner of a problem is Opus on Bryan's order; a helper is haiku. Work is a cause of the list, in its cell. Bryan's page: bun factory (runs in his terminal; Ctrl+C stops it).")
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
    """The count of the cause in the checkout as of the last landing: the findings of the check, or what its measure command prints."""
    if cause["measure"] == "findings":
        return len(json.loads(BASE.read_text())["findings"]) if BASE.exists() else cause["from"]
    printed = subprocess.run(["bash", "-c", cause["measure"]], cwd=MAIN, capture_output=True, text=True).stdout.strip()
    return int(printed) if printed.isdigit() else cause["from"]


def counted_cell(cell):
    """A folder that holds the habit counts of the cell's code as it is now. The guard's own program writes them; the cell is not changed. One count per cell each 20 seconds."""
    module = CONFIG["gate_dir"]
    folder = ROOT / "live" / cell.resolve().name
    written = folder / module / "habits-baseline.json"
    if written.exists() and time.time() - written.stat().st_mtime < 20:
        return folder
    written.parent.mkdir(parents=True, exist_ok=True)
    fresh = written.with_suffix(".new")
    fresh.unlink(missing_ok=True)
    run_low(guard_command([*CONFIG["quick_guards"]["habits"], "-baseline", str(fresh), "-prune"]), cell / module)
    if fresh.exists():
        fresh.replace(written)
    return folder


def count_live(cause):
    """The count of the cause in the cell of its owner, as the code is at this moment. None when the cause has no cell."""
    cell = CELLS / cause["id"]
    if not cell.is_dir() or cause["measure"] == "findings":
        return None
    where = counted_cell(cell) if "habits-baseline.json" in cause["measure"] else cell
    printed = subprocess.run(["bash", "-c", cause["measure"]], cwd=where, capture_output=True, text=True).stdout.strip()
    return int(printed) if printed.isdigit() else None


def live_doubt(cause, history):
    """Why the work copy's count is not used, or None: it is used only when the last check of the work copy passed and nothing below it changed after."""
    checks = [entry for entry in history if entry["event"] == "checked" and entry["cause"] == cause["id"]]
    if not checks:
        return "work copy has no check yet"
    if checks[-1]["count"]:
        return f"work copy does not pass its check ({checks[-1]['count']} findings at {checks[-1]['at'][11:19]})"
    since = time.mktime(time.strptime(checks[-1]["at"], "%Y-%m-%d %H:%M:%S"))
    changed = any(next(edited(CELLS / cause["id"] / gated, since), None) is not None for gated in CONFIG["gated"])
    return "work copy changed after its last check" if changed else None


def progress(history):
    """Each cause with its count in the checkout (`now`, `landed`) and in its cell (`live`, `percent`). A cause without a count is 0 or 100 by its proof."""
    for cause in causes():
        done = state_of(cause["id"], history) == "done"
        if done or not cause["measure"]:
            yield {**cause, "now": None, "live": None, "landed": 100 if done else 0, "percent": 100 if done else 0}
            continue
        now, span = count_now(cause), cause["from"] - cause["to"]
        doubt = live_doubt(cause, history) if (CELLS / cause["id"]).is_dir() else None
        live = None if doubt else count_live(cause)
        live = now if live is None else min(now, live)
        share = lambda count: max(0, min(99, (cause["from"] - count) * 100 // span))
        yield {**cause, "now": now, "live": live, "landed": share(now), "percent": share(live), "doubt": doubt}


def activity():
    """Each cell (a plain copy of the repo, not a git worktree) that agents edit now: how many files changed after the tree was made, and when the last edit was."""
    rows, seen = [], set()
    for held in sorted(CELLS.glob("*.json")) if CELLS.is_dir() else []:
        tree, made, edited, last = CELLS / held.stem, held.stat().st_mtime, 0, 0.0
        if tree.resolve() in seen:
            continue
        seen.add(tree.resolve())
        for gated in CONFIG["gated"]:
            for folder, folders, files in os.walk(tree / gated):
                folders[:] = [name for name in folders if name not in CONFIG["kept"]]
                for name in files:
                    changed = os.lstat(os.path.join(folder, name)).st_mtime
                    if changed > made + 60:
                        edited, last = edited + 1, max(last, changed)
        if edited and time.time() - last < 1800:
            rows.append((held.stem, edited, int(time.time() - last)))
    return sorted(rows, key=lambda row: row[2])


def moving():
    rows = "".join(f"<div class='task {'ok' if idle < 90 else 'wait'}'><b>{html.escape(name)}</b>{edited} files edited<span style='color:#aaa'>last edit {idle}s ago</span></div>"
                   for name, edited, idle in activity())
    return f"<h2>Work copies that owners edit now (plain copies of the repo on the Linux disk, not git worktrees)</h2><div class='tasks'>{rows or 'no work copy was edited in the last 30 minutes'}</div>"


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
    whole = {key: sum(row[key] for row in listed) // len(listed) for key in ("percent", "landed")}
    lines = "".join(
        f"<div class='bar'><label>{html.escape(row['id'])}</label>{track(row)}<b>{row['percent']}%</b><span>{html.escape(row['title'])}"
        + (f" &nbsp; {html.escape(counts_line(row))}" if row["now"] is not None else "")
        + "</span></div>" for row in listed)
    return (f"<div class='whole'><b>{whole['percent']}%</b>{track(whole, 'big')}"
            "</div><div class='legend'><i class='fill'></i>committed: in the checkout, the full check passed"
            "<i class='fill cell'></i>fixed by an owner in its work copy, which passes its check; waits for the full check<i class='todo'></i>to do</div>"
            "<p>A row is done only when it is all bright green and reads 100%.</p>"
            "<p>An owner edits in its own work copy of the repo. A landing copies its files into the checkout after the full check passes, and commits.</p>"
            f"<div class='bars'>{lines}</div>")


COLUMNS = (("open", "Not started"), ("work", "In work"), ("line", "In the line for the gate"),
           ("refused", "Refused by the gate"), ("landed", "Landed in the checkout"), ("done", "Done: the proof passes"))


def cards():
    """One card per piece and per cause without a cell: its column, its name, its title and the fact of its last event."""
    history, titles = events(), {cause["id"]: cause["title"] for cause in causes()}
    waiting = {ticket.name for ticket in QUEUE.iterdir()} if QUEUE.is_dir() else set()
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
        column = "line" if name in waiting else {"cell": "work", "refused": "refused", "landed": "landed"}[entry["event"]]
        fact = {"cell": f"since {entry['at'][11:16]}",
                "refused": f"{entry['at'][11:16]}  {entry.get('reason', '').split(' (full text')[0]}",
                "landed": f"{entry['at'][11:16]}  {entry.get('file_count', 0)} files, {entry.get('fixed', 0)} findings gone"}[entry["event"]]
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


def trend_points(history):
    """The count of findings after each measure and each landing, from the time the count reads each guard."""
    points = [entry["findings"] if entry["event"] == "measured" else entry["left"]
              for entry in history if entry["event"] in ("measured", "landed")]
    return [count for count in points if count < 200]


def sparkline(points):
    if len(points) < 2:
        return ""
    top, width, height = max(points) or 1, 260, 54
    step = width / (len(points) - 1)
    path = " ".join(f"{index * step:.0f},{height - 4 - (count / top) * (height - 8):.0f}" for index, count in enumerate(points))
    return f"<svg width='{width}' height='{height}'><polyline points='{path}' fill='none' stroke='#6c6' stroke-width='2'/></svg>"


def headline(found, history):
    counts = dict(habit_counts())
    done = sum(state_of(cause["id"], history) == "done" for cause in causes())
    tiles = (("Findings of bun check", len(found), "0 is green"), ("Causes done", f"{done} / {len(causes())}", "the list of todo.md"),
             ("any", counts.get("any", 0), "chunk 2, baseline"), ("pointer fields", counts.get("pointer-field", 0), "chunk 3, baseline"),
             ("plain string ids", counts.get("string-id", 0), "named ids, baseline"), ("panics", counts.get("panic", 0), "baseline"))
    body = "".join(f"<div class='tile'><b>{html.escape(str(number))}</b><span>{name}</span><i>{note}</i></div>" for name, number, note in tiles)
    return f"<div class='tiles'>{body}<div class='tile wide'>{sparkline(trend_points(history))}<span>findings over time</span></div></div>"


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


def report(history, listed):
    """Write the page from the ledger and the progress of each cause."""
    found = json.loads(BASE.read_text())["findings"] if BASE.exists() else []
    causes_table = table(("State", "Cause", "Title", "Landed", "Refused", "Last", "Proof"),
                         [[SHOWN_STATE.get(row["state"], row["state"]), *(row[key] for key in ("id", "title", "landed", "refused", "last", "proof"))] for row in rows()])
    ledger_table = table(("At", "Event", "Cause", "Facts"),
                         [[entry["at"], entry["event"], entry["cause"] or "",
                           json.dumps({key: entry[key] for key in entry if key not in ("at", "event", "cause")})[:600]] for entry in reversed(history)])
    page = f"""<!doctype html><meta charset="utf-8"><meta http-equiv="refresh" content="5"><title>Factory</title><style>{STYLE}</style>
<h1>Factory: Go port</h1><p>Written {time.strftime('%H:%M:%S')}. Each owner command rewrites it; <code>bun factory</code> in your terminal keeps it live too.</p>
{bars(listed)}{headline(found, history)}{moving()}{loops(listed)}{board()}
<details open><summary>Findings of bun check on the checkout ({len(found)})</summary><pre>{html.escape(chr(10).join(found))}</pre></details>
<details><summary>Causes and proofs</summary>{causes_table}</details>
<details><summary>Habit sites in the baseline of the checkout</summary>{table(("Habit", "Sites"), habit_counts())}</details>
<details><summary>Ledger, newest first</summary>{ledger_table}</details>"""
    fresh = HERE / "report.html.new"
    fresh.write_text(page)
    fresh.replace(HERE / "report.html")


def page_fresh():
    page = HERE / "report.html"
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
    ROOT.mkdir(parents=True, exist_ok=True)
    with (ROOT / "page.lock").open("w") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            return
        if not page_fresh():
            history = events()
            report(history, list(progress(history)))


def page_cycle():
    """One cycle of the live page: write the page and return the status line."""
    history = events()
    listed = list(progress(history))
    report(history, listed)
    done = sum(row["percent"] for row in listed) // max(len(listed), 1)
    landed = sum(row["landed"] for row in listed) // max(len(listed), 1)
    found = len(json.loads(BASE.read_text())["findings"]) if BASE.exists() else 0
    editing = ", ".join(name for name, _, idle in activity() if idle < 120) or "none"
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


def show_report():
    """Bryan's verb: open the page, then keep it live from this terminal. Only Ctrl+C or a newer `bun factory` ends it. Nothing runs in the background."""
    mark = ROOT / "watch.pid"
    mark.parent.mkdir(parents=True, exist_ok=True)
    mark.write_text(str(os.getpid()))
    shown = subprocess.run(["wslpath", "-w", HERE / "report.html"], capture_output=True, text=True).stdout.strip()
    if shown and shutil.which("explorer.exe"):
        subprocess.run(["explorer.exe", shown])
    print(f"factory page: {HERE / 'report.html'}\nLive while this command runs, one line each 5 seconds. Ctrl+C stops it.", flush=True)
    try:
        keep_live(page_cycle, lambda: page_held(mark), 5, lambda line: print(line, flush=True))
        print("A newer `bun factory` keeps the page live now. This one stops.")
    except KeyboardInterrupt:
        print("\nStopped. The page stays as written; it is not live now.")


# ---------- hooks

FILE_TOOLS = ("Edit", "Write", "MultiEdit", "NotebookEdit")
AGENT_TOOLS = ("Agent", "Task")
OWNED = ("go-port/factory/ledger.jsonl",)
DOCS = ("go-port/SYSTEM.md", "go-port/todo.md")
SHELL_WRITE = re.compile(r"\b(sed|perl)\s+-\w*i|\b(tee|rm|patch|truncate)\s|\bgit\s+(checkout|restore)\b")
SHELL_COPY = re.compile(r"\b(cp|mv|rsync|install)\s")


def in_checkout(token, cwd):
    """The path of token from the repo root when it names a gated file of the checkout, else None."""
    token = token.strip("\"'")
    if not token or token.startswith("-"):
        return None
    path = Path(os.path.normpath(token if os.path.isabs(token) else os.path.join(cwd, token)))
    if not path.is_relative_to(REPO):
        return None
    inside = path.relative_to(REPO).as_posix()
    return inside if any(inside == gated or inside.startswith(f"{gated}/") for gated in CONFIG["gated"]) else None


def shell_write(command, cwd):
    """The gated checkout path that a shell command writes, when the command shows one."""
    for part in re.split(r"&&|\|\||[;|\n]", command):
        tokens = part.split()
        gated = [inside for inside in (in_checkout(token, cwd) for token in tokens) if inside]
        redirected = [in_checkout(target, cwd) for target in re.findall(r">>?\s*([^\s&]\S*)", part)]
        if any(redirected):
            return next(inside for inside in redirected if inside)
        if gated and SHELL_WRITE.search(part):
            return gated[0]
        if tokens and SHELL_COPY.search(part) and in_checkout(tokens[-1], cwd):
            return in_checkout(tokens[-1], cwd)
    return None


def denial(tool, asked, cwd):
    """Why the factory refuses this tool call, or None."""
    if tool in FILE_TOOLS:
        target = asked.get("file_path") or asked.get("notebook_path") or ""
        path = Path(os.path.normpath(target if os.path.isabs(target) else os.path.join(cwd, target)))
        inside = path.relative_to(REPO).as_posix() if path.is_relative_to(REPO) else ""
        if inside in OWNED:
            return f"{inside} is not yours to edit. It is written by {TOOL}."
        if tool == "Write" and inside.startswith("go-port/") and inside.endswith(".md") and inside not in DOCS and not path.exists():
            return "Banned: a new document below go-port/. The system is go-port/SYSTEM.md and the list is go-port/todo.md. Put the text there."
        if in_checkout(target, cwd):
            return (f"No tool edits {inside} in the checkout. Edit the same path in the cell of your cause "
                    f"({TOOL} cell <cause> prints it), then {TOOL} land <cause>.")
    if tool in AGENT_TOOLS and asked.get("model") not in CONFIG["agent_models"]:
        return f"A sub agent names its model, and the model is one of: {', '.join(CONFIG['agent_models'])}. This call has model={asked.get('model')!r}."
    if tool == "Bash":
        command = asked.get("command", "")
        model = re.search(r"\borch(?:-go)?\s+spawn\b.*?--model[= ](\S+)", command, re.DOTALL)
        if model and re.search(CONFIG["spawn_models_banned"], model[1], re.IGNORECASE):
            return f"orch spawn with --model {model[1]}: this model is never a sub agent."
        written = shell_write(command, cwd)
        if written:
            return f"This command writes {written} in the checkout. Change the file in the cell of your cause, then {TOOL} land <cause>."
    return None


def hook(event):
    asked = json.loads(sys.stdin.read() or "{}")
    if event == "pre":
        reason = denial(asked.get("tool_name", ""), asked.get("tool_input", {}), asked.get("cwd") or os.getcwd())
        if reason:
            print(json.dumps({"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": f"Factory: {reason}"}}))
    elif event == "start":
        print(status())
    elif event == "stop" and not asked.get("stop_hook_active") and not os.environ.get("ORCH_WORKER"):
        left, missing = open_causes(), " ".join(alarms())
        if left or missing:
            names = ", ".join(cause["id"] for cause in left)
            print(json.dumps({"decision": "block", "reason": f"Factory: {missing + ' ' if missing else ''}{len(left)} causes are open: {names}. "
                              + (f"The next one is '{left[0]['id']}'. " if left else "") +
                              f"If Bryan asked a question, answer it first. One subject at a time (go-port/SYSTEM.md): agents run for the subject only, and the next problem starts when the subject is committed. "
                              f"The lead never waits (go-port/SYSTEM.md): read each gate refusal and send the owner the finding, run the gate when a cell waits, "
                              f"and open the next problem of the hill with its table and an owner. A job over a minute goes to a sub agent. Status: {TOOL} status"}))


def main(arguments):
    verbs = {"status": 0, "measure": 0, "report": 0, "page": 0, "gate": 0, "prune": 0, "tasks": 0, "close": 0, "prove": 1, "check": 1, "commit": 1, "hook": 1, "cell": 1, "rebase": 1, "land": 1, "park": 2, "run": 3}
    if not arguments or arguments[0] not in verbs or len(arguments) - 1 < verbs[arguments[0]]:
        sys.exit(__doc__)
    try:
        run_verb(arguments[0], arguments[1:])
    finally:
        if RECORDED:
            refresh_page()


def run_verb(verb, rest):
    if verb == "status":
        print(status())
    elif verb == "prove":
        cause = cause_named(rest[0])
        with one_at_a_time():
            measured_checkout()
            passed = subprocess.run(["bash", "-c", cause["proof"]], cwd=GATE, capture_output=True).returncode == 0
        if passed:
            record("proved", cause["id"], proved=True)
        print(f"{cause['id']}: " + ("DONE: the proof passes in the checkout." if passed else f"the proof does not pass yet: {cause['proof']}"))
    elif verb == "measure":
        with one_at_a_time():
            measured_checkout()
        print(checkout_line())
    elif verb == "report":
        show_report()
    elif verb == "page":
        write_page()
    elif verb == "hook":
        hook(rest[0])
    elif verb == "cell":
        make_cell(cause_named(rest[0]))
    elif verb == "run":
        run_in_cell(cause_named(rest[0]), rest[1], rest[2:])
    elif verb == "rebase":
        rebase(cause_named(rest[0]))
    elif verb == "commit":
        print(commit(rest[0], rest[1:]) or "factory: the commit failed; see the last ledger line.")
    elif verb == "tasks":
        print("\n".join(loop_lines()))
    elif verb == "check":
        check_cell(cause_named(rest[0]), rest[1:])
    elif verb == "close":
        close_subject()
    elif verb == "prune":
        prune()
    elif verb == "gate":
        gate()
    elif verb == "land":
        land(cause_named(rest[0]))
    elif verb == "park":
        park(cause_named(rest[0]), " ".join(rest[1:]))


if __name__ == "__main__":
    main(sys.argv[1:])
