package shell_test

import "github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

import "testing"

func TestIsPrintable(t *testing.T) {
	space := " "
	letter := "x"
	astral := "😀"
	multiple := "xy"
	cases := []struct {
		name string
		char *string
		info shell.XKeyInfo
		want bool
	}{
		{name: "missing"},
		{name: "space", char: &space, want: true},
		{name: "letter", char: &letter, want: true},
		{name: "ctrl", char: &letter, info: shell.XKeyInfo{Ctrl: true}},
		{name: "meta", char: &letter, info: shell.XKeyInfo{Meta: true}},
		{name: "astral UTF-16 pair", char: &astral},
		{name: "multiple characters", char: &multiple},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := shell.XIsPrintable(test.char, test.info); got != test.want {
				t.Errorf("isPrintable(%v, %+v) = %v, want %v", test.char, test.info, got, test.want)
			}
		})
	}
}
