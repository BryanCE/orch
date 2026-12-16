package link

import (
	"bytes"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type linkParityProcess struct {
	stdin  bytes.Buffer
	stdout io.Reader
	stderr io.Reader
	exited chan *int64
}

func (p *linkParityProcess) Stdin() io.Writer      { return &p.stdin }
func (p *linkParityProcess) Stdout() io.Reader     { return p.stdout }
func (p *linkParityProcess) Stderr() io.Reader     { return p.stderr }
func (p *linkParityProcess) Exited() <-chan *int64 { return p.exited }
func (p *linkParityProcess) Kill() error           { return nil }

func TestHostLinkGreetingRefusalParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/hosts/link.ts")
	lines := []string{
		`{"kind":"error","id":0,"error":{"code":"HANDLER_ERROR","message":"denied"}}` + "\n",
		`{"kind":"reply","id":0,"result":{"host":{"id":"","name":"box","os":"linux"},"version":"1","commit":null}}` + "\n",
	}
	for index, call := range calls {
		ctx := t.Context()
		st, err := store.Open(ctx, t.TempDir(), 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		process := &linkParityProcess{
			stdout: strings.NewReader(lines[index]),
			stderr: strings.NewReader(""),
			exited: make(chan *int64),
		}
		settings := types.GlobalSettings{
			Hosts: map[string]types.HostSettings{"box": {Dest: "box"}},
			Links: types.OrchSettingsLinks{RequestTimeoutMS: 5000, DeliverTimeoutMS: 5000, PingIntervalMS: 5000, SilenceTimeoutMS: 5000, RetryFloorMS: 5000, RetryCapMS: 5000, RetryAfterLossMS: 5000, RetryResetAfterMS: 5000, ResumeMaxAgeMS: 5000},
		}
		links := NewHostLinks(ctx, HostLinkDeps{
			OrchDir:  "test-orch",
			Store:    st,
			Settings: func() types.GlobalSettings { return settings },
			Logger:   logtest.Discard{},
			Events:   func(types.LinkedHost, types.NotifyEvent) {},
			Agents:   func(types.LinkedHost, []orchd.StatusRow, int64) {},
			Changed:  func(string) {},
			Now:      func() time.Time { return time.UnixMilli(0) },
			Spawn: func(types.OrchDir, types.HostSettings, types.OrchSettingsLinks, []string) (linkProcess, error) {
				return process, nil
			},
		})
		link, err := links.Link("box")
		if err != nil {
			t.Fatal(err)
		}
		_, connectErr := link.Connect(ctx)
		if connectErr == nil {
			t.Fatalf("case %d: expected greeting refusal", index)
		}
		got := struct {
			Written []string `json:"written"`
			Error   string   `json:"error"`
		}{Written: []string{}, Error: connectErr.Error()}
		parity.Same(t, call, got)
		links.CloseAll()
		if err := st.Close(); err != nil {
			t.Fatal(fmt.Errorf("close store: %w", err))
		}
	}
}
