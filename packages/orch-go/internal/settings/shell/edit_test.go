package shell

import "testing"

func TestIsPrintable(t *testing.T) {
	space := " "
	letter := "x"
	astral := "😀"
	multiple := "xy"
	cases := []struct {
		name string
		char *string
		info keyInfo
		want bool
	}{
		{name: "missing"},
		{name: "space", char: &space, want: true},
		{name: "letter", char: &letter, want: true},
		{name: "ctrl", char: &letter, info: keyInfo{Ctrl: true}},
		{name: "meta", char: &letter, info: keyInfo{Meta: true}},
		{name: "astral UTF-16 pair", char: &astral},
		{name: "multiple characters", char: &multiple},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := isPrintable(test.char, test.info); got != test.want {
				t.Errorf("isPrintable(%v, %+v) = %v, want %v", test.char, test.info, got, test.want)
			}
		})
	}
}
