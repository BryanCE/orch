package admission_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

type parityModelCatalogue struct{}

func (parityModelCatalogue) Read(bin string, _ []string, _ orchd.Optional[string]) string {
	if bin == "pi" {
		return "provider model context max-out thinking images\nopenai gpt-5.6-luna 400K 128K yes yes\n"
	}
	return ""
}

func (parityModelCatalogue) Warm(context.Context, string, []string, orchd.Optional[string]) error {
	return nil
}
func (parityModelCatalogue) Forget() error { return nil }
