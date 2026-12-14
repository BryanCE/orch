package policy

import (
	"os"
	"regexp"
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var memAvailableLine = regexp.MustCompile(`(?m)^MemAvailable:[` + js.SpaceClass + `]+(\d+)[` + js.SpaceClass + `]+kB$`)

// AvailableMemoryMb reports the memory this machine can still give a new agent, in MiB.
func AvailableMemoryMb() int64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err == nil {
		match := memAvailableLine.FindSubmatch(data)
		if len(match) == 2 {
			kib, parseErr := strconv.ParseInt(string(match[1]), 10, 64)
			if parseErr == nil {
				return kib / 1024
			}
		}
	}
	return freeMemoryMb()
}

// MemoryRefusal explains why a spawn would push the machine under fleet.min_free_memory_mb, or nil when it fits.
func MemoryRefusal(settings types.OrchSettings, availableMb int64) *string {
	floor := settings.Fleet.MinFreeMemoryMB
	if availableMb >= floor {
		return nil
	}
	message := "only " + strconv.FormatInt(availableMb, 10) + " MiB of memory is available, under fleet.min_free_memory_mb (" + strconv.FormatInt(floor, 10) + " MiB). Close agents you no longer need (orch close <name>), then spawn again."
	return &message
}

// FormatMemoryLine returns the memory part of the capacity line.
func FormatMemoryLine(settings types.OrchSettings, availableMb int64) string {
	low := ""
	if availableMb < settings.Fleet.MinFreeMemoryMB {
		low = " LOW: spawns refused"
	}
	return "memory " + strconv.FormatInt(availableMb, 10) + "/" + strconv.FormatInt(settings.Fleet.MinFreeMemoryMB, 10) + " MiB available/floor" + low
}
