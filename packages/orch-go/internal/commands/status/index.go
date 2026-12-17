package status

import (
	"context"
	"errors"
	"io"

	"github.com/BryanCE/orch/packages/orch-go/internal/output"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// capacityMemory is the memory the capacity line weighed: what is free, and the floor orch keeps.
type capacityMemory struct {
	AvailableMb int64 `json:"availableMb"`
	FloorMb     int64 `json:"floorMb"`
}

// capacityOutput is what the capacity line is made of.
type capacityOutput struct {
	Capacity wire.CapacityResult `json:"capacity"`
	Memory   capacityMemory      `json:"memory"`
	line     string              `json:"-"`
}

// fleetCapacityOf reads orchd's held capacity as the policy measures it, field by field.
func fleetCapacityOf(capacity wire.CapacityResult) policy.FleetCapacity {
	var fleet policy.FleetCapacity
	if capacity.Packs != nil {
		fleet.Packs = make([]policy.CapacityPack, 0, len(capacity.Packs))
		for _, pack := range capacity.Packs {
			fleet.Packs = append(fleet.Packs, policy.CapacityPack{Root: policy.CapacityRoot{Id: pack.Root.Id, Name: pack.Root.Name}, Used: pack.Used, Cap: pack.Cap})
		}
	}
	if capacity.Spaces != nil {
		fleet.Spaces = make([]policy.CapacitySpace, 0, len(capacity.Spaces))
		for _, space := range capacity.Spaces {
			fleet.Spaces = append(fleet.Spaces, policy.CapacitySpace{Name: space.Name, Used: space.Used, Cap: space.Cap})
		}
	}
	fleet.Total = policy.CapacityTotal{Host: capacity.Total.Host, Used: capacity.Total.Used, Cap: capacity.Total.Cap}
	return fleet
}

// capacityLine is the capacity line, from orchd's held capacity.
func capacityLine(ctx context.Context, out *output.Output, services types.Services, orchID orchd.Optional[string], settings types.OrchSettings) (capacityOutput, error) {
	capacity, err := commands.ReadRpc(ctx, out, commands.DaemonClientOf(services), wire.CapacityCall(wire.CapacityParams{}), nil)
	if err != nil {
		return capacityOutput{}, err
	}
	availableMb := policy.AvailableMemoryMb()
	fleetCapacity := fleetCapacityOf(capacity)
	return capacityOutput{
		Capacity: capacity,
		Memory:   capacityMemory{AvailableMb: availableMb, FloorMb: settings.Fleet.MinFreeMemoryMB},
		line:     policy.FormatCapacityLine(fleetCapacity, orchID) + " - " + policy.FormatMemoryLine(settings, availableMb),
	}, nil
}

func resolveCaller(ctx context.Context, out *output.Output, services types.Services) (callerScope, commands.CallerSelf, orchd.Optional[string], error) {
	if err := client.EnsureDaemonOrWarn(ctx, services.Now, services.Settings, services.Getenv, services.Environ, services.Start, services.OrchDir, services.Logger, out); err != nil {
		return callerScope{}, commands.CallerSelf{}, orchd.Optional[string]{}, err
	}
	if err := commands.RegisterCaller(ctx, out, commands.DaemonClientOf(services)); err != nil {
		return callerScope{}, commands.CallerSelf{}, orchd.Optional[string]{}, err
	}
	self, err := commands.WhoAmI(ctx, out, commands.DaemonClientOf(services))
	if err != nil {
		return callerScope{}, commands.CallerSelf{}, orchd.Optional[string]{}, err
	}
	return callerScopeOf(self), self, self.Id, nil
}

func writeCapacityStatus(ctx context.Context, out *output.Output, services types.Services, options statusOptions, orchID orchd.Optional[string]) error {
	settings, err := services.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	if settings == nil {
		return errors.New("capacity unavailable: settings.json does not exist")
	}
	output, err := capacityLine(ctx, out, services, orchID, *settings)
	if err != nil {
		return err
	}
	if options.JSON {
		return writeStdout(out, orchjson.Text(orchd.StatusCapacityOutput{
			Capacity: output.Capacity,
			Memory: orchd.StatusMemory{
				AvailableMb: float64(output.Memory.AvailableMb),
				FloorMb:     float64(output.Memory.FloorMb),
			},
		}, true)+"\n")
	}
	return writeStdout(out, output.line+"\n")
}

func writeStatusRows(ctx context.Context, out *output.Output, services types.Services, options statusOptions, caller callerScope, orchID orchd.Optional[string]) error {
	agent, err := resolveStatusAgent(ctx, out, commands.DaemonClientOf(services), options)
	if err != nil {
		return err
	}
	result, err := readStatusResult(ctx, out, commands.DaemonClientOf(services), options, caller, agent)
	if err != nil {
		return err
	}
	if options.JSON {
		return writeStdout(out, statusJSONText(result.Names, result.Rows, options.Hide.Columns)+"\n")
	}
	settings, err := services.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	var footer *string
	if settings != nil {
		output, err := capacityLine(ctx, out, services, orchID, *settings)
		if err != nil {
			return err
		}
		footer = &output.line
	}
	if shouldShowNoRows(options, result.Rows, caller.ID) {
		if err := writeStdout(out, formatNoRowsMessage(noRowsInfo{OtherLive: result.OtherLive, Roots: result.Roots})); err != nil {
			return err
		}
	} else {
		table := formatStatusTable(result.FleetStatus, statusTableOptions{All: options.All, Host: result.host, CallerId: caller.ID, Human: options.Human, Columns: columnNames(options.Hide.Columns), Now: types.Millis(services.Now())})
		if err := writeStdout(out, table+"\n"); err != nil {
			return err
		}
	}
	if footer != nil {
		return writeStdout(out, *footer+"\n")
	}
	return nil
}

func writeStdout(out *output.Output, text string) error {
	written, err := out.Write([]byte(text))
	if err != nil {
		return err
	}
	if written != len(text) {
		return io.ErrShortWrite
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

func shouldShowNoRows(options statusOptions, rows []statusRow, callerID orchd.Optional[string]) bool {
	return (!options.Agent.Set && !options.All && !ownsLiveWorker(rows, callerID)) || len(rows) == 0
}

// cmdStatus prints the fleet's status, or its capacity.
func cmdStatus(ctx context.Context, out *output.Output, services types.Services, options statusOptions) error {
	caller, self, orchID, err := resolveCaller(ctx, out, services)
	if err != nil {
		return err
	}
	if options.All {
		if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
			return err
		}
	}
	if options.Capacity {
		return writeCapacityStatus(ctx, out, services, options, orchID)
	}
	return writeStatusRows(ctx, out, services, options, caller, orchID)
}
