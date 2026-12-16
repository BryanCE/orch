"""Tests of the factory rules. Run: python3 go-port/factory/f_test.py"""
import hashlib
import json
import os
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


class PreGate(unittest.TestCase):
    def landed(self, found):
        """Land a fake cell whose pre-gate finds `found`. Returns the ticket, if one was written, and the recorded events."""
        root = Path(tempfile.mkdtemp())
        held, recorded = root / "held.json", []
        held.write_text(json.dumps({"packages/orch-go/a.go": "old"}))
        with mock.patch.multiple(f, QUEUE=root / "queue", cell_of=lambda cause: (root, held), snapshot=lambda tree: {"packages/orch-go/a.go": "new"},
                                 pre_gate=lambda *ignored: found, record=lambda event, cause, **facts: recorded.append((event, facts)),
                                 await_verdict=lambda cause: (0, "LANDED any")):
            with self.assertRaises(SystemExit) as ended:
                f.land({"cell": "any", "proof": ""})
        if found:
            self.assertIn("NOT IN THE LINE", str(ended.exception.code))
        return (root / "queue" / "any").exists(), recorded

    def test_a_pre_gate_finding_stops_the_ticket(self):
        ticket, recorded = self.landed(f.fast_findings([], [HABITS_ROSE]))
        self.assertFalse(ticket)
        self.assertEqual(recorded[0][0], "prechecked")
        self.assertEqual(recorded[0][1]["count"], 1)

    def test_a_count_that_fell_does_not_stop_the_ticket(self):
        self.assertEqual(self.landed(f.fast_findings([], [FELL_ONLY])), (True, []))

    def test_a_file_that_the_checkout_changed_below_the_cell_is_named_with_the_rebase(self):
        repo = Path(tempfile.mkdtemp())
        (repo / "packages").mkdir()
        (repo / "packages" / "x.ts").write_text("landed by another cause")
        with mock.patch.multiple(f, REPO=repo, base_of=lambda name: repo / "no-base", clean_since=lambda *ignored: None,
                                 tier_findings=lambda *ignored: ["check:dupes FAIL a = b: the same code twice"]):
            found = f.pre_gate({"cell": "any"}, repo, {"packages/x.ts": "the copy the cell started from"}, ["packages/x.ts"])
        self.assertIn("packages/x.ts", found[0])
        self.assertIn("f.py rebase any", found[0])
        self.assertEqual(found[1], "check:dupes FAIL a = b: the same code twice")


class ThreeWay(unittest.TestCase):
    def sides(self, mine, base, theirs):
        root = Path(tempfile.mkdtemp())
        for name, text in (("mine", mine), ("base", base), ("theirs", theirs)):
            (root / name).write_text(text)
        return f.three_way(root / "mine", root / "base", root / "theirs")

    def test_changes_to_different_lines_merge_cleanly(self):
        merged = self.sides("a\nB\nc\nd\ne\n", "a\nb\nc\nd\ne\n", "a\nb\nc\nd\nE\n")
        self.assertEqual(merged, b"a\nB\nc\nd\nE\n")

    def test_changes_to_the_same_line_conflict(self):
        self.assertIsNone(self.sides("a\nB\nc\n", "a\nb\nc\n", "a\nX\nc\n"))

    def test_a_side_that_lacks_the_file_conflicts(self):
        root = Path(tempfile.mkdtemp())
        (root / "mine").write_text("a\n")
        self.assertIsNone(f.three_way(root / "mine", root / "base", root / "theirs"))

    def test_a_clean_merge_does_not_stop_the_pre_gate(self):
        repo = Path(tempfile.mkdtemp())
        for tree, text in (("cell", "a\nB\nc\nd\ne\n"), ("base", "a\nb\nc\nd\ne\n"), ("checkout", "a\nb\nc\nd\nE\n")):
            (repo / tree / "packages").mkdir(parents=True)
            (repo / tree / "packages" / "x.ts").write_text(text)
        held = {"packages/x.ts": f.digest(repo / "base" / "packages" / "x.ts")}
        with mock.patch.multiple(f, REPO=repo / "checkout", base_of=lambda name: repo / "base", clean_since=lambda *ignored: None, tier_findings=lambda *ignored: []):
            self.assertEqual(f.pre_gate({"cell": "any"}, repo / "cell", held, ["packages/x.ts"]), [])


class Runner(unittest.TestCase):
    def line(self):
        root = Path(tempfile.mkdtemp())
        (root / "queue").mkdir()
        (root / "queue" / "any").write_text("")
        return root, mock.patch.multiple(f, ROOT=root, QUEUE=root / "queue", BATCH=root / "batch", outcome=lambda cause: (0, "LANDED any"),
                                         CONFIG={**f.CONFIG, "line_said_s": 0})

    def test_a_landing_runs_the_gate_when_no_one_does(self):
        root, patched = self.line()
        batches = []
        with patched, mock.patch.object(f, "run_batch", lambda: (batches.append(1), (root / "queue" / "any").unlink())):
            self.assertEqual(f.await_verdict({"cell": "any"}), (0, "LANDED any"))
        self.assertEqual(batches, [1])

    def test_a_landing_only_watches_while_another_runs_the_gate(self):
        root, patched = self.line()
        with patched, mock.patch.object(f, "run_batch", lambda: self.fail("a second runner")), f.one_at_a_time() as held:
            self.assertTrue(held)
            threading.Timer(1.2, (root / "queue" / "any").unlink).start()
            with mock.patch("builtins.print") as said:
                self.assertEqual(f.await_verdict({"cell": "any"}), (0, "LANDED any"))
            self.assertIn("0 pieces before yours", said.call_args_list[0].args[0])

    def test_the_gate_never_queues_behind_a_run(self):
        root, patched = self.line()
        with patched, mock.patch.object(f, "run_batch", lambda: self.fail("a second runner")), f.one_at_a_time():
            with mock.patch("builtins.print") as said:
                f.gate()
            self.assertIn("in progress", said.call_args.args[0])


class Budget(unittest.TestCase):
    def test_a_command_waits_while_the_owner_cores_are_taken(self):
        with mock.patch.multiple(f, ROOT=Path(tempfile.mkdtemp()), CONFIG={**f.CONFIG, "owner_cores": 3, "wait_said_s": 60}):
            first = f.take_cores(2)
            second = threading.Thread(target=f.take_cores, args=(2,), daemon=True)
            second.start()
            second.join(0.8)
            self.assertTrue(second.is_alive())
            for core in first:
                os.close(core)
            second.join(3)
            self.assertFalse(second.is_alive())

    def test_a_clean_check_holds_until_a_file_of_the_cell_changes(self):
        root = Path(tempfile.mkdtemp())
        (root / "cell" / "packages" / "orch-go").mkdir(parents=True)
        source = root / "cell" / "packages" / "orch-go" / "a.go"
        source.write_text("package a")
        old = time.time() - 60
        os.utime(source, (old, old))
        os.utime(source.parent, (old, old))
        os.utime(source.parent.parent, (old, old))
        with mock.patch.multiple(f, ROOT=root, fast_check=lambda *ignored: [], record=lambda *ignored, **facts: None):
            cause = {"cell": "any"}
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


class Rebase(unittest.TestCase):
    def rebased(self, mine, base, theirs):
        """Rebase a cell whose file x.go is `mine`, on a checkout where it is `theirs`; the cell took it as `base` (None: a cell with no base copy). Returns the cell."""
        root = Path(tempfile.mkdtemp())
        repo, cell = root / "repo", root / "cells" / "any"
        for tree, text in ((repo, theirs), (cell, mine)):
            (tree / "packages").mkdir(parents=True)
            (tree / "packages" / "x.go").write_text(text)
        held = root / "cells" / "any.json"
        held.write_text(json.dumps({"packages/x.go": hashlib.sha1(base.encode()).hexdigest()}))
        if base is not None and "with_base" in self._testMethodName:
            (root / "bases" / "any" / "packages").mkdir(parents=True)
            (root / "bases" / "any" / "packages" / "x.go").write_text(base)
        with mock.patch.multiple(f, ROOT=root, REPO=repo, MAIN=root / "main", CELLS=root / "cells", cell_of=lambda cause: (cell, held)), \
                mock.patch("builtins.print"):
            f.rebase({"cell": "any"})
        return cell / "packages"

    def test_a_rebase_never_overwrites_an_edit_of_the_owner(self):
        cell = self.rebased("a\nMINE\nc\n", "a\nb\nc\n", "a\nTHEIRS\nc\n")
        self.assertEqual((cell / "x.go").read_text(), "a\nMINE\nc\n")
        self.assertEqual((cell / "x.go.theirs").read_text(), "a\nTHEIRS\nc\n")

    def test_a_rebase_with_base_merges_edits_on_other_lines(self):
        cell = self.rebased("a\nMINE\nc\nd\ne\n", "a\nb\nc\nd\ne\n", "a\nb\nc\nd\nTHEIRS\n")
        self.assertEqual((cell / "x.go").read_text(), "a\nMINE\nc\nd\nTHEIRS\n")

    def test_a_rebase_with_base_takes_the_checkout_copy_of_an_unedited_file(self):
        cell = self.rebased("a\nb\nc\n", "a\nb\nc\n", "a\nTHEIRS\nc\n")
        self.assertEqual((cell / "x.go").read_text(), "a\nTHEIRS\nc\n")

    def test_a_rebase_with_base_keeps_a_conflict_in_the_owner_copy(self):
        cell = self.rebased("a\nMINE\nc\n", "a\nb\nc\n", "a\nTHEIRS\nc\n")
        self.assertEqual((cell / "x.go").read_text(), "a\nMINE\nc\n")
        self.assertTrue((cell / "x.go.theirs").exists())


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
        with mock.patch.object(f, "CELLS", root):
            return f.live_doubt({"id": "optionals"}, history)

    def test_a_work_copy_that_fails_its_check_is_not_counted(self):
        self.assertIn("does not pass its check (600 findings", self.doubt([0, 600], False))

    def test_a_work_copy_edited_after_its_clean_check_is_not_counted(self):
        self.assertEqual(self.doubt([0], True), "work copy changed after its last check")

    def test_a_work_copy_that_passed_and_did_not_change_is_counted(self):
        self.assertIsNone(self.doubt([600, 0], False))
        self.assertEqual(self.doubt([], False), "work copy has no check yet")

    def test_the_row_says_why_its_work_copy_is_not_counted(self):
        row = {"from": 52, "to": 7, "now": 52, "live": 52, "doubt": "work copy changed after its last check"}
        self.assertEqual(f.counts_line(row), "committed: 0 of 45 · 45 to do · work copy changed after its last check")


class Method(unittest.TestCase):
    def cause(self, method, sites=120):
        return {"id": "wide", "cell": "wide", "title": "", "point": "", "proof": "", "measure": None, "from": sites, "to": 0, "method": method}

    def test_a_cause_with_many_sites_names_its_method(self):
        listed = [self.cause(""), self.cause("hand"), self.cause("hand one judgement per site"), self.cause("program bash run.sh"), self.cause("", sites=12)]
        self.assertEqual(f.without_program(listed), [("wide", 120), ("wide", 120)])

    def test_a_cell_for_many_sites_with_no_program_is_refused(self):
        here = Path(tempfile.mkdtemp())
        (here / "sites").mkdir()
        (here / "sites" / "wide.tsv").write_text("files\tdecision\tshape\towner\n")
        with self.assertRaises(SystemExit) as refused, mock.patch.multiple(f, HERE=here, CELLS=here / "cells"):
            f.make_cell(self.cause(""))
        self.assertIn("NO PROGRAM: wide has 120 sites", str(refused.exception))


class Hooks(unittest.TestCase):
    def denied(self, tool, asked, cwd=REPO):
        return f.denial(tool, asked, cwd) is not None

    def test_no_tool_edits_a_gated_file_in_the_checkout(self):
        self.assertTrue(self.denied("Edit", {"file_path": f"{REPO}/packages/orch-go/internal/store/store.go"}))
        self.assertTrue(self.denied("Write", {"file_path": "packages/orch/src/cli.ts"}))
        self.assertTrue(self.denied("Edit", {"file_path": "internal/store/store.go"}, cwd=f"{REPO}/packages/orch-go"))

    def test_a_cell_and_the_job_files_are_free(self):
        self.assertFalse(self.denied("Edit", {"file_path": f"{f.CELLS}/compile/packages/orch-go/internal/store/store.go"}))
        self.assertFalse(self.denied("Edit", {"file_path": f"{REPO}/go-port/todo.md"}))
        self.assertFalse(self.denied("Edit", {"file_path": f"{REPO}/go-port/factory/f.py"}))

    def test_the_ledger_has_one_writer(self):
        self.assertTrue(self.denied("Write", {"file_path": "go-port/factory/ledger.jsonl"}))

    def test_a_new_document_below_the_job_is_banned(self):
        self.assertTrue(self.denied("Write", {"file_path": "go-port/PLAN-not-there.md"}))
        self.assertFalse(self.denied("Write", {"file_path": "go-port/SYSTEM.md"}))
        self.assertFalse(self.denied("Write", {"file_path": "go-port/todo.md"}))

    def test_a_worker_runs_no_whole_check(self):
        for command in ("go test ./...", "go vet ./...", "go run ./tools/habits", "bun check", "bun run check", "golangci-lint run"):
            self.assertTrue(f.HEAVY.search(command), command)
        for command in ("go build ./...", "go test ./internal/store/", "go run ./cmd/apigen", "python3 go-port/factory/f.py check any internal/store"):
            self.assertFalse(f.HEAVY.search(command), command)

    def test_a_cell_per_piece_and_a_cell_with_no_decision_are_banned(self):
        cause = {"id": "no-such-problem", "title": "", "point": "", "proof": ""}
        for cell in ("no-such-problem.piece", "no-such-problem"):
            with self.assertRaises(SystemExit) as refused:
                f.make_cell({**cause, "cell": cell})
            self.assertIn("banned", str(refused.exception))

    def test_a_sub_agent_names_an_allowed_model(self):
        self.assertTrue(self.denied("Agent", {"prompt": "x"}))
        self.assertTrue(self.denied("Agent", {"prompt": "x", "model": "no-such-model"}))
        self.assertTrue(self.denied("Agent", {"prompt": "x", "subagent_type": "fork"}))
        self.assertFalse(self.denied("Agent", {"prompt": "x", "model": "sonnet"}))
        self.assertFalse(self.denied("Task", {"prompt": "x", "model": "haiku"}))
        self.assertTrue(self.denied("Bash", {"command": "orch spawn a b --harness claude --model fable --with t.md"}))
        self.assertFalse(self.denied("Bash", {"command": "orch spawn a b --with t.md"}))

    def test_a_shell_command_does_not_write_the_checkout(self):
        for command in ("sed -i s/a/b/ packages/orch-go/internal/store/store.go",
                        "rm packages/orch-go/internal/store/store.go",
                        "git checkout -- packages/orch-go/internal/store",
                        f"cp /tmp/x.go {REPO}/packages/orch-go/internal/store/x.go",
                        "echo x > packages/orch/src/x.ts",
                        "grep -n foo go.mod && cat a >> ./packages/orch-go/go.mod"):
            self.assertTrue(self.denied("Bash", {"command": command}), command)

    def test_a_shell_command_reads_the_checkout_and_writes_a_cell(self):
        for command in ("grep -rn 'time.Now' packages/orch-go/internal | head -5",
                        "sed -n 1,20p packages/orch-go/go.mod 2>&1",
                        "cp packages/orch-go/go.mod /tmp/go.mod",
                        f"sed -i s/a/b/ {f.CELLS}/compile/packages/orch-go/go.mod",
                        "python3 go-port/factory/f.py run compile packages/orch-go go test ./internal/store/",
                        "git diff HEAD --stat -- packages/orch-go | tail -3 > /tmp/stat.txt"):
            self.assertFalse(self.denied("Bash", {"command": command}), command)
        self.assertFalse(self.denied("Bash", {"command": "ls internal 2>&1"}, cwd=f"{REPO}/packages/orch-go"))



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


if __name__ == "__main__":
    unittest.main()
