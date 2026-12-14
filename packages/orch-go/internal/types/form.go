// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/form.ts.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// StdioKind is the stdio a harness process is started on.
type StdioKind string

var StdioKinds = [...]StdioKind{StdioKindTerminal, StdioKindPipes, StdioKindNone}

const (
	StdioKindTerminal StdioKind = "terminal"
	StdioKindPipes    StdioKind = "pipes"
	StdioKindNone     StdioKind = "none"
)

// Valid reports whether the stdio kind is declared.
func (v StdioKind) Valid() bool {
	return v == StdioKindTerminal || v == StdioKindPipes || v == StdioKindNone
}

// FormId is one way a harness runs, declared once in orchd.
type FormId = orchd.FormId

var FormIds = [...]FormId{FormIdTui, FormIdOneshot, FormIdAcp, FormIdServer}

// Values of FormId.
const (
	FormIdTui     = orchd.Tui
	FormIdOneshot = orchd.Oneshot
	FormIdAcp     = orchd.Acp
	FormIdServer  = orchd.Server
)

// FormSessionOwner says who holds each form's session.
var FormSessionOwner = map[FormId]string{FormIdTui: "harness", FormIdOneshot: "harness", FormIdAcp: "orchd", FormIdServer: "orchd"}

// FormStdio is the stdio each form needs from the backend that holds its process.
var FormStdio = map[FormId]StdioKind{FormIdTui: StdioKindTerminal, FormIdOneshot: StdioKindNone, FormIdAcp: StdioKindPipes, FormIdServer: StdioKindPipes}

// IsFormId reports whether value is a declared form id.
func IsFormId(value string) bool {
	return FormId(value) == FormIdTui || FormId(value) == FormIdOneshot || FormId(value) == FormIdAcp || FormId(value) == FormIdServer
}

// NativeForm returns the form whose stdio the backend offers first, or nil when none matches.
func NativeForm(offers []StdioKind) *FormId {
	for _, stdio := range offers {
		for _, form := range []FormId{FormIdTui, FormIdOneshot, FormIdAcp, FormIdServer} {
			if FormStdio[form] == stdio {
				return &form
			}
		}
	}
	return nil
}

// OffersForm reports whether a backend offering offers can hold a process in form.
func OffersForm(offers []StdioKind, form FormId) bool {
	for _, stdio := range offers {
		if stdio == FormStdio[form] {
			return true
		}
	}
	return false
}
