"""Tests of the factory rules. Run: python3 go-port/factory/f_test.py"""
import json
import os
import shutil
import subprocess
import threading
import time
import tempfile
import unittest
from unittest import mock
from pathlib import Path

import f

REPO = str(f.REPO)

BROKEN = """$ bun run --parallel --no-exit-on-error check:orch check:web check:go
check:web    | orch-web check: lint | Done in 1.33s
check:orch   | @bryance/orch check: check:layers       | check:layers ok: 654 modules, 4 baseline loads left
check:orch   | @bryance/orch check: lint               | src/types/grants.ts:3:55: error eslint(no-unused-vars): Type 'SignerKind' is imported but never used.
check:orch   | @bryance/orch check: lint               | Exited with code 1
check:go     | orch-go check: check: FAIL  vet           1m11.8s
check:go     | orch-go check: # github.com/BryanCE/orch/packages/orch-go/internal/presence
check:go     | orch-go check: internal/presence/store.go:153:1: missing return
check:go     | orch-go check: check NEXT: make the module compile. Fix the errors above, then run the check again. Nothing else is work.
check:go     | orch-go check: exit status 1
check:orch   | @bryance/orch check: Exited with code 1
check:orch   | Exited with code 1
check:go     | orch-go check: Exited with code 1
check:go     | Exited with code 1
error: script "check" exited with code 1
"""

TESTS_FAIL = """check:go     | orch-go check: check: ok    vet           11.6s
check:go     | orch-go check: check: FAIL  test          40.2s
check:go     | orch-go check: --- FAIL: TestChallengeAndSignedFor (0.02s)
check:go     | orch-go check:     handlers_test.go:44: got 1, want 2
check:go     | orch-go check: FAIL
check:go     | orch-go check: FAIL\tgithub.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers\t0.412s
check:go     | orch-go check: ok  \tgithub.com/BryanCE/orch/packages/orch-go/internal/store\t0.9s
check:go     | orch-go check: check: ok    layers        1.8s
check:go     | orch-go check: check: FAIL  twins         1.9s  later: 3 lines, shown by `go run ./tools/twins`
check:go     | orch-go check: check NEXT: fix test, with its findings above, then run the check again. 1 more checks fail, and each waits for its turn.
check:go     | orch-go check: check FAIL in 1m3s
check:go     | orch-go check: exit status 1
check:go     | Exited with code 1
"""


class Findings(unittest.TestCase):
    def test_a_passing_check_has_no_finding(self):
        self.assertEqual(f.findings("check:web    | orch-web check: tc   | Done in 72.22s\ncheck:web    | Done in 72.32s\n"), set())

    def test_compile_errors_and_lint_errors_are_findings_without_positions(self):
        found = f.findings(BROKEN)
        self.assertIn("check:go/vet internal/presence/store.go: missing return", found)
        self.assertIn("check:orch/lint src/types/grants.ts: error eslint(no-unused-vars): Type 'SignerKind' is imported but never used.", found)
        self.assertFalse(any("layers" in finding for finding in found))

    def test_the_same_error_on_another_line_is_the_same_finding(self):
        self.assertEqual(f.findings(BROKEN), f.findings(BROKEN.replace("store.go:153:1", "store.go:160:9").replace("1m11.8s", "58.1s")))

    def test_a_failed_test_is_named_with_its_package(self):
        found = f.findings(TESTS_FAIL)
        self.assertIn("check:go/test github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers.TestChallengeAndSignedFor", found)
        self.assertEqual(sum("check:go/twins #" in finding for finding in found), 3)

    def test_one_more_failed_test_is_a_new_finding(self):
        more = TESTS_FAIL.replace("check:go     | orch-go check: FAIL\n", "check:go     | orch-go check: --- FAIL: TestOther (0.01s)\ncheck:go     | orch-go check: FAIL\n")
        self.assertEqual(len(f.findings(more) - f.findings(TESTS_FAIL)), 1)


class LandingRules(unittest.TestCase):
    def test_a_baseline_only_goes_down(self):
        held = ["internal/store any 160", "internal/acp any 2", "types.Peer"]
        self.assertFalse(f.baseline_grew(held, ["internal/store any 12", "types.Peer"]))
        self.assertTrue(f.baseline_grew(held, held + ["internal/agent any 1"]))
        self.assertTrue(f.baseline_grew(held, ["internal/store any 161"]))
        self.assertTrue(f.baseline_grew(held, held + ["types.Other"]))


HABITS_ROSE = """check:habits FAIL internal/store string-id 162: above the baseline. Never raise the baseline.
check:habits FIX string-id with "named ids": a named type per id
check:habits FAIL internal/acp any 2: the count fell; run go run ./tools/habits -prune
"""
FELL_ONLY = "check:typed FAIL internal/store exported 4: the count fell; run go run ./tools/typed -prune\n"
DUPES = """check:dupes FAIL a = b: the same code twice
check:dupes FIX dupes with "one owner": extract it
check:dupes FAIL 1 new findings, 0 stale baseline lines. A baseline never gains a line.
"""
VET = """# github.com/BryanCE/orch/packages/orch-go/internal/store
vet: internal/store/x.go:3:2: undefined: y
"""


class FastCheck(unittest.TestCase):
    def test_a_count_that_rose_is_a_finding_with_its_fix_line(self):
        self.assertEqual(f.guard_findings(HABITS_ROSE), [
            "check:habits FAIL internal/store string-id 162: above the baseline. Never raise the baseline.",
            'check:habits FIX string-id with "named ids": a named type per id'])

    def test_a_count_that_fell_is_no_finding(self):
        self.assertEqual(f.guard_findings(FELL_ONLY), [])
        self.assertEqual(f.fast_findings([], [FELL_ONLY]), [])

    def test_the_findings_of_each_guard_and_compile_come_back_together(self):
        found = f.fast_findings([(1, VET), (0, "")], [HABITS_ROSE, FELL_ONLY, DUPES, "check:parity ok: 3 rows"])
        self.assertEqual(found[0], "internal/store/x.go:3:2: undefined: y")
        self.assertIn("check:dupes FAIL a = b: the same code twice", found)
        self.assertIn("check:habits FAIL internal/store string-id 162: above the baseline. Never raise the baseline.", found)
        self.assertEqual(f.counted_findings(found), 3)

    def test_the_same_compile_error_from_build_and_vet_is_one_finding(self):
        build = "# github.com/x/store\ninternal/store/x.go:3:2: undefined: y\n"
        self.assertEqual(f.fast_findings([(1, build), (1, VET)], []), ["internal/store/x.go:3:2: undefined: y"])

    def test_the_page_says_committed_waiting_and_to_do(self):
        row = {"from": 52, "to": 7, "now": 52, "live": 17}
        self.assertEqual(f.counts_line(row), "committed: 0 of 45 · fixed by the owner, not committed yet: 35 · 10 to do")
        self.assertEqual(f.counts_line({**row, "now": 17}), "committed: 35 of 45 · 10 to do")

    def test_a_cause_that_opens_a_test_file_may_delete_it(self):
        changed = ["packages/orch-go/internal/apigen/unions_test.go", "packages/orch-go/internal/store/rows_test.go", "packages/orch-go/internal/store/rows.go"]
        cause = {"opens": ["packages/orch-go/internal/apigen/*_test.go"]}
        self.assertEqual(f.held_tests(changed, cause), ["packages/orch-go/internal/store/rows_test.go"])
        self.assertEqual(f.held_tests(changed, {}), changed[:2])

    def test_an_owner_command_is_narrow(self):
        env = f.owner_env()
        self.assertTrue(env["GOFLAGS"].endswith(f"-p={f.CONFIG['run_width']}"))
        self.assertEqual(env["GOMAXPROCS"], str(f.CONFIG["run_width"]))


TODO = """subject: one

### cause: one
title: First
covers: -
point: the point
proof: true

### cause: two
title: Second
covers: -
point: the point
proof: true
"""
PASSES = {"findings": [], "ran": []}


class Checkout(unittest.TestCase):
    """The factory on a git repository below the temp dir that stands for the checkout: `one` is the subject, `two` is a second cause."""

    def setUp(self):
        root = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, root, True)
        self.repo, here = root / "repo", root / "here"
        module = self.repo / "packages" / "orch-go"
        module.mkdir(parents=True)
        (here / "sites").mkdir(parents=True)
        for name in ("one", "two"):
            (here / "sites" / f"{name}.tsv").write_text("file\tsite\tdecision\towner\npackages/orch-go/a.go\tsite\tdecision\tfirst\n")
        (here / "todo.md").write_text(TODO)
        (module / "a.go").write_text("package a\n\nvar first = 1\n")
        (module / "a_test.go").write_text("package a\n\nfunc TestOne(t *testing.T) {}\n\nfunc TestTwo(t *testing.T) {}\n")
        (module / "habits-baseline.json").write_text(json.dumps(["internal/a any 3"]))
        (self.repo / ".gitignore").write_text("state/\nworktrees/\n")
        who = {f"GIT_{role}_{part}": value for role in ("AUTHOR", "COMMITTER") for part, value in (("NAME", "factory test"), ("EMAIL", "factory@test"))}
        patches = (mock.patch.dict(os.environ, who),
                   mock.patch.multiple(f, REPO=self.repo, HERE=here, DOC=here / "todo.md", STATE=self.repo / "state", LOGS=self.repo / "state" / "logs",
                                       BASE=self.repo / "state" / "checkout.json", WORKTREES=self.repo / "worktrees", LEDGER=self.repo / "ledger.jsonl",
                                       PAGE=self.repo / "report.html", CONFIG={**f.CONFIG, "install": ["true"]}, RECORDED=[],
                                       check=lambda tree, log: PASSES, run_prunes=lambda tree: None),
                   mock.patch("builtins.print"))
        for patch in patches:
            patch.start()
            self.addCleanup(patch.stop)
        self.git("init", "-q", "-b", "main")
        self.commit("start")

    def git(self, *arguments, tree=None):
        return subprocess.run(["git", "-C", str(tree or self.repo), *arguments], capture_output=True, text=True, check=True).stdout.strip()

    def commit(self, title):
        self.git("add", "-A")
        self.git("commit", "-q", "-m", title)

    def cause(self, name):
        return f.cause_named(name)

    def last(self, event):
        return [entry for entry in f.events() if entry["event"] == event][-1]


class Change(Checkout):
    def test_the_change_of_the_checkout_is_each_gated_file_that_git_names(self):
        module = self.repo / "packages" / "orch-go"
        (module / "a.go").write_text("package a\n\nvar first = 2\n")
        (module / "b.go").write_text("package a\n")
        (module / "a_test.go").unlink()
        (self.repo / "notes.md").write_text("outside the gated folders")
        self.assertEqual(f.changed_files(self.repo), ["packages/orch-go/a.go", "packages/orch-go/a_test.go", "packages/orch-go/b.go"])

    def test_fewer_tests_than_the_commit_holds_refuse(self):
        path = "packages/orch-go/a_test.go"
        (self.repo / path).write_text("package a\n\nfunc TestOne(t *testing.T) {}\n")
        self.assertIn("fewer tests: 2 before, 1 after", f.refusals_before_check(self.cause("one"), self.repo, [path], "HEAD")[0])

    def test_a_baseline_above_the_one_of_the_commit_refuses(self):
        path = "packages/orch-go/habits-baseline.json"
        (self.repo / path).write_text(json.dumps(["internal/a any 4"]))
        self.assertEqual(f.refusals_before_check(self.cause("one"), self.repo, [path], "HEAD"), [f"baseline grew: {path}"])
        (self.repo / path).write_text(json.dumps(["internal/a any 2"]))
        self.assertEqual(f.refusals_before_check(self.cause("one"), self.repo, [path], "HEAD"), [])


class Gate(Checkout):
    def test_the_subject_has_the_checkout_and_a_second_cause_has_none_before_its_worktree(self):
        self.assertEqual(f.place_of("one"), self.repo)
        self.assertIsNone(f.place_of("two"))
        with self.assertRaises(SystemExit) as refused:
            f.place(self.cause("two"))
        self.assertIn("f.py cell two", str(refused.exception))

    def test_a_round_that_passes_the_full_check_is_one_commit(self):
        (self.repo / "packages" / "orch-go" / "a.go").write_text("package a\n\nvar first = 2\n")
        f.gate(self.cause("one"), self.repo)
        self.assertEqual(self.git("log", "-1", "--format=%s"), "Go port: one lands")
        self.assertEqual(self.git("status", "--porcelain", "--", "packages"), "")
        self.assertEqual(self.last("landed")["files"], ["packages/orch-go/a.go"])
        self.assertTrue(self.last("committed")["commit"])
        self.assertEqual(f.outcome(self.cause("one"))[0], 0)

    def test_a_refused_round_commits_nothing_and_keeps_its_baselines(self):
        baseline = self.repo / "packages" / "orch-go" / "habits-baseline.json"
        (self.repo / "packages" / "orch-go" / "a.go").write_text("package a\n\nvar first = 2\n")
        with mock.patch.multiple(f, check=lambda tree, log: {"findings": ["check:go/vet a.go: undefined: y"], "ran": []},
                                 run_prunes=lambda tree: baseline.write_text(json.dumps(["internal/a any 1"]))):
            f.gate(self.cause("one"), self.repo)
        self.assertEqual(self.git("log", "-1", "--format=%s"), "start")
        self.assertEqual(json.loads(baseline.read_text()), ["internal/a any 3"])
        code, verdict = f.outcome(self.cause("one"))
        self.assertEqual(code, 1)
        self.assertIn("check:go/vet a.go: undefined: y", verdict)

    def test_a_second_cause_works_in_a_worktree_and_lands_by_a_merge(self):
        f.make_cell(self.cause("two"))
        tree = f.place_of("two")
        self.assertEqual(tree, self.repo / "worktrees" / "factory-two")
        self.assertEqual(self.git("branch", "--show-current", tree=tree), "factory/two")
        (tree / "packages" / "orch-go" / "a.go").write_text("package a\n\nvar first = 2\n")
        (self.repo / "packages" / "orch-go" / "b.go").write_text("package a // the subject's edit, not committed\n")
        f.gate(self.cause("two"), tree)
        self.assertEqual(self.git("show", "HEAD:packages/orch-go/a.go"), "package a\n\nvar first = 2")
        self.assertIn("Go port: two round", self.git("log", "--format=%s"))
        self.assertNotIn("packages/orch-go/b.go", self.git("ls-files"))
        self.assertTrue((self.repo / "packages" / "orch-go" / "b.go").exists())
        self.assertFalse(tree.exists())
        self.assertEqual(self.git("branch", "--list", "factory/two"), "")

    def test_a_worktree_behind_the_checkout_is_refused_until_its_owner_merges_the_conflict(self):
        f.make_cell(self.cause("two"))
        tree, path = f.place_of("two"), "packages/orch-go/a.go"
        (tree / path).write_text("package a\n\nvar first = 2\n")
        (self.repo / path).write_text("package a\n\nvar first = 3\n")
        self.commit("the subject lands")
        f.gate(self.cause("two"), tree)
        self.assertIn("f.py rebase two", self.last("refused")["reason"])
        self.assertEqual(self.last("refused")["details"], [path])
        self.assertFalse(f.rebase_stopped(tree))
        with self.assertRaises(SystemExit) as stopped:
            f.rebase(self.cause("two"))
        self.assertIn(path, str(stopped.exception))
        with self.assertRaises(SystemExit) as marked:
            f.rebase(self.cause("two"))
        self.assertIn("delete the markers", str(marked.exception))
        (tree / path).write_text("package a\n\nvar first = 5\n")
        f.rebase(self.cause("two"))
        self.assertFalse(f.rebase_stopped(tree))
        f.gate(self.cause("two"), tree)
        self.assertEqual(self.git("show", f"HEAD:{path}"), "package a\n\nvar first = 5")


class PreGate(unittest.TestCase):
    def landed(self, found):
        """Land a cause whose pre-gate finds `found`. Returns how many times the gate ran, the recorded events and the exit."""
        state, recorded, gated = Path(tempfile.mkdtemp()), [], []
        with mock.patch.multiple(f, STATE=state, place=lambda cause: state, changed_files=lambda tree: ["packages/orch-go/a.go"],
                                 pre_gate=lambda *ignored: found, record=lambda event, cause, **facts: recorded.append((event, facts)),
                                 gate=lambda cause, tree: gated.append(cause["id"]), outcome=lambda cause: (0, "LANDED any")), mock.patch("builtins.print"):
            with self.assertRaises(SystemExit) as ended:
                f.land({"id": "any"})
        return len(gated), recorded, ended.exception.code

    def test_a_pre_gate_finding_stops_the_landing_before_the_gate(self):
        gated, recorded, code = self.landed(f.fast_findings([], [HABITS_ROSE]))
        self.assertEqual(gated, 0)
        self.assertIn("NOT AT THE GATE", str(code))
        self.assertEqual(recorded[0][0], "prechecked")
        self.assertEqual(recorded[0][1]["count"], 1)

    def test_a_count_that_fell_goes_to_the_gate(self):
        self.assertEqual(self.landed(f.fast_findings([], [FELL_ONLY])), (1, [], 0))


class Budget(unittest.TestCase):
    def test_a_command_waits_while_the_owner_cores_are_taken(self):
        with mock.patch.multiple(f, STATE=Path(tempfile.mkdtemp()), CONFIG={**f.CONFIG, "owner_cores": 3, "wait_said_s": 60}):
            first = f.take_cores(2)
            second = threading.Thread(target=f.take_cores, args=(2,), daemon=True)
            second.start()
            second.join(0.8)
            self.assertTrue(second.is_alive())
            for core in first:
                os.close(core)
            second.join(3)
            self.assertFalse(second.is_alive())

    def test_a_clean_check_holds_until_a_file_of_the_place_changes(self):
        root = Path(tempfile.mkdtemp())
        (root / "cell" / "packages" / "orch-go").mkdir(parents=True)
        source = root / "cell" / "packages" / "orch-go" / "a.go"
        source.write_text("package a")
        old = time.time() - 60
        os.utime(source, (old, old))
        os.utime(source.parent, (old, old))
        os.utime(source.parent.parent, (old, old))
        with mock.patch.multiple(f, STATE=root, fast_check=lambda *ignored: [], record=lambda *ignored, **facts: None):
            cause = {"id": "any"}
            self.assertIsNone(f.clean_since(cause, root / "cell", ["."], "quick"))
            f.tier_findings(cause, root / "cell", ["."], "quick")
            self.assertIsNotNone(f.clean_since(cause, root / "cell", ["."], "quick"))
            self.assertIsNone(f.clean_since(cause, root / "cell", ["."], "full"))
            self.assertIsNone(f.clean_since(cause, root / "cell", ["internal/other"], "quick"))
            source.write_text("package a // edited")
            self.assertIsNone(f.clean_since(cause, root / "cell", ["."], "quick"))


class Covers(unittest.TestCase):
    def test_a_baseline_count_that_no_cause_covers_is_named(self):
        folder = Path(tempfile.mkdtemp())
        (folder / "habits-baseline.json").write_text(json.dumps(["internal/a any 3", "internal/b any 2", "internal/a panic 1"]))
        (folder / "lint-baseline.json").write_text(json.dumps(["internal/a errcheck 4", "internal/a cyclop 2"]))
        (folder / "twins-baseline.json").write_text(json.dumps(["a ~ b", "c ~ d"]))
        (folder / "exported-baseline.json").write_text(json.dumps(["internal/a 5"]))
        (folder / "dupes-baseline.json").write_text("[]")
        counts = f.baseline_counts(folder)
        self.assertEqual(counts, {"habits:any": 5, "habits:panic": 1, "lint:errcheck": 4, "lint:cyclop": 2, "twins": 2, "exported": 5})
        listed = [{"covers": ["habits:any", "habits:panic"]}, {"covers": ["lint:cyclop", "exported"]}, {"covers": []}]
        self.assertEqual(f.uncovered(counts, listed), [("lint:errcheck", 4), ("twins", 2)])


class HonestCount(unittest.TestCase):
    def doubt(self, checks, edited_after):
        root = Path(tempfile.mkdtemp())
        source = root / "optionals" / "packages" / "a.go"
        source.parent.mkdir(parents=True)
        source.write_text("package a")
        old = time.time() - 600
        for touched in (source, source.parent, source.parent.parent):
            os.utime(touched, (old, old))
        if edited_after:
            source.write_text("package a // edited")
        history = [{"event": "checked", "cause": "optionals", "count": count, "at": time.strftime("%Y-%m-%d %H:%M:%S", time.localtime(time.time() - 300))}
                   for count in checks]
        with mock.patch.object(f, "place_of", lambda name: root / name):
            return f.live_doubt({"id": "optionals"}, history)

    def test_a_work_copy_that_fails_its_check_is_not_counted(self):
        self.assertIn("does not pass its check (600 findings", self.doubt([0, 600], False))

    def test_a_work_copy_edited_after_its_clean_check_is_not_counted(self):
        self.assertEqual(self.doubt([0], True), "work copy changed after its last check")

    def test_a_work_copy_that_passed_and_did_not_change_is_counted(self):
        self.assertIsNone(self.doubt([600, 0], False))
        self.assertEqual(self.doubt([], False), "work copy has no check yet")

    def test_a_check_of_an_earlier_place_of_work_is_not_this_one(self):
        earlier = {"event": "checked", "cause": "optionals", "count": 10, "at": "2026-12-15 16:03:03"}
        with mock.patch.object(f, "place_of", lambda name: Path(tempfile.mkdtemp())):
            self.assertEqual(f.live_doubt({"id": "optionals"}, [earlier, {"event": "cell", "cause": "optionals"}]), "work copy has no check yet")

    def test_the_row_says_why_its_work_copy_is_not_counted(self):
        row = {"from": 52, "to": 7, "now": 52, "live": 52, "doubt": "work copy changed after its last check"}
        self.assertEqual(f.counts_line(row), "committed: 0 of 45 · 45 to do · work copy changed after its last check")


class Method(unittest.TestCase):
    def cause(self, method, sites=120):
        return {"id": "wide", "title": "", "point": "", "proof": "", "measure": None, "from": sites, "to": 0, "method": method}

    def test_a_cause_with_many_sites_names_its_method(self):
        listed = [self.cause(""), self.cause("hand"), self.cause("hand one judgement per site"), self.cause("program bash run.sh"), self.cause("", sites=12)]
        self.assertEqual(f.without_program(listed), [("wide", 120), ("wide", 120)])

    def test_work_on_many_sites_with_no_program_does_not_start(self):
        here = Path(tempfile.mkdtemp())
        (here / "sites").mkdir()
        with mock.patch.multiple(f, HERE=here, place_of=lambda name: None):
            with self.assertRaises(SystemExit) as undecided:
                f.make_cell(self.cause("program bash run.sh"))
            self.assertIn("banned: work with no decided fix", str(undecided.exception))
            (here / "sites" / "wide.tsv").write_text("files\tdecision\tshape\towner\n")
            with self.assertRaises(SystemExit) as refused:
                f.make_cell(self.cause(""))
        self.assertIn("NO PROGRAM: wide has 120 sites", str(refused.exception))


class Hooks(unittest.TestCase):
    def denied(self, tool, asked, cwd=REPO):
        return f.denial(tool, asked, cwd) is not None

    def test_the_checkout_a_worktree_and_the_job_files_are_free(self):
        self.assertFalse(self.denied("Edit", {"file_path": f"{REPO}/packages/orch-go/internal/store/store.go"}))
        self.assertFalse(self.denied("Edit", {"file_path": "internal/store/store.go"}, cwd=f"{REPO}/packages/orch-go"))
        self.assertFalse(self.denied("Edit", {"file_path": f"{f.worktree_of('compile')}/packages/orch-go/internal/store/store.go"}))
        self.assertFalse(self.denied("Edit", {"file_path": f"{REPO}/go-port/todo.md"}))
        self.assertFalse(self.denied("Edit", {"file_path": f"{REPO}/go-port/factory/f.py"}))
        self.assertFalse(self.denied("Bash", {"command": "sed -i s/a/b/ packages/orch-go/internal/store/store.go"}))

    def test_the_ledger_and_the_page_have_one_writer(self):
        self.assertTrue(self.denied("Write", {"file_path": "go-port/factory/ledger.jsonl"}))
        self.assertTrue(self.denied("Edit", {"file_path": f"{REPO}/go-port/factory/report.html"}))

    def test_a_new_document_below_the_job_is_banned(self):
        self.assertTrue(self.denied("Write", {"file_path": "go-port/PLAN-not-there.md"}))
        self.assertFalse(self.denied("Write", {"file_path": "go-port/SYSTEM.md"}))
        self.assertFalse(self.denied("Write", {"file_path": "go-port/todo.md"}))

    def test_a_worker_runs_no_whole_check(self):
        for command in ("go test ./...", "go vet ./...", "go run ./tools/habits", "bun check", "bun run check", "golangci-lint run"):
            self.assertTrue(f.HEAVY.search(command), command)
        for command in ("go build ./...", "go test ./internal/store/", "go run ./cmd/apigen", "python3 go-port/factory/f.py check any internal/store"):
            self.assertFalse(f.HEAVY.search(command), command)

    def test_a_piece_is_no_cause(self):
        with self.assertRaises(SystemExit) as refused:
            f.cause_named("any.u3")
        self.assertIn("no cause 'any.u3'", str(refused.exception))

    def test_a_sub_agent_names_an_allowed_model(self):
        self.assertTrue(self.denied("Agent", {"prompt": "x"}))
        self.assertTrue(self.denied("Agent", {"prompt": "x", "model": "no-such-model"}))
        self.assertTrue(self.denied("Agent", {"prompt": "x", "subagent_type": "fork"}))
        self.assertFalse(self.denied("Agent", {"prompt": "x", "model": "sonnet"}))
        self.assertFalse(self.denied("Task", {"prompt": "x", "model": "haiku"}))
        self.assertTrue(self.denied("Bash", {"command": "orch spawn a b --harness claude --model fable --with t.md"}))
        self.assertFalse(self.denied("Bash", {"command": "orch spawn a b --with t.md"}))


class LivePage(unittest.TestCase):
    def test_a_cycle_that_raises_does_not_end_the_loop(self):
        said, turns = [], iter([True, True, True, False])

        def broken():
            raise OSError("baseline replaced")

        f.keep_live(broken, lambda: next(turns), 0.05, said.append)
        self.assertEqual(sum("page not written this cycle" in line for line in said), 3)

    def test_a_half_written_last_ledger_line_is_skipped(self):
        held = f.LEDGER
        try:
            f.LEDGER = Path(tempfile.mkdtemp()) / "ledger.jsonl"
            f.LEDGER.write_text('{"at": "x", "event": "cell", "cause": "a"}\n{"at": "x", "ev')
            self.assertEqual([entry["event"] for entry in f.events()], ["cell"])
        finally:
            f.LEDGER = held

    def test_the_page_has_a_file_url_for_a_browser_on_the_windows_side(self):
        self.assertEqual(f.file_url("\\\\wsl.localhost\\Ubuntu-26.04\\home\\b\\orch\\report.html"), "file://wsl.localhost/Ubuntu-26.04/home/b/orch/report.html")
        self.assertEqual(f.file_url("C:\\Users\\b c\\report.html"), "file:///C:/Users/b%20c/report.html")


if __name__ == "__main__":
    unittest.main()
