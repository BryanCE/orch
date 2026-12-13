package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// FixDescriptor is a repair a check offers. Apply makes the repair and returns the error the repair hit.
type FixDescriptor struct {
	Description string       `json:"description"`
	Apply       func() error `json:"-"`
	Destructive *bool        `json:"destructive,omitempty"`
}
type DoctorBackendReport struct {
	ID            string   `json:"id"`
	Detected      *bool    `json:"detected,omitempty"`
	Enabled       *bool    `json:"enabled,omitempty"`
	Active        *bool    `json:"active,omitempty"`
	InsideSession bool     `json:"insideSession"`
	Roles         []string `json:"roles"`
	Space         *string  `json:"space"`
}
type IgnoredPresenceRecord struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}
type CheckStatus string

const (
	CheckStatusOk   CheckStatus = "ok"
	CheckStatusWarn CheckStatus = "warn"
	CheckStatusFail CheckStatus = "fail"
	CheckStatusSkip CheckStatus = "skip"
)

type CheckResult struct {
	ID             string                  `json:"id"`
	Label          string                  `json:"label"`
	Status         CheckStatus             `json:"status"`
	Detail         string                  `json:"detail"`
	Fix            *FixDescriptor          `json:"fix,omitempty"`
	Backends       []DoctorBackendReport   `json:"backends,omitempty"`
	IgnoredRecords []IgnoredPresenceRecord `json:"ignoredRecords,omitempty"`
}
type BackendVersionObservation struct {
	PlexerID  string  `json:"plexerId"`
	Range     string  `json:"range"`
	Detected  bool    `json:"detected"`
	Installed *string `json:"installed"`
	Server    any     `json:"server,omitempty"`
}
type BinaryStatus map[string]bool
type PlexerInventoryEntry struct {
	Handle any `json:"handle"`
}
type DeclaredVsRealityDependencies struct {
	ProcessAlive    func(OrchDir, orchd.HostedProcess) bool     `json:"-"`
	PlexerInventory func(string) []PlexerInventoryEntry         `json:"-"`
	AgentStatus     func(OrchDir, string) *orchd.AgentStatusRow `json:"-"`
}
type RuntimeObservations struct {
	Running    *orchd.OrchRuntime            `json:"running,omitempty"`
	Resolve    func(string) *string          `json:"-"`
	Entrypoint func() *EntrypointObservation `json:"-"`
}
type EntrypointObservation struct {
	Path    string             `json:"path"`
	Runtime *orchd.OrchRuntime `json:"runtime"`
}
