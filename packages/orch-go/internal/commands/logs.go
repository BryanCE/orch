package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func logLevel(at cli.CommandAt, value string) (types.LogLevel, error) {
	if !log.IsLogLevel(value) {
		reason := fmt.Sprintf("invalid --level value %q", value)
		return "", cli.UsageErrorFor(at.Command, at.Path, reason)
	}
	return types.LogLevel(value), nil
}

// parseLogOptions returns the options as typed; `Agent` is still the target the caller named, not a minted id.
func parseLogOptions(args []string, now float64) (types.LogOptions, error) {
	invocation, err := ParseCommand("logs", args)
	if err != nil {
		return types.LogOptions{}, err
	}
	flags := invocation.Flags
	if len(invocation.Positional) > 0 {
		return types.LogOptions{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	out := types.LogOptions{JSON: flags.Has("--json")}
	if since, given := flags.Value("--since"); given {
		instant, err := cli.DurationInstant(since, now)
		if err != nil {
			return types.LogOptions{}, err
		}
		milliseconds := int64(instant)
		out.Since = orchd.Some(milliseconds)
	}
	if level, given := flags.Value("--level"); given {
		checked, err := logLevel(cli.CommandAt{Command: invocation.Command, Path: invocation.Path}, level)
		if err != nil {
			return types.LogOptions{}, err
		}
		out.Level = checked
	}
	out.Agent = orchd.Maybe(flags.Value("--agent"))
	out.Dispatch = orchd.Maybe(flags.Value("--dispatch"))
	return out, nil
}

func renderLogRecord(record orchd.LogRecord) (string, error) {
	correlation := ""
	if record.CorrelationId != "" {
		correlation = " [" + record.CorrelationId + "]"
	}
	agent := ""
	if record.AgentId != "" {
		agent = " [agent=" + record.AgentId + "]"
	}
	fields := ""
	if record.Fields != nil {
		encoded, err := orchjson.Stringify(record.Fields, false)
		if err != nil {
			return "", err
		}
		fields = " " + encoded
	}
	at := time.UnixMilli(int64(record.At)).UTC().Format("2006-01-02T15:04:05.000Z")
	return fmt.Sprintf("%s %s %s%s%s%s", at, record.Level, record.Event, correlation, agent, fields), nil
}

// selectedRecords returns the records asked for. About one agent, they are read by the orchd where that agent runs,
// which names its host when that is not this one; else they are this machine's own.
func selectedRecords(ctx context.Context, out *output.Output, services types.Services, options types.LogOptions) (orchd.Optional[string], []orchd.LogRecord, error) {
	since := orchd.Optional[float64]{Value: float64(options.Since.Value), Set: options.Since.Set}
	if !options.Agent.Set {
		return orchd.Optional[string]{}, log.ReadLogRecords(services.OrchDir, log.RecordFilter{Since: since, Level: options.Level, Dispatch: options.Dispatch.Value}), nil
	}
	client := DaemonClientOf(services)
	resolved, err := ResolveEntity(ctx, out, client, options.Agent.Value, ResolveOptions{})
	if err != nil {
		return orchd.Optional[string]{}, nil, err
	}
	logRead, err := orchd.NewAgentReadLog(orchd.AgentReadLog{Kind: orchd.AgentReadLogKindLog, Since: since, Level: orchd.LogLevel(options.Level), Dispatch: options.Dispatch.Value})
	if err != nil {
		return orchd.Optional[string]{}, nil, err
	}
	answer, err := ReadAgentThroughOrchd(ctx, out, client, resolved.Entity.Key, logRead)
	if err != nil {
		return orchd.Optional[string]{}, nil, err
	}
	variant, err := answer.reading.Variant()
	if err != nil {
		return orchd.Optional[string]{}, nil, err
	}
	switch reading := variant.(type) {
	case orchd.AgentReadingLog:
		return answer.Host, reading.Records, nil
	case orchd.AgentReadingResult, orchd.AgentReadingScreen, orchd.AgentReadingSession, orchd.AgentReadingTail:
	}
	return orchd.Optional[string]{}, nil, errors.New("orchd did not answer the log read with log records")
}

// CmdLogs prints the structured diagnosis records.
func CmdLogs(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	options, err := parseLogOptions(args, types.Millis(services.Now()))
	if err != nil {
		return err
	}
	host, records, err := selectedRecords(ctx, out, services, options)
	if err != nil {
		return err
	}
	if options.JSON {
		for _, record := range records {
			line, err := orchjson.Stringify(record, false)
			if err != nil {
				return err
			}
			out.Print(line + "\n")
		}
		return nil
	}
	out.Print(HostLine(host))
	for _, record := range records {
		line, err := renderLogRecord(record)
		if err != nil {
			return err
		}
		out.Print(line + "\n")
	}
	return nil
}
