package commands

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ContextReference resolves and classifies the path named by --with.
func ContextReference(source string) (types.ContextReference, error) {
	path, err := filepath.Abs(source)
	if err != nil {
		return types.ContextReference{}, fmt.Errorf("--with %s: %w", source, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return types.ContextReference{}, fmt.Errorf("--with %s: %s", source, nodeError(err))
	}
	kind := types.ContextReferenceFile
	if info.IsDir() {
		kind = types.ContextReferenceDirectory
	}
	return types.ContextReference{Path: path, Kind: kind}, nil
}

// ReadPromptFile reads task text from a file or stdin and refuses empty content.
func ReadPromptFile(source string) (string, error) {
	label := source
	var body []byte
	var err error
	if source == "-" {
		label = "stdin"
		body, err = io.ReadAll(os.Stdin)
	} else {
		body, err = os.ReadFile(source)
	}
	if err != nil {
		return "", fmt.Errorf("Could not read the prompt from %s: %s", label, nodeError(err))
	}
	task := js.Trim(string(body))
	if task == "" {
		return "", errors.New(label + " is empty; a task needs a prompt.")
	}
	return task, nil
}

func nodeError(err error) string {
	var pathError *os.PathError
	if errors.As(err, &pathError) {
		op := pathError.Op
		if strings.HasPrefix(op, "GetFileAttributesEx") {
			op = "stat"
		}
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Sprintf("ENOENT: no such file or directory, %s '%s'", op, pathError.Path)
		}
		if errors.Is(err, os.ErrPermission) {
			return fmt.Sprintf("EACCES: permission denied, %s '%s'", op, pathError.Path)
		}
	}
	return err.Error()
}
