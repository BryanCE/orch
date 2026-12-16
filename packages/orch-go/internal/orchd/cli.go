package orchd

import (
	"encoding/json"
	"fmt"
)

// cliCatalogue is every orch command and the flags every command accepts, as the TypeScript registry declares them.
type cliCatalogue struct {
	Commands    []CommandSpec `json:"commands"`
	GlobalFlags []FlagSpec    `json:"globalFlags"`
}

// CLI decodes CLIJSON. The constant is generated, so an error is a build defect, and each caller returns it.
func CLI() (cliCatalogue, error) {
	var catalogue cliCatalogue
	if err := json.Unmarshal([]byte(CLIJSON), &catalogue); err != nil {
		return cliCatalogue{}, fmt.Errorf("decode orchd.CLIJSON: %w", err)
	}
	return catalogue, nil
}
