package apigen

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// idExtension is the marker the TypeScript side puts on the schema of a branded id.
const idExtension = "x-orch-id"

// namedIds is the Go name of each component that is a branded id, in name order.
func namedIds(spec *openapi3.T) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(spec.Components.Schemas)) {
		component := spec.Components.Schemas[name]
		if component.Value != nil && component.Value.Extensions[idExtension] == true && component.Value.Type.Is("string") {
			names = append(names, name)
		}
	}
	return names
}

// nameIds makes each id a type of its own: oapi-codegen writes `type HostId = string`, which any
// string is, and this writes `type HostId string`, which one must be converted to. It fails when the
// code has no such declaration, so a change of the generator's output does not pass unseen.
func nameIds(code string, ids []string) (string, error) {
	for _, id := range ids {
		alias := "\ntype " + id + " = string\n"
		if !strings.Contains(code, alias) {
			return "", fmt.Errorf("the id %s has no `type %s = string` in the generated code", id, id)
		}
		code = strings.Replace(code, alias, "\ntype "+id+" string\n", 1)
	}
	return code, nil
}
