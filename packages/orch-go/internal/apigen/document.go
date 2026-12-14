package apigen

import (
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

func readDocument(path string) (*schema.Value, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	document, err := schema.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return document, nil
}
