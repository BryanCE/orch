package doctor

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const runtimeCheckID = "runtime"
const runtimeCheckLabel = "Declared runtime"

var shebangLine = regexp.MustCompile(`^#![^\r\n]*`)

// WriteShebangRuntime points an entrypoint at runtime, so switching runtimes needs no rebuild.
func WriteShebangRuntime(file string, runtimeName orchd.OrchRuntime) error {
	source, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	updated := shebangLine.ReplaceAllString(string(source), "#!/usr/bin/env "+runtime.ShebangInterpreter(runtimeName))
	if err := os.WriteFile(file, []byte(updated), 0o755); err != nil {
		return err
	}
	return os.Chmod(file, 0o755)
}

// readFileStart is the first bytes of file, enough to hold a shebang line.
func readFileStart(file string) (start []byte, err error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	buffer := make([]byte, 256)
	n, err := f.Read(buffer)
	if err != nil && n == 0 {
		return nil, err
	}
	return buffer[:n], nil
}

// ShebangRuntime returns the runtime named by an executable's shebang, or absent when the file is not a shebang script (a real binary, or unreadable). It recognizes both #!/usr/bin/env node and a direct interpreter path like #!/usr/local/bin/node.
func ShebangRuntime(file string) orchd.Optional[orchd.OrchRuntime] {
	start, err := readFileStart(file)
	if err != nil || len(start) == 0 {
		return orchd.Optional[orchd.OrchRuntime]{}
	}
	head := strings.Split(strings.SplitN(string(start), "\n", 2)[0], "\r")[0]
	if !strings.HasPrefix(head, "#!") {
		return orchd.Optional[orchd.OrchRuntime]{}
	}
	for _, candidate := range orchd.OrchRuntimeValues {
		pattern := regexp.MustCompile(`(?:^|[/` + js.SpaceClass + `])` + regexp.QuoteMeta(string(candidate)) + `(?:[` + js.SpaceClass + `]|$)`)
		if pattern.MatchString(head) {
			return orchd.Some(candidate)
		}
	}
	return orchd.Optional[orchd.OrchRuntime]{}
}

// checkRuntime verifies the DECLARED runtime against installed reality — the check the runtime key exists for.
func checkRuntime(settings types.OrchSettings, observations types.RuntimeObservations, getenv func(string) string) types.CheckResult {
	resolve := runtimeResolver(observations, getenv)
	// A Go binary runs under no JavaScript runtime: it has no version table to read.
	running := runtime.RunningRuntime(nil)
	if observations.Running.Set {
		running = observations.Running.Value
	}
	entrypointOf := entrypointObserver(observations, resolve)
	declared := settings.Runtime
	resolved := resolve(string(declared))
	problems := make([]string, 0, 2)
	if resolved == nil {
		problems = append(problems, "declared runtime "+string(declared)+" is not on PATH, so every harness shim spawn will fail")
	}
	entrypoint := entrypointOf()
	var stale *types.EntrypointObservation
	if entrypoint != nil && entrypoint.Runtime.Set && entrypoint.Runtime.Value != declared {
		stale = entrypoint
	}
	if stale != nil {
		problems = append(problems, "the orch entrypoint ("+stale.Path+") has a "+string(stale.Runtime.Value)+" shebang but settings.json declares "+string(declared))
	}
	if len(problems) == 0 {
		found := string(declared)
		if resolved != nil {
			found = *resolved
		}
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: runtimeCheckID, Label: runtimeCheckLabel, Status: types.CheckStatusOk, Detail: "running under " + string(declared) + " as declared (" + found + ")"}}
	}
	result := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: runtimeCheckID, Label: runtimeCheckLabel, Status: types.CheckStatusFail, Detail: strings.Join(problems, "; ") + "; fix: orch doctor --fix, or re-record with orch setup --runtime " + string(running)}}
	if stale != nil {
		result.Fix = &orchd.CheckFix{Description: "point " + stale.Path + " at " + string(declared)}
		result.Apply = func() error { return WriteShebangRuntime(stale.Path, declared) }
	}
	return result
}

// runtimeResolver is the observed binary lookup, or one that searches PATH.
func runtimeResolver(observations types.RuntimeObservations, getenv func(string) string) func(string) *string {
	if observations.Resolve != nil {
		return observations.Resolve
	}
	if getenv == nil {
		getenv = os.Getenv
	}
	return func(bin string) *string {
		found, exists := util.BinaryPath(getenv, bin, string(host.HostOsCurrent()))
		if !exists {
			return nil
		}
		return &found
	}
}

// entrypointObserver is the observed orch entrypoint, or one that resolves orch on PATH and reads the
// runtime from its shebang.
func entrypointObserver(observations types.RuntimeObservations, resolve func(string) *string) func() *types.EntrypointObservation {
	if observations.Entrypoint != nil {
		return observations.Entrypoint
	}
	return func() *types.EntrypointObservation {
		entrypoint := resolve("orch")
		if entrypoint == nil {
			return nil
		}
		target, err := filepath.EvalSymlinks(*entrypoint)
		if err == nil {
			entrypoint = &target
		}
		return &types.EntrypointObservation{Path: *entrypoint, Runtime: ShebangRuntime(*entrypoint)}
	}
}
