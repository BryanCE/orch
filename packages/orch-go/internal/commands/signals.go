package commands

import (
	"os"
	"os/signal"
	"syscall"
)

// TerminationSignals returns a channel notified on interrupt and termination signals.
func TerminationSignals() (chan os.Signal, func()) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	return signals, func() { signal.Stop(signals) }
}
