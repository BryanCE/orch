package fileschema_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/fileschema"
	"testing"
)

func TestIsHTTPURL(t *testing.T) {
	for value, want := range map[string]bool{
		"https://example.com/hook":   true,
		"http://localhost:8080":      true,
		"HTTP://EXAMPLE.COM":         true,
		"  https://example.com  ":    true,
		"http:example.com/hook":      true,
		"ftp://example.com":          false,
		"example.com":                false,
		"":                           false,
		"http://":                    false,
		"https://exa mple.com":       false,
		"file:///etc/passwd":         false,
		"mailto:someone@example.com": false,
	} {
		if got := fileschema.IsHTTPURL(value); got != want {
			t.Errorf("isHTTPURL(%q) = %v, want %v", value, got, want)
		}
	}
}

func TestIsRelativePath(t *testing.T) {
	cases := []struct {
		value   string
		windows bool
		want    bool
	}{
		{".orch/settings.json", false, true},
		{"settings.json", false, true},
		{"/etc/settings.json", false, false},
		{"a/../b", false, false},
		{"a\\..\\b", false, false},
		{"..", false, false},
		{"a..b/c", false, true},
		{"C:\\settings.json", false, true},
		{"C:\\settings.json", true, false},
		{"c:/settings.json", true, false},
		{"C:settings.json", true, true},
		{"\\settings.json", true, false},
		{"/settings.json", true, false},
		{"", false, true},
	}
	for _, each := range cases {
		if got := fileschema.IsRelativePath(each.value, each.windows); got != each.want {
			t.Errorf("isRelativePath(%q, windows=%v) = %v, want %v", each.value, each.windows, got, each.want)
		}
	}
}
