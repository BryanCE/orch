package shared

import (
	"os"
	"path/filepath"
	"strings"
)

// HomeDir returns HOME when set, otherwise the account's home directory.
func HomeDir(getenv func(string) string) string {
	if home := getenv("HOME"); home != "" {
		return home
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// ExpandHome expands a configured path with a leading tilde.
func ExpandHome(getenv func(string) string, configured string) string {
	if configured == "~" {
		return HomeDir(getenv)
	}
	if strings.HasPrefix(configured, "~/") {
		return filepath.Join(HomeDir(getenv), configured[2:])
	}
	return configured
}
