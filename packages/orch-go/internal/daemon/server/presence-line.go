package server

import (
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PresenceLine is a presence record as it is built: the JSON text of each field under the field's name,
// and the first field that did not encode.
type PresenceLine struct {
	fields types.PresenceRecord
	failed error
}

// NewPresenceLine is a presence line that holds no field.
func NewPresenceLine() *PresenceLine {
	return &PresenceLine{fields: types.PresenceRecord{}}
}

// Field takes what json.Marshal answered for the field called name.
func (line *PresenceLine) Field(name string) func(encoded []byte, err error) {
	return func(encoded []byte, err error) {
		if err != nil {
			if line.failed == nil {
				line.failed = fmt.Errorf("presence field %s: %w", name, err)
			}
			return
		}
		line.fields[name] = encoded
	}
}

// Record is the record the fields make, or the first field that did not encode.
func (line *PresenceLine) Record() (types.PresenceRecord, error) {
	if line.failed != nil {
		return nil, line.failed
	}
	return line.fields, nil
}
