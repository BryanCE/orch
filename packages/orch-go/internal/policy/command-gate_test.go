package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"slices"
	"testing"
)

func TestMatchedPatternsMatchesCommandWordsNotText(t *testing.T) {
	gated := []string{"bun test", "bunx tsc"}
	cases := []struct {
		command string
		want    []string
	}{
		{`echo "remember to run bun test"`, nil},
		{`grep -r "bunx tsc" docs/`, nil},
		{"cat > s.sh <<'EOF'\nbun test\nEOF\n", nil},
		{"bun test && x", []string{"bun test"}},
		{"true | bun test", []string{"bun test"}},
		{"echo $(bun test)", []string{"bun test"}},
		{`echo "x $(bun test)"`, []string{"bun test"}},
		{"echo `bun test`", []string{"bun test"}},
		{`bash -c "bun test"`, []string{"bun test"}},
		{"sh -c 'cd a && bun test'", []string{"bun test"}},
		{`cmd /c "bun test"`, []string{"bun test"}},
		{"wsl -e bun test", []string{"bun test"}},
		{"sudo -u x env FOO=1 timeout 60 bun test", []string{"bun test"}},
		{"sudo env FOO=1 bun test", []string{"bun test"}},
		{"FOO=1 bun test", []string{"bun test"}},
		{"env bun test packages/orch/test/a.test.ts", []string{"bun test"}},
		{"nice -n 10 bun test", []string{"bun test"}},
		{"timeout 60 bun  test", []string{"bun test"}},
		{"if bun test; then echo ok; fi", []string{"bun test"}},
		{"find . -name x | xargs -n 1 bun test", []string{"bun test"}},
		{"bun test packages/orch/test/a.test.ts", []string{"bun test"}},
		{"bun testing", nil},
		{"echo bun test", nil},
		{`echo 'bash -c "bun test"'`, nil},
		{`git commit -m "bun test passes"`, nil},
		{"bunx tsc", []string{"bunx tsc"}},
		{"bunx tsc --noEmit", []string{"bunx tsc"}},
		{"bun test 2>&1 | tail -20", []string{"bun test"}},
		{"# bun test", nil},
	}
	for _, tc := range cases {
		got := policy.MatchedPatterns(tc.command, gated)
		if !slices.Equal(got, tc.want) {
			t.Errorf("MatchedPatterns(%q) = %q, want %q", tc.command, got, tc.want)
		}
	}
}

func TestMatchedPatternsKeepsPatternsOnPrefixes(t *testing.T) {
	patterns := []string{"bun test", "git push"}
	cases := []struct {
		command string
		want    []string
	}{
		{"bun test src", []string{"bun test"}},
		{"cd app && bun test", []string{"bun test"}},
		{"timeout 60 bun  test", []string{"bun test"}},
		{"bun test; git push origin", []string{"bun test", "git push"}},
		{"xbun test", nil},
		{"echo git pushed", nil},
		{"/usr/bin/bun test src", []string{"bun test"}},
		{`C:\tools\bun test`, []string{"bun test"}},
		{`powershell.exe -Command "cd x; bun test a.ts"`, []string{"bun test"}},
	}
	for _, tc := range cases {
		got := policy.MatchedPatterns(tc.command, patterns)
		if !slices.Equal(got, tc.want) {
			t.Errorf("MatchedPatterns(%q) = %q, want %q", tc.command, got, tc.want)
		}
	}
}
