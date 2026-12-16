package index_test

import (
	"bufio"
	"bytes"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"strings"
	"testing"
)

func reviewFixtures() []index.ReviewItem {
	return []index.ReviewItem{
		{Target: "alpha", Key: "k1", Branch: "orch/alpha", Worktree: "/w/alpha"},
		{Target: "beta", Key: "k2", Branch: "orch/beta", Worktree: "/w/beta"},
	}
}

func TestFindReviewItem(t *testing.T) {
	for _, name := range []string{"beta", "k2", "orch/beta", "/w/beta"} {
		item, err := index.FindReviewItem(reviewFixtures(), name)
		if err != nil || item.Key != "k2" {
			t.Errorf("findReviewItem(%q) = %+v, %v", name, item, err)
		}
	}
	if _, err := index.FindReviewItem(reviewFixtures(), "gamma"); err == nil || !strings.Contains(err.Error(), "No reviewable worktree matches \"gamma\". Run 'orch review list'.") {
		t.Errorf("missing target error = %v", err)
	}
	if _, err := index.FindReviewItem(nil, "alpha"); err == nil {
		t.Error("an empty list matches nothing")
	}
}

func TestQuestion(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("yes\r\nlast"))
	first, err := index.Question(output.New(&bytes.Buffer{}), reader, "")
	if err != nil || first != "yes" {
		t.Errorf("first = %q, %v", first, err)
	}
	last, err := index.Question(output.New(&bytes.Buffer{}), reader, "")
	if err != nil || last != "last" {
		t.Errorf("last = %q, %v", last, err)
	}
	if _, err := index.Question(output.New(&bytes.Buffer{}), reader, ""); err == nil {
		t.Error("a closed input is an error")
	}
}
