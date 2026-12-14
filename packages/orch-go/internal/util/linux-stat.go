package util

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// LinuxStatFields returns the fields after the command name in /proc/<pid>/stat.
func LinuxStatFields(pid int) ([]string, bool) {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return nil, false
	}
	text := string(data)
	end := strings.LastIndex(text, ")")
	if end < 0 {
		return nil, false
	}
	return js.Fields(text[end+1:]), true
}
