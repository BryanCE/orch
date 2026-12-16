package processplace_test

type fakeProcessProbe struct{}

func (fakeProcessProbe) IsAlive(int) bool              { return false }
func (fakeProcessProbe) StartToken(int) (string, bool) { return "", false }

// The wire shapes the TypeScript places marshal to: each place carries its kind as a field, which the
// Go places carry as a method.

// agentPlaceArg is an agent place as the TypeScript call passed it, read back into the Go place it names.

// sameOrError records a Go error the way the TypeScript call recorded its thrown error.

// checkCall runs the Go function a TypeScript call names, over the arguments that call recorded, and
// compares its result with what the TypeScript function returned.

// checkPlacementCall runs a placement call, the Go function a TypeScript placement call names, and compares it.
// It reports false for a call that is not a placement call.

// checkLivenessCall runs a liveness call, the Go function a TypeScript liveness call names, and compares it.
// It reports false for a call that is not a liveness call.

// seedParityStore writes the agents, host binding and process the TypeScript parity script expects into a
// new Go store at dir, then closes it.
