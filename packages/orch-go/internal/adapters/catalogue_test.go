package adapters

import "context"

// fakeCatalogue is a types.ModelCatalogue that answers every read with output.
type fakeCatalogue struct{ output string }

func (c fakeCatalogue) Read(string, []string, *string) string { return c.output }

func (fakeCatalogue) Warm(context.Context, string, []string, *string) error { return nil }

func (fakeCatalogue) Forget() {}
