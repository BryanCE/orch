package held

var HeldPid = heldPid

type HeldHandle = heldHandle
type HeldBackend = heldBackend

const HeldRecordingExistingAgent = heldRecordingExistingAgent
const HeldRecordingNewAgent = heldRecordingNewAgent

var HeldLaunchEnv = heldLaunchEnv

func (v HeldRecording) Valid() bool { return v.valid() }
