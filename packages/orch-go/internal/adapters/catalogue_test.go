package adapters_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// fakeCatalogue is a types.ModelCatalogue that answers every read with output.
type fakeCatalogue struct{ output string }

func (c fakeCatalogue) Read(string, []string, orchd.Optional[string]) string { return c.output }

func (fakeCatalogue) Warm(context.Context, string, []string, orchd.Optional[string]) error {
	return nil
}

func (fakeCatalogue) Forget() error { return nil }
