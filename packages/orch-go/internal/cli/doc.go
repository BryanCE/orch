package cli

import (
	"io/fs"
	"path"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// HelpDoc is either the doctrine text or the path that should hold it.
type HelpDoc struct {
	Text    *string `json:"text,omitempty"`
	Missing *string `json:"missing,omitempty"`
}

// HelpDocPath returns the path of a top-level command's doctrine.
func HelpDocPath(name string) string { return path.Join("help", name+".md") }

// ReadHelpDoc returns doctrine text or the missing path; it never returns a read error.
func ReadHelpDoc(files fs.FS, name string) HelpDoc {
	file := HelpDocPath(name)
	data, err := fs.ReadFile(files, file)
	if err != nil {
		return HelpDoc{Missing: &file}
	}
	text := js.TrimEnd(string(data))
	return HelpDoc{Text: &text}
}
