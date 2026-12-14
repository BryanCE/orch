package runtime

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// OrchRuntime is a runtime orch can use. It is the generated enum.
type OrchRuntime = orchd.OrchRuntime

const (
	OrchRuntimeNode OrchRuntime = orchd.Node
	OrchRuntimeDeno OrchRuntime = orchd.Deno
	OrchRuntimeBun  OrchRuntime = orchd.Bun
	DefaultRuntime  OrchRuntime = OrchRuntimeNode
)

// OrchRuntimes lists the supported runtimes.
var OrchRuntimes = []OrchRuntime{OrchRuntimeNode, OrchRuntimeDeno, OrchRuntimeBun}
