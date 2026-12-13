package protocol

import "testing"

func TestParseLane(t *testing.T) {
	for _, text := range []string{"build", "two words", "a", "x-y_z"} {
		lane, ok := ParseLane(text)
		if !ok || string(lane) != text {
			t.Fatalf("ParseLane(%q) = %q, %v", text, lane, ok)
		}
	}
	for _, text := range []string{"", " ", " lead", "trail ", "a\nb", "\tx"} {
		if _, ok := ParseLane(text); ok {
			t.Fatalf("ParseLane(%q) accepted", text)
		}
	}
}
