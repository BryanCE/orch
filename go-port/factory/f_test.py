"""Tests of the factory rules. Run: python3 go-port/factory/f_test.py"""
import tempfile
import unittest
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
        for command in ("go build ./...", "go test ./internal/store/", "go run ./cmd/apigen"):
            self.assertFalse(f.HEAVY.search(command), command)

    def test_a_cell_per_piece_and_a_cell_with_no_decision_are_banned(self):
        cause = {"id": "no-such-problem", "title": "", "point": "", "proof": ""}
        for cell in ("no-such-problem.piece", "no-such-problem"):
            with self.assertRaises(SystemExit) as refused:
                f.make_cell({**cause, "cell": cell})
            self.assertIn("banned", str(refused.exception))

    def test_a_sub_agent_names_an_allowed_model(self):
        self.assertTrue(self.denied("Agent", {"prompt": "x"}))
        self.assertTrue(self.denied("Agent", {"prompt": "x", "model": "fable"}))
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
