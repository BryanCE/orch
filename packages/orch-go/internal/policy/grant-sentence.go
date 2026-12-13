package policy

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

var actionSentence = map[orchd.GrantKind]string{
	"spawn.new-space": "open a NEW space on your screen and spawn agents into it",
	"command.run":     "run a command listed in gated_commands, once, in this directory",
	"garm.signing":    "change or turn off the signer that proves it is you",
	"signer.test":     "test that your signer works; it approves nothing",
}

// IsGrantKind reports whether value names a grant action.
func IsGrantKind(value string) bool {
	_, ok := actionSentence[orchd.GrantKind(value)]
	return ok || value == "constructor" || value == "toString" || value == "toLocaleString" || value == "valueOf" || value == "hasOwnProperty" || value == "isPrototypeOf" || value == "propertyIsEnumerable" || value == "__defineGetter__" || value == "__defineSetter__" || value == "__lookupGetter__" || value == "__lookupSetter__" || value == "__proto__"
}

// RenderGrantRequest renders orch's action sentence and the request parameters for a human.
func RenderGrantRequest(request orchd.GrantRequest) string {
	names := make([]string, 0, len(request.Params))
	for name := range request.Params {
		names = append(names, name)
	}
	sort.Strings(names)
	fields := make([]string, 0, len(names))
	for _, name := range names {
		fields = append(fields, "    "+padEnd(name, 10)+" "+request.Params[name])
	}
	action := actionSentence[request.Kind]
	if action == "" {
		action = "undefined"
	}
	requestedBy := "an unregistered caller"
	if request.RequestedBy != nil {
		requestedBy = *request.RequestedBy
	}
	parts := []string{fmt.Sprintf("  %s  %s", request.Id, request.Kind), "    action     " + action}
	parts = append(parts, fields...)
	parts = append(parts, "    requested  by "+requestedBy)
	return strings.Join(parts, "\n")
}

func padEnd(value string, width int) string {
	units := utf16.Encode([]rune(value))
	if len(units) >= width {
		return value
	}
	return value + strings.Repeat(" ", width-len(units))
}
