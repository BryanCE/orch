// The CLI's one door to reading an agent: this machine's orchd reads it where it runs.
package commands

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// hostedReading is an agent reading and the linked host it came from: nil when the agent runs here.
// Lookup is the reading's lookup, as JSON, for the caller to parse as the kind it asked for.
type hostedReading struct {
	Host    orchd.Optional[string]
	reading orchd.AgentReading
	Lookup  json.RawMessage
}

// ReadAgentThroughOrchd asks this host's orchd to read an agent, wherever it runs: the reading, and the linked
// host it came from, nil when the agent runs here.
func ReadAgentThroughOrchd(ctx context.Context, out *output.Output, services types.DaemonClient, key string, read orchd.AgentRead) (hostedReading, error) {
	answer, err := ReadRpc(ctx, out, services, wire.AgentReadCall(wire.AgentReadParams{Caller: identity.CallerCredential(services.Getenv), Key: key, Read: read}), nil)
	if err != nil {
		return hostedReading{}, err
	}
	want, err := read.Kind()
	if err != nil {
		return hostedReading{}, err
	}
	got, err := answer.Reading.Kind()
	if err != nil {
		return hostedReading{}, err
	}
	if string(got) != string(want) {
		return hostedReading{}, fmt.Errorf("orchd answered a %s read of %s with a %s", want, key, got)
	}
	encoded, err := json.Marshal(answer.Reading)
	if err != nil {
		return hostedReading{}, err
	}
	var shape struct {
		Lookup json.RawMessage `json:"lookup"`
	}
	if err := json.Unmarshal(encoded, &shape); err != nil {
		return hostedReading{}, err
	}
	lookup := shape.Lookup
	return hostedReading{Host: answer.Host, reading: answer.Reading, Lookup: lookup}, nil
}

// HostLine is the line that opens output read from an agent on another host.
func HostLine(host orchd.Optional[string]) string {
	if !host.Set {
		return ""
	}
	return "from " + host.Value + ":\n"
}
