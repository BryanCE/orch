package apigen

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
)

// markReplyResultRaw marks the result of the reply line as json.RawMessage, so the bytes the daemon wrote
// reach each reader whole and none encodes them again to decode them. It marks that property and no other.
func markReplyResultRaw(spec *openapi3.T) error {
	line := spec.Components.Schemas["ReplyLine"]
	if line == nil || line.Value == nil || line.Value.Properties["result"] == nil || line.Value.Properties["result"].Value == nil {
		return fmt.Errorf("the document has no ReplyLine.result")
	}
	result := line.Value.Properties["result"].Value
	setExtension(&result.Extensions, "x-go-type", "json.RawMessage")
	setGoImport(&result.Extensions, "encoding/json")
	return nil
}
