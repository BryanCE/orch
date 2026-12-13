package index

import (
	"bufio"
	"strings"
	"testing"
)

func reviewFixtures() []ReviewItem {
	return []ReviewItem{
		{Target: "alpha", Key: "k1", Branch: "orch/alpha", Worktree: "/w/alpha"},
		{Target: "beta", Key: "k2", Branch: "orch/beta", Worktree: "/w/beta"},
	}
}

func TestFindReviewItem(t *testing.T) {
	for _, name := range []string{"beta", "k2", "orch/beta", "/w/beta"} {
		item, err := findReviewItem(reviewFixtures(), name)
		if err != nil || item.Key != "k2" {
			t.Errorf("findReviewItem(%q) = %+v, %v", name, item, err)
		}
	}
	if _, err := findReviewItem(reviewFixtures(), "gamma"); err == nil || !strings.Contains(err.Error(), "No reviewable worktree matches \"gamma\". Run 'orch review list'.") {
		t.Errorf("missing target error = %v", err)
	}
	if _, err := findReviewItem(nil, "alpha"); err == nil {
		t.Error("an empty list matches nothing")
	}
}

func TestQuestion(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("yes\r\nlast"))
	first, err := question(reader, "")
	if err != nil || first != "yes" {
		t.Errorf("first = %q, %v", first, err)
	}
	last, err := question(reader, "")
	if err != nil || last != "last" {
		t.Errorf("last = %q, %v", last, err)
	}
	if _, err := question(reader, ""); err == nil {
		t.Error("a closed input is an error")
	}
}
