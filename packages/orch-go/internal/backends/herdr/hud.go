package herdr

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/config"
	client "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	herdrMetadataSource = "orch:bridge"
	customStatusMax     = 32
)

// HudState is the cached state for a Herdr pane HUD.
type HudState struct {
	mu          sync.Mutex
	reported    *string
	resolved    bool
	metadataSeq int64
}

// HerdrHudDeps supplies machine operations used by the Herdr pane HUD.
type HerdrHudDeps struct {
	Environment shared.PlexerEnv
	Linked      map[orchd.HostId]store.LinkedHost
	Now         func() time.Time
	Request     func(context.Context, string, any, int64) (string, error)
}

// HerdrHud is the Herdr plexer-side pane HUD provider.
type HerdrHud struct {
	cli   HerdrCli
	deps  HerdrHudDeps
	state *HudState
}

// CreateHerdrHud builds the Herdr pane HUD provider.
func CreateHerdrHud(cli HerdrCli, deps HerdrHudDeps) *HerdrHud {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if deps.Request == nil {
		deps.Request = func(ctx context.Context, socket string, payload any, timeoutMs int64) (string, error) {
			return client.RequestJsonLine(ctx, client.SocketPath(socket), payload, timeoutMs)
		}
	}
	return &HerdrHud{cli: cli, deps: deps, state: &HudState{metadataSeq: deps.Now().UnixMilli() * 1000}}
}

// DefaultHerdrHud builds the HUD over the real herdr binary and this process's environment, as the
// TypeScript's process-wide herdrHud does.
func DefaultHerdrHud() *HerdrHud {
	environment := shared.PlexerEnv{}
	for _, entry := range os.Environ() {
		if name, value, ok := strings.Cut(entry, "="); ok {
			environment[name] = value
		}
	}
	return CreateHerdrHud(CreateHerdrCli(context.Background(), run.Exec, nil), HerdrHudDeps{Environment: environment})
}

// PaneHandle returns the handle of this agent's Herdr pane, if present.
func (h *HerdrHud) PaneHandle(ctx context.Context, s *store.Store, id *string) *string {
	return backendsResolveHudPane(ctx, s, id, h.deps.Linked)
}

// HudActive reports whether this agent has a Herdr pane.
func (h *HerdrHud) HudActive(ctx context.Context, s *store.Store, id *string) bool {
	return h.PaneHandle(ctx, s, id) != nil
}

// CreatePaneStatusReporter builds a reporter that sends changed status metadata to the current Herdr pane.
func (h *HerdrHud) CreatePaneStatusReporter(ctx context.Context, s *store.Store, id *string, paneID *string) func(types.PaneStatusSnapshot) {
	var last string
	return func(snapshot types.PaneStatusSnapshot) {
		socket := h.socketPath()
		if socket == nil || paneID == nil {
			return
		}
		current := h.PaneHandle(ctx, s, id)
		if current == nil || *current != *paneID {
			return
		}
		status := currentCustomStatus(snapshot)
		if status == "" || status == last {
			return
		}
		last = status
		h.sendMetadata(ctx, *socket, *paneID, status)
	}
}

// ReadPaneLabels reads this pane's and its tab's labels. The result channel carries false when this process is not in a Herdr pane.
func (h *HerdrHud) ReadPaneLabels(ctx context.Context, s *store.Store, id *string, apply func(orchd.PaneLabels)) <-chan bool {
	result := make(chan bool, 1)
	go func() {
		defer close(result)
		handle := h.PaneHandle(ctx, s, id)
		if handle == nil {
			result <- false
			return
		}
		var panes []HerdrPane
		var tabs map[string]HerdrTab
		var paneErr, tabErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); panes, paneErr = h.cli.Panes() }()
		go func() { defer wg.Done(); tabs, tabErr = h.cli.Tabs() }()
		wg.Wait()
		labels := orchd.PaneLabels{}
		if paneErr == nil && tabErr == nil {
			pane := findHerdrPane(panes, *handle)
			if pane != nil {
				labels.Label = pane.Label
				if pane.TabID != nil {
					if tab, ok := tabs[*pane.TabID]; ok {
						labels.TabLabel = tab.Label
					}
				}
			}
		}
		apply(labels)
		result <- true
	}()
	return result
}

// Notify sends a desktop notification through Herdr.
func (h *HerdrHud) Notify(ctx context.Context, event types.BridgeNotifyEvent, display types.NotificationSettings) {
	var value map[string]any
	encoded, err := json.Marshal(event)
	if err != nil || json.Unmarshal(encoded, &value) != nil {
		return
	}
	formatted := notify.NotificationText(value, true, int(display.TitleChars))
	if h.cli == nil {
		return
	}
	args := []string{"notification", "show", formatted["title"], "--body", formatted["body"], "--sound", "request", "--position", string(display.Position)}
	_, _ = h.cli.Answer(args, nil)
}

func (h *HerdrHud) socketPath() *string {
	if HerdrEnvironmentPresent(h.deps.Environment) {
		if socket, ok := h.deps.Environment["HERDR_SOCKET_PATH"]; ok && socket != "" {
			return &socket
		}
		return nil
	}
	h.state.mu.Lock()
	defer h.state.mu.Unlock()
	if !h.state.resolved {
		h.state.resolved = true
		if h.cli != nil {
			if status, err := h.cli.ServerStatus(); err == nil && status.Socket != nil {
				h.state.reported = status.Socket
			}
		}
	}
	return h.state.reported
}

func (h *HerdrHud) sendMetadata(ctx context.Context, socket, paneID, status string) {
	h.state.mu.Lock()
	h.state.metadataSeq++
	seq := h.state.metadataSeq
	h.state.mu.Unlock()
	payload := map[string]any{
		"id":     fmt.Sprintf("%s:%d:%s", herdrMetadataSource, h.deps.Now().UnixMilli(), randomBase36()),
		"method": "pane.report_metadata",
		"params": map[string]any{"pane_id": paneID, "source": herdrMetadataSource, "custom_status": status, "seq": seq},
	}
	go func() { _, _ = h.deps.Request(ctx, socket, payload, int64(config.PlexerTimeouts.HudSocketMs)) }()
}

func randomBase36() string {
	return strconv.FormatUint(rand.Uint64(), 36)
}

func currentCustomStatus(snapshot types.PaneStatusSnapshot) string {
	if snapshot.State == "working" && snapshot.Task != nil && *snapshot.Task != "" {
		return text.Truncate(*snapshot.Task, customStatusMax)
	}
	if (snapshot.State == "done" || snapshot.State == "idle") && snapshot.Cost > 0 {
		return fmt.Sprintf("$%.2f", snapshot.Cost)
	}
	return ""
}

func findHerdrPane(panes []HerdrPane, handle string) *HerdrPane {
	for i := range panes {
		if panes[i].PaneID == handle {
			return &panes[i]
		}
	}
	return nil
}

func backendsResolveHudPane(ctx context.Context, s *store.Store, id *string, linked map[orchd.HostId]store.LinkedHost) *string {
	return backends.ResolvePaneHandle(ctx, s, id, types.BackendIdHerdr, linked)
}
