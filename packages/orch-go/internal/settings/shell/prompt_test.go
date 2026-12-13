package shell

import "testing"

func TestPromptCount(t *testing.T) {
	cases := []struct {
		count int
		want  string
	}{
		{count: 0, want: "0 entries"},
		{count: 1, want: "1 entry"},
		{count: 2, want: "2 entries"},
	}
	for _, test := range cases {
		if got := promptCount(test.count); got != test.want {
			t.Errorf("promptCount(%d) = %q, want %q", test.count, got, test.want)
		}
	}
}
