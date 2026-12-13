package wire

import (
	"fmt"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// Schemas checks a method's params and its result as the TypeScript side's zod schemas check them.
// Each call returns the value as zod's parse outputs it, and nil for an absent value. The error of
// a value the schema rejects prints the text of zod's error.message.
type Schemas interface {
	Params(method string, raw []byte) ([]byte, error)
	Result(method string, raw []byte) ([]byte, error)
}

var protocolSchemas = sync.OnceValue(func() *schema.Document {
	document, err := schema.Load(orchd.SchemasJSON)
	if err != nil {
		panic(fmt.Sprintf("wire: the embedded protocol schemas do not load: %v", err))
	}
	return document
})

// Protocol is the schemas of the orchd protocol, read once from the document the generator embeds
// in package orchd.
func Protocol() Schemas { return protocolSchemas() }
