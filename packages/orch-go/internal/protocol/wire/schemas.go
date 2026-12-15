package wire

import (
	"encoding/json"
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

var protocolSchemas = sync.OnceValues(func() (*schema.Document, error) {
	return schema.Load(orchd.SchemasJSON)
})

// Protocol is the schemas of the orchd protocol, read once from the document the generator embeds
// in package orchd. When that document does not load, every check answers with the load error.
func Protocol() loadedSchemas {
	document, err := protocolSchemas()
	if err != nil {
		return loadedSchemas{err: fmt.Errorf("wire: the embedded protocol schemas do not load: %w", err)}
	}
	return loadedSchemas{document: document}
}

// loadedSchemas is the protocol document, or the error that it did not load with.
type loadedSchemas struct {
	document *schema.Document
	err      error
}

func (l loadedSchemas) Params(method string, raw []byte) ([]byte, error) {
	if l.err != nil {
		return nil, l.err
	}
	return l.document.Params(method, raw)
}

func (l loadedSchemas) Result(method string, raw []byte) ([]byte, error) {
	if l.err != nil {
		return nil, l.err
	}
	return l.document.Result(method, raw)
}

// Conforms checks data, a JSON text, against the named component of the protocol document, as the
// TypeScript side's zod schema of that name checks it. The error names the first thing that fails.
func Conforms(component string, data []byte) error {
	document, err := protocolSchemas()
	if err != nil {
		return fmt.Errorf("wire: the embedded protocol schemas do not load: %w", err)
	}
	value := document.Schema(component)
	if value == nil {
		return fmt.Errorf("wire: no protocol component named %q", component)
	}
	if _, err := document.Check(value, data); err != nil {
		return fmt.Errorf("%s: %w", component, err)
	}
	return nil
}

// Parsed reads value as the named component of the protocol document: checked as the TypeScript
// side's zod schema of that name checks it, then decoded. It is the parse at a boundary where a value
// arrives from another orch: a value the schema rejects is an error, never a half-read struct.
func Parsed[T any](component string, data json.RawMessage) (T, error) {
	var parsed T
	if err := Conforms(component, data); err != nil {
		return parsed, err
	}
	err := json.Unmarshal(data, &parsed)
	return parsed, err
}
