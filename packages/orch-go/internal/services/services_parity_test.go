package services_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

type parityCatalogue struct{}

func (parityCatalogue) Read(bin string, argv []string, stdin orchd.Optional[string]) string {
	value := "null"
	if stdin.Set {
		value = stdin.Value
	}
	return `{"bin":"` + bin + `","argv":["` + argv[0] + `"],"stdin":"` + value + `"}`
}
func (parityCatalogue) Warm(context.Context, string, []string, orchd.Optional[string]) error {
	return nil
}
func (parityCatalogue) Forget() error { return nil }
