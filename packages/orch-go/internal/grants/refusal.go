package grants

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// GuardRefusalCode names a reason a grant call was refused.
type GuardRefusalCode = orchd.GuardRefusalCode

// GuardRefusal records a refusal code and its message.
type GuardRefusal struct {
	Code    GuardRefusalCode
	Message string
}

// Error returns the refusal reason.
func (r GuardRefusal) Error() string { return r.Message }
