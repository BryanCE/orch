package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestWorktreeLine(t *testing.T) {
	branch := "orch/a"
	reason := "3 commits"
	cases := []struct {
		worktree orchd.WorktreeCleaned
		want     string
	}{
		{orchd.WorktreeCleaned{Path: "/w", Branch: &branch, Outcome: "removed"}, "Removed orphan worktree /w (orch/a; empty or merged).\n"},
		{orchd.WorktreeCleaned{Path: "/w", Outcome: "kept", Reason: &reason}, "Kept orphan worktree /w (no branch; 3 commits). Re-run with --all to discard it.\n"},
		{orchd.WorktreeCleaned{Path: "/w", Branch: &branch, Outcome: "discarded", Reason: &reason}, "Removed orphan worktree /w (orch/a); discarded 3 commits.\n"},
		{orchd.WorktreeCleaned{Path: "/w", Outcome: "failed"}, "failed to clean worktree /w: \n"},
	}
	for _, c := range cases {
		got, err := worktreeLine(c.worktree)
		if err != nil || got != c.want {
			t.Errorf("worktreeLine(%v) = %q, %v; want %q", c.worktree, got, err, c.want)
		}
	}
	if _, err := worktreeLine(orchd.WorktreeCleaned{Path: "/w", Outcome: "nope"}); err == nil || err.Error() != "unknown worktree outcome nope" {
		t.Errorf("unknown outcome error = %v", err)
	}
}

func TestNothingToReapMessage(t *testing.T) {
	if got := nothingToReapMessage(nil); got != "Nothing to clean - no agent dirs exist.\n" {
		t.Errorf("empty = %q", got)
	}
	one := "Nothing to clean - 1 agent is live: a. --all reaps DEAD agents only; close them first ('orch close --all'), then retry.\n"
	if got := nothingToReapMessage([]string{"a"}); got != one {
		t.Errorf("one = %q", got)
	}
	two := "Nothing to clean - 2 agents are live: a, b. --all reaps DEAD agents only; close them first ('orch close --all'), then retry.\n"
	if got := nothingToReapMessage([]string{"a", "b"}); got != two {
		t.Errorf("two = %q", got)
	}
}

func TestLogFields(t *testing.T) {
	fields := LogFields("a", 1, "b", "x", 3, "skipped")
	if string(fields["a"]) != "1" || string(fields["b"]) != `"x"` || len(fields) != 2 {
		t.Errorf("LogFields = %v", fields)
	}
}

func TestIndentLines(t *testing.T) {
	if got := indentLines([]string{"a", "b"}); got != "  a\n  b" {
		t.Errorf("indentLines = %q", got)
	}
}
