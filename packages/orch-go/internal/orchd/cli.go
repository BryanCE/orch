package orchd

import (
	"encoding/json"
	"sync"
)

// CLICatalogue is every orch command and the flags every command accepts, as the TypeScript registry declares them.
type CLICatalogue struct {
	Commands    []CommandSpec `json:"commands"`
	GlobalFlags []FlagSpec    `json:"globalFlags"`
}

// CLI decodes CLIJSON once. The constant is generated, so a decode failure is a build defect and panics.
var CLI = sync.OnceValue(func() CLICatalogue {
	var catalogue CLICatalogue
	if err := json.Unmarshal([]byte(CLIJSON), &catalogue); err != nil {
		panic("orchd.CLIJSON does not decode: " + err.Error())
	}
	return catalogue
})
