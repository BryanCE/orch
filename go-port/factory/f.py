#!/usr/bin/env python3
"""The factory: a frozen list of causes, one cell per cause, and one gate into the checkout.

  status                      the list, the open cells, the measured state of the checkout
  measure                     run the check on the checkout as it is now, in a mirror
  cell <cause>[.<piece>]      make a cell: a copy of the checkout on the Linux disk. A piece is one part of a cause with its own cell
  run <cause> <dir> <cmd...>  run a command in the cell, in <dir> below the cell root
  rebase <cause>              bring the landings of other causes into the cell
  land <cause>                check the cell's change on top of the checkout; copy it in only if nothing got worse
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
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parent.parent
CONFIG = json.loads((HERE / "factory.json").read_text())
ROOT = Path(CONFIG["root"])
MAIN, GATE, CELLS, LOGS = ROOT / "main", ROOT / "gate", ROOT / "cells", ROOT / "logs"
LEDGER, CAUSES, BASE = HERE / "ledger.jsonl", HERE / "causes.json", ROOT / "base.json"
TOOL = "python3 go-port/factory/f.py"
# The way findings are read. A base that was read another way is measured again.
READS = 3


# ---------- the list and the ledger

def causes():
    return json.loads(CAUSES.read_text())


def cause_named(name):
    for cause in causes():
        if cause["id"] == name.split(".")[0]:
            return {**cause, "cell": name}
    known = ", ".join(cause["id"] for cause in causes())
    sys.exit(f"factory: no cause '{name}'. The list is frozen: {known}.\n"
             "A finding outside the list is one line under 'Not discussed yet' in go-port/todo.md. It is not work.")


def events():
    if not LEDGER.exists():
        return []
    return [json.loads(line) for line in LEDGER.read_text().splitlines() if line.strip()]


def record(event, cause, **facts):
    entry = {"at": time.strftime("%Y-%m-%d %H:%M:%S"), "event": event, "cause": cause, **facts}
    with LEDGER.open("a") as ledger:
        ledger.write(json.dumps(entry) + "\n")


def of_cause(entry, name):
    return (entry["cause"] or "").split(".")[0] == name


def cells_of(name):
    """The cells of a cause: one for the cause, or one per piece named <cause>.<piece>."""
    return sorted(path.name for path in CELLS.glob("*") if path.is_dir() and path.name.split(".")[0] == name) if CELLS.is_dir() else []


def state_of(name, history):
    """done: its proof passed. parked: set aside. cell: in work. open: nobody works on it."""
    mine = [entry for entry in history if of_cause(entry, name)]
    if any(entry["event"] == "landed" and entry.get("proved") for entry in mine):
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
                hashes[path.relative_to(tree).as_posix()] = hashlib.sha1(path.read_bytes()).hexdigest()
    return hashes


def changes(before, after):
    return sorted(path for path in before.keys() | after.keys() if before.get(path) != after.get(path))


def overlay(source, target, paths):
    """Give target the source's copy of each path; a path the source lacks is deleted."""
    for path in paths:
        if (source / path).exists():
            (target / path).parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(source / path, target / path)
        else:
            (target / path).unlink(missing_ok=True)


@contextmanager
def one_at_a_time():
    ROOT.mkdir(parents=True, exist_ok=True)
    with (ROOT / "lock").open("w") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        yield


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
        elif "FAIL" in line and not STALE.search(line):
            found.add(f"{label}/{check} {tidy(line)}")
    return found


def later_findings(printed, tree):
    """The findings of each Go check that the gate only counted: run the command that the gate names for it."""
    later = [(f"{label}/{header[2]}", LATER.search(header[3])[2]) for label, content in labelled(printed)
             for header in [GATE_LINE.match(content.strip())] if header and LATER.search(header[3])]

    def shown(check_and_command):
        check, command = check_and_command
        done = subprocess.run(shlex.split(command), cwd=tree / CONFIG["gate_dir"], capture_output=True, text=True)
        lines = (done.stdout + done.stderr).splitlines()
        return check, {f"{check} {tidy(line)}" for line in lines if "FAIL" in line and not STALE.search(line) and not CHATTER.search(line)}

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
    sync(REPO, MAIN)
    checkout = snapshot(MAIN)
    base = json.loads(BASE.read_text()) if BASE.exists() else None
    if base is None or base.get("reads") != READS or base["manifest"] != checkout:
        drifted = changes(base["manifest"], checkout) if base else []
        sync(MAIN, GATE)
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


def refusals_before_check(cause, cell, changed):
    """The reasons that refuse a landing before the check runs: guard files, a grown baseline, fewer tests."""
    reasons = [f"guard file changed: {path}" for path in changed
               if any(fnmatch.fnmatch(path, pattern) for pattern in CONFIG["frozen"]) and not opened(path, cause)]
    reasons += [f"baseline grew: {path}" for path in changed
                if path.endswith("-baseline.json") and not opened(path, cause)
                and baseline_grew(read_lines(MAIN / path), read_lines(cell / path))]
    tests = [path for path in changed if TEST_FILE.search(path)]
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
    if not cell.is_dir():
        with one_at_a_time():
            sync(REPO, MAIN)
            sync(MAIN, cell)
            if (GATE / "node_modules").exists():
                subprocess.run(["cp", "-al", GATE / "node_modules", cell / "node_modules"], check=True)
            (CELLS / f"{cause['cell']}.json").write_text(json.dumps(snapshot(cell)))
            record("cell", cause["cell"])
    print(f"cell   {cell}\ncause  {cause['cell']}: {cause['title']}\npoint  {cause['point']}\nproof  {cause['proof']}\n"
          f"Edit only below the cell. Run a command in it: {TOOL} run {cause['cell']} packages/orch-go go test ./internal/...\n"
          f"Land a piece: {TOOL} land {cause['cell']}   (the check decides; a piece that makes nothing worse goes in)")


def run_in_cell(cause, folder, command):
    cell, _ = cell_of(cause)
    os.chdir(cell / folder)
    os.execvp(command[0], command)


def rebase(cause):
    """Take what other causes landed. A file that both sides changed gets the checkout's copy; the cell's copy is saved beside it as <file>.mine."""
    cell, held_file = cell_of(cause)
    with one_at_a_time():
        sync(REPO, MAIN)
        held, checkout, mine = json.loads(held_file.read_text()), snapshot(MAIN), snapshot(cell)
        both = []
        for path in changes(held, checkout):
            if mine.get(path) not in (held.get(path), checkout.get(path)):
                both.append(path)
                shutil.copyfile(cell / path, cell / f"{path}.mine")
            overlay(MAIN, cell, [path])
            held[path] = checkout.get(path)
        held_file.write_text(json.dumps({path: digest for path, digest in held.items() if digest}))
    print(f"rebased {cause['cell']}. " + (f"Both sides changed {len(both)} files. Put your change into each again, from its .mine copy, then delete the copy:\n  " + "\n  ".join(both) if both else "No file needs a hand merge."))


def refuse(cause, reason, details):
    record("refused", cause["cell"], reason=reason, details=details[:40], count=len(details))
    shown = "\n  ".join(details[:40])
    sys.exit(f"REFUSED {cause['cell']}: {reason}\n  {shown}\nNothing went into the checkout. Fix the cell and land again.")


def land(cause):
    cell, held_file = cell_of(cause)
    with one_at_a_time():
        checkout, base = measured_checkout()
        held, mine = json.loads(held_file.read_text()), snapshot(cell)
        changed = changes(held, mine)
        if not changed:
            sys.exit(f"factory: the cell of '{cause['cell']}' holds no change.")
        behind = [path for path in changed if checkout.get(path) != held.get(path)]
        if behind:
            refuse(cause, f"the checkout changed below the cell. Run: {TOOL} rebase {cause['cell']}", behind)
        early = refusals_before_check(cause, cell, changed)
        if early:
            refuse(cause, "the change does what no landing may do", early)
        sync(MAIN, GATE)
        overlay(cell, GATE, changed)
        log = LOGS / f"{cause['cell']}-{time.strftime('%H%M%S')}.txt"
        measure = check(GATE, log)
        found, ran_before = measure["findings"], set(base["ran"])
        # A finding of a check that did not run on the checkout was hidden there, not made by this change.
        worse = sorted(finding for finding in set(found) - set(base["findings"])
                       if finding.split(" ")[0] in ran_before or not finding.startswith("check:"))
        if worse:
            refuse(cause, f"the check finds {len(worse)} new problems (full text: {log})", worse)
        overlay(cell, REPO, changed)
        proved = subprocess.run(["bash", "-c", cause["proof"]], cwd=GATE, capture_output=True).returncode == 0
        landed = {**checkout, **{path: mine.get(path) for path in changed}}
        BASE.write_text(json.dumps({"manifest": {path: digest for path, digest in landed.items() if digest}, "reads": READS, **measure}))
        held_file.write_text(json.dumps(mine))
        fixed = len(set(base["findings"]) - set(found))
        record("landed", cause["cell"], files=changed[:60], file_count=len(changed), fixed=fixed, left=len(found), proved=proved)
    print(f"LANDED {cause['cell']}: {len(changed)} files, {fixed} findings gone, {len(found)} left in the checkout.")
    print(f"DONE: the proof passes. Remove the cell: rm -rf {cell}" if proved else f"The proof does not pass yet: {cause['proof']}")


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
    lines = ["FACTORY go-port/factory: the list is frozen, one cell per cause, `land` is the one way into packages/.",
             checkout_line()]
    for row in rows():
        lines.append(f"  {row['state']:6} {row['id']:18} landed {row['landed']}  refused {row['refused']}  {row['title']}")
    cells = sorted(path.name for path in CELLS.glob("*") if path.is_dir()) if CELLS.is_dir() else []
    lines.append(f"cells: {', '.join(cells) or 'none'}  (below {CELLS})")
    lines += [f"  {entry['at'][5:16]} {entry['event']:8} {entry['cause'] or ''} {entry.get('reason', '')}"[:150] for entry in events()[-5:]]
    lines.append(f"commands: {TOOL} cell|run|rebase|land|park|report. A sub agent is haiku or sonnet. Work is a cause of the list, in its cell.")
    return "\n".join(lines)


def report():
    td = lambda text: f"<td>{html.escape(str(text))}</td>"
    causes_table = "".join(f"<tr class='{row['state']}'>" + "".join(td(row[key]) for key in ("state", "id", "title", "landed", "refused", "last", "proof")) + "</tr>" for row in rows())
    ledger_table = "".join("<tr>" + td(entry["at"]) + td(entry["event"]) + td(entry["cause"] or "") + td(json.dumps({key: entry[key] for key in entry if key not in ("at", "event", "cause")})[:600]) + "</tr>" for entry in reversed(events()[-80:]))
    found = json.loads(BASE.read_text())["findings"] if BASE.exists() else []
    page = f"""<!doctype html><meta charset="utf-8"><title>Factory</title>
<style>body{{font:14px system-ui;margin:24px;background:#111;color:#ddd}}table{{border-collapse:collapse;margin:12px 0 28px}}
td,th{{border:1px solid #333;padding:4px 8px;text-align:left;vertical-align:top}}.done td{{color:#6c6}}.parked td{{color:#888}}.cell td{{color:#fc6}}
pre{{background:#1a1a1a;padding:12px;max-height:420px;overflow:auto}}</style>
<h1>Factory: Go port</h1><p>Written {time.strftime('%Y-%m-%d %H:%M:%S')}. {html.escape(checkout_line())}</p>
<h2>Causes</h2><table><tr><th>State</th><th>Cause</th><th>Title</th><th>Landed</th><th>Refused</th><th>Last</th><th>Proof</th></tr>{causes_table}</table>
<h2>Findings of the check on the checkout ({len(found)})</h2><pre>{html.escape(chr(10).join(found))}</pre>
<h2>Ledger, newest first</h2><table><tr><th>At</th><th>Event</th><th>Cause</th><th>Facts</th></tr>{ledger_table}</table>"""
    (HERE / "report.html").write_text(page)
    print(HERE / "report.html")


# ---------- hooks

FILE_TOOLS = ("Edit", "Write", "MultiEdit", "NotebookEdit")
AGENT_TOOLS = ("Agent", "Task")
OWNED = ("go-port/factory/causes.json", "go-port/factory/ledger.jsonl")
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
            return f"{inside} is not yours to edit. The list is Bryan's; the ledger is written by {TOOL}."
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
        left = open_causes()
        if left:
            names = ", ".join(cause["id"] for cause in left)
            print(json.dumps({"decision": "block", "reason": f"Factory: {len(left)} causes are open: {names}. The next one is '{left[0]['id']}'. "
                              f"If Bryan asked a question, answer it first. Then work the cause in its cell or give it to an agent, and land it. "
                              f"End the turn only when an agent that you wait for holds each cause that can move. Status: {TOOL} status"}))


def main(arguments):
    verbs = {"status": 0, "measure": 0, "report": 0, "hook": 1, "cell": 1, "rebase": 1, "land": 1, "park": 2, "run": 3}
    if not arguments or arguments[0] not in verbs or len(arguments) - 1 < verbs[arguments[0]]:
        sys.exit(__doc__)
    verb, rest = arguments[0], arguments[1:]
    if verb == "status":
        print(status())
    elif verb == "measure":
        with one_at_a_time():
            measured_checkout()
        print(checkout_line())
    elif verb == "report":
        report()
    elif verb == "hook":
        hook(rest[0])
    elif verb == "cell":
        make_cell(cause_named(rest[0]))
    elif verb == "run":
        run_in_cell(cause_named(rest[0]), rest[1], rest[2:])
    elif verb == "rebase":
        rebase(cause_named(rest[0]))
    elif verb == "land":
        land(cause_named(rest[0]))
    elif verb == "park":
        park(cause_named(rest[0]), " ".join(rest[1:]))


if __name__ == "__main__":
    main(sys.argv[1:])
