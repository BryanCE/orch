package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

type DoctorBackendReport = orchd.CheckBackend

// CheckStatus is the outcome of one doctor check.
type CheckStatus = orchd.CheckStatus

const (
	CheckStatusOk   = orchd.CheckStatusOk
	CheckStatusWarn = orchd.CheckStatusWarn
	CheckStatusFail = orchd.CheckStatusFail
	CheckStatusSkip = orchd.CheckStatusSkip
)

// CheckResult is one check's finding, as orchd reports it, and the repair its fix describes.
type CheckResult struct {
	orchd.CheckFinding
	// Apply makes the repair Fix describes and returns the error the repair hit. It is nil when the
	// check offers no fix, and it never crosses the socket.
	Apply func() error `json:"-"`
}
type BackendVersionObservation struct {
	PlexerID  BackendId              `json:"plexerId"`
	Range     string                 `json:"range"`
	Detected  bool                   `json:"detected"`
	Installed orchd.Optional[string] `json:"installed"`
	Server    *ServerReport          `json:"server,omitempty"`
}
type BinaryStatus map[string]bool
type PlexerInventoryEntry struct {
	Handle BackendHandle `json:"handle"`
}
type DeclaredVsRealityDependencies struct {
	ProcessAlive    func(OrchDir, orchd.HostedProcess) bool      `json:"-"`
	PlexerInventory func(BackendId) []PlexerInventoryEntry       `json:"-"`
	AgentStatus     func(OrchDir, AgentId) *orchd.AgentStatusRow `json:"-"`
}
type RuntimeObservations struct {
	Running    orchd.Optional[orchd.OrchRuntime] `json:"running,omitzero"`
	Resolve    func(string) *string              `json:"-"`
	Entrypoint func() *EntrypointObservation     `json:"-"`
}
type EntrypointObservation struct {
	Path    string                            `json:"path"`
	Runtime orchd.Optional[orchd.OrchRuntime] `json:"runtime"`
}
