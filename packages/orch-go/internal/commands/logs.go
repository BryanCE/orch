package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func logLevel(at cli.CommandAt, value string) (types.LogLevel, error) {
	if !log.IsLogLevel(value) {
		reason := fmt.Sprintf("invalid --level value %q", value)
		return "", cli.UsageErrorFor(at.Command, at.Path, &reason)
	}
	return types.LogLevel(value), nil
}

// ParseLogOptions returns the options as typed; `Agent` is still the target the caller named, not a minted id.
func ParseLogOptions(args []string, now float64) (types.LogOptions, error) {
	invocation, err := ParseCommand("logs", args)
	if err != nil {
		return types.LogOptions{}, err
	}
	flags := invocation.Flags
	if len(invocation.Positional) > 0 {
		return types.LogOptions{}, cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	out := types.LogOptions{JSON: flags.Has("--json")}
	if since := flags.Value("--since"); since != nil {
		instant, err := cli.DurationInstant(*since, now)
		if err != nil {
			return types.LogOptions{}, err
		}
		milliseconds := int64(instant)
		out.Since = &milliseconds
	}
	if level := flags.Value("--level"); level != nil {
		checked, err := logLevel(cli.CommandAt{Command: invocation.Command, Path: invocation.Path}, *level)
		if err != nil {
			return types.LogOptions{}, err
		}
		out.Level = &checked
	}
	out.Agent = flags.Value("--agent")
	out.Dispatch = flags.Value("--dispatch")
	return out, nil
}

// marshalLine encodes a value as JSON the way JavaScript does: no escaped angle brackets or ampersands.
func marshalLine(value any) (string, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return out.String()[:out.Len()-1], nil
}

func renderLogRecord(record orchd.LogRecord) (string, error) {
	correlation := ""
	if record.CorrelationId != nil && *record.CorrelationId != "" {
		correlation = " [" + *record.CorrelationId + "]"
	}
	agent := ""
	if record.AgentId != nil && *record.AgentId != "" {
		agent = " [agent=" + *record.AgentId + "]"
	}
	fields := ""
	if record.Fields != nil {
		encoded, err := marshalLine(*record.Fields)
		if err != nil {
			return "", err
		}
		fields = " " + encoded
	}
	at := time.UnixMilli(int64(record.At)).UTC().Format("2006-01-02T15:04:05.000Z")
	return fmt.Sprintf("%s %s %s%s%s%s", at, record.Level, record.Event, correlation, agent, fields), nil
}

// logRead asks an agent's orchd for the agent's log records.
type logRead struct {
	Kind     string          `json:"kind"`
	Since    *float64        `json:"since,omitempty"`
	Level    *types.LogLevel `json:"level,omitempty"`
	Dispatch *string         `json:"dispatch,omitempty"`
}

// selectedRecords returns the records asked for. About one agent, they are read by the orchd where that agent runs,
// which names its host when that is not this one; else they are this machine's own.
func selectedRecords(ctx context.Context, services types.Services, options types.LogOptions) (*string, []orchd.LogRecord, error) {
	var since *float64
	if options.Since != nil {
		value := float64(*options.Since)
		since = &value
	}
	if options.Agent == nil {
		return nil, log.ReadLogRecords(services.OrchDir, log.RecordFilter{Since: since, Level: options.Level, Dispatch: options.Dispatch}), nil
	}
	client := DaemonClientOf(services)
	resolved, err := ResolveEntity(ctx, client, *options.Agent, ResolveOptions{})
	if err != nil {
		return nil, nil, err
	}
	answer, err := ReadAgentThroughOrchd(ctx, client, resolved.Entity.Key, logRead{Kind: "log", Since: since, Level: options.Level, Dispatch: options.Dispatch})
	if err != nil {
		return nil, nil, err
	}
	encoded, err := json.Marshal(answer.Reading)
	if err != nil {
		return nil, nil, err
	}
	var reading struct {
		Records []orchd.LogRecord `json:"records"`
	}
	if err := json.Unmarshal(encoded, &reading); err != nil {
		return nil, nil, err
	}
	return answer.Host, reading.Records, nil
}

// CmdLogs prints the structured diagnosis records.
func CmdLogs(ctx context.Context, services types.Services, args []string) error {
	options, err := ParseLogOptions(args, float64(time.Now().UnixMilli()))
	if err != nil {
		return err
	}
	host, records, err := selectedRecords(ctx, services, options)
	if err != nil {
		return err
	}
	if options.JSON {
		for _, record := range records {
			line, err := marshalLine(record)
			if err != nil {
				return err
			}
			fmt.Fprintln(os.Stdout, line)
		}
		return nil
	}
	fmt.Fprint(os.Stdout, HostLine(host))
	for _, record := range records {
		line, err := renderLogRecord(record)
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, line)
	}
	return nil
}
