package cli

import (
	"io/fs"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// helpDoc is either the doctrine text or the path that should hold it.
type helpDoc struct {
	Text    string `json:"text,omitempty"`
	Missing string `json:"missing,omitempty"`
}

// helpDocPath returns the path of a top-level command's doctrine.
func helpDocPath(name string) string { return filepath.Join("help", name+".md") }

// ReadHelpDoc returns doctrine text or the missing path; it never returns a read error.
func ReadHelpDoc(files fs.FS, name string) helpDoc {
	file := helpDocPath(name)
	data, err := fs.ReadFile(files, filepath.ToSlash(file))
	if err != nil {
		return helpDoc{Missing: file}
	}
	return helpDoc{Text: js.TrimEnd(string(data))}
}
