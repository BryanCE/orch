package status

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CapacityMemory is the memory the capacity line weighed: what is free, and the floor orch keeps.
type CapacityMemory struct {
	AvailableMb int64 `json:"availableMb"`
	FloorMb     int64 `json:"floorMb"`
}

// CapacityOutput is what the capacity line is made of.
type CapacityOutput struct {
	Capacity wire.CapacityResult `json:"capacity"`
	Memory   CapacityMemory      `json:"memory"`
	Line     string              `json:"-"`
}

// capacityLine is the capacity line, from orchd's held capacity.
func capacityLine(ctx context.Context, services types.Services, orchID *string, settings types.OrchSettings) (CapacityOutput, error) {
	capacity, err := commands.ReadRpc[wire.CapacityResult](ctx, commands.DaemonClientOf(services), "capacity", map[string]any{}, nil)
	if err != nil {
		return CapacityOutput{}, err
	}
	availableMb := policy.AvailableMemoryMb()
	var fleetCapacity policy.FleetCapacity
	encoded, err := json.Marshal(capacity)
	if err != nil {
		return CapacityOutput{}, err
	}
	if err := json.Unmarshal(encoded, &fleetCapacity); err != nil {
		return CapacityOutput{}, err
	}
	return CapacityOutput{
		Capacity: capacity,
		Memory:   CapacityMemory{AvailableMb: availableMb, FloorMb: settings.Fleet.MinFreeMemoryMB},
		Line:     policy.FormatCapacityLine(fleetCapacity, orchID) + " - " + policy.FormatMemoryLine(settings, availableMb),
	}, nil
}

func resolveCaller(ctx context.Context, services types.Services) (CallerScope, commands.CallerSelf, *string, error) {
	if err := client.EnsureDaemonOrWarn(ctx, services.OrchDir, services.Logger); err != nil {
		return CallerScope{}, commands.CallerSelf{}, nil, err
	}
	if err := commands.RegisterCaller(ctx, services); err != nil {
		return CallerScope{}, commands.CallerSelf{}, nil, err
	}
	self, err := commands.WhoAmI(ctx, commands.DaemonClientOf(services))
	if err != nil {
		return CallerScope{}, commands.CallerSelf{}, nil, err
	}
	return CallerScopeOf(self), self, self.Id, nil
}

func writeCapacityStatus(ctx context.Context, services types.Services, options StatusOptions, orchID *string) error {
	settings, err := services.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	if settings == nil {
		return errors.New("capacity unavailable: settings.json does not exist")
	}
	output, err := capacityLine(ctx, services, orchID, *settings)
	if err != nil {
		return err
	}
	if options.JSON {
		commands.Stdout.Write([]byte(commands.JSONText(output, true) + "\n"))
	} else {
		commands.Stdout.Write([]byte(output.Line + "\n"))
	}
	return nil
}

func writeStatusRows(ctx context.Context, services types.Services, options StatusOptions, caller CallerScope, orchID *string) error {
	agent, err := ResolveStatusAgent(ctx, commands.DaemonClientOf(services), options)
	if err != nil {
		return err
	}
	result, err := ReadStatusResult(ctx, commands.DaemonClientOf(services), options, caller, agent)
	if err != nil {
		return err
	}
	if options.JSON {
		rows := make([]any, len(result.Rows))
		for i, row := range result.Rows {
			rows[i] = FilterRowKeys(row, options.Hide.Columns)
		}
		commands.Stdout.Write([]byte(commands.JSONText(struct {
			Names any   `json:"names"`
			Rows  []any `json:"rows"`
		}{result.Names, rows}, true) + "\n"))
		return nil
	}
	settings, err := services.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	var footer *string
	if settings != nil {
		output, err := capacityLine(ctx, services, orchID, *settings)
		if err != nil {
			return err
		}
		footer = &output.Line
	}
	if shouldShowNoRows(options, result.Rows, caller.ID) {
		commands.Stdout.Write([]byte(FormatNoRowsMessage(NoRowsInfo{OtherLive: result.OtherLive, Roots: result.Roots})))
	} else {
		table := FormatStatusTable(result.FleetStatus, StatusTableOptions{All: options.All, Host: result.Host, CallerId: caller.ID, Human: options.Human, Columns: columnNames(options.Hide.Columns)})
		commands.Stdout.Write([]byte(table + "\n"))
	}
	if footer != nil {
		commands.Stdout.Write([]byte(*footer + "\n"))
	}
	return nil
}

func columnNames(columns map[string]struct{}) []string {
	result := make([]string, 0, len(columns))
	for column := range columns {
		result = append(result, column)
	}
	return result
}

func shouldShowNoRows(options StatusOptions, rows []StatusRow, callerID *string) bool {
	return (options.Agent == nil && !options.All && !OwnsLiveWorker(rows, callerID)) || len(rows) == 0
}

// CmdStatus prints the fleet's status, or its capacity.
func CmdStatus(ctx context.Context, services types.Services, options StatusOptions) error {
	caller, self, orchID, err := resolveCaller(ctx, services)
	if err != nil {
		return err
	}
	if options.All {
		if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
			return err
		}
	}
	if options.Capacity {
		return writeCapacityStatus(ctx, services, options, orchID)
	}
	return writeStatusRows(ctx, services, options, caller, orchID)
}
