package doctor

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// checkHelpDocs reports registered commands whose packaged help document is missing.
func checkHelpDocs(pkgRoot string, commandNames []string) types.CheckResult {
	missing := make([]string, 0)
	for _, name := range commandNames {
		path := filepath.Join(pkgRoot, "help", name+".md")
		if _, err := os.Stat(path); err != nil {
			missing = append(missing, path)
		}
	}
	if len(missing) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "help-docs", Label: "Help docs", Status: types.CheckStatusOk, Detail: intString(int64(len(commandNames))) + " commands documented"}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "help-docs", Label: "Help docs", Status: types.CheckStatusFail, Detail: "missing: " + strings.Join(missing, ", ")}}
}
