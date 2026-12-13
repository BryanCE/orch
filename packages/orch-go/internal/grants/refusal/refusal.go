// Package refusal holds grant refusal types.
package refusal

// GuardRefusalCode names a reason a grant call was refused.
type GuardRefusalCode string

// GuardRefusalCodes lists every refusal code.
var GuardRefusalCodes = []GuardRefusalCode{"unknown", "duplicate", "decided", "not-chosen", "signature-required", "signing-off", "consent", "not-approved", "signing-locked"}

// GuardRefusal records a refusal code and its message.
type GuardRefusal struct {
	Code    GuardRefusalCode
	Message string
}

// Error returns the refusal reason.
func (r GuardRefusal) Error() string { return r.Message }
