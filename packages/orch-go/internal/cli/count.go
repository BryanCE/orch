package cli

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

var wholeCount = regexp.MustCompile(`^\d+$`)

// ReadCount returns the -n count, or nil when the flag is absent.
func ReadCount(invocation Invocation) (*float64, error) {
	value := invocation.Flags.Value("-n")
	if value == nil {
		return nil, nil
	}
	number, err := strconv.ParseFloat(*value, 64)
	if !wholeCount.MatchString(*value) || err != nil || number > js.MaxSafeInteger {
		reason := fmt.Sprintf("-n needs a whole number, got %q", *value)
		usage := UsageErrorFor(invocation.Command, invocation.Path, &reason)
		return nil, usage
	}
	return &number, nil
}
