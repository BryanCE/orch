//go:build windows

package backends

import (
	"os"
)

func signalValue(signal string) os.Signal {
	if signal == "SIGKILL" || signal == "SIGTERM" {
		return os.Kill
	}
	return os.Interrupt
}
