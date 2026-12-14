// The CLI's one door to reading an agent: this machine's orchd reads it where it runs.
package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HostedReading is an agent reading and the linked host it came from: nil when the agent runs here.
// Lookup is the reading's lookup, as JSON, for the caller to parse as the kind it asked for.
type HostedReading struct {
	Host    *string
	Reading orchd.AgentReading
	Lookup  json.RawMessage
}

// ReadAgentThroughOrchd asks this host's orchd to read an agent, wherever it runs: the reading, and the linked
// host it came from, nil when the agent runs here.
func ReadAgentThroughOrchd(ctx context.Context, services types.DaemonClient, key string, read orchd.AgentRead) (HostedReading, error) {
	answer, err := ReadRpc[wire.AgentReadResult](ctx, services, "agent-read", map[string]any{"caller": identity.CallerCredential(os.Getenv), "key": key, "read": read}, nil)
	if err != nil {
		return HostedReading{}, err
	}
	want, err := read.Kind()
	if err != nil {
		return HostedReading{}, err
	}
	got, err := answer.Reading.Kind()
	if err != nil {
		return HostedReading{}, err
	}
	if string(got) != string(want) {
		return HostedReading{}, fmt.Errorf("orchd answered a %s read of %s with a %s", want, key, got)
	}
	encoded, err := json.Marshal(answer.Reading)
	if err != nil {
		return HostedReading{}, err
	}
	var shape struct {
		Lookup json.RawMessage `json:"lookup"`
	}
	if err := json.Unmarshal(encoded, &shape); err != nil {
		return HostedReading{}, err
	}
	lookup := shape.Lookup
	return HostedReading{Host: answer.Host, Reading: answer.Reading, Lookup: lookup}, nil
}

// HostLine is the line that opens output read from an agent on another host.
func HostLine(host *string) string {
	if host == nil {
		return ""
	}
	return "from " + *host + ":\n"
}
