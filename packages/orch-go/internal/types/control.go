package types

// ControlAction is a requested control effect for one live agent.
type ControlAction interface{ Kind() ControlActionKind }

// ControlActionKind identifies a control action shape.
type ControlActionKind string

const (
	ControlActionRun       ControlActionKind = "run"
	ControlActionMessage   ControlActionKind = "message"
	ControlActionAnswer    ControlActionKind = "answer"
	ControlActionModel     ControlActionKind = "model"
	ControlActionLifecycle ControlActionKind = "lifecycle"
	ControlActionAbort     ControlActionKind = "abort"
)

// ControlRun is a run action.
type ControlRun struct {
	Text string `json:"text"`
	Id   string `json:"id"`
}

func (ControlRun) Kind() ControlActionKind { return ControlActionRun }

// ControlMessage is a message action.
type ControlMessage struct {
	Text string `json:"text"`
	Id   string `json:"id"`
}

func (ControlMessage) Kind() ControlActionKind { return ControlActionMessage }

// ControlAnswer is an answer action.
type ControlAnswer struct {
	Text     string  `json:"text"`
	OptionId *string `json:"optionId"`
	Id       string  `json:"id"`
}

func (ControlAnswer) Kind() ControlActionKind { return ControlActionAnswer }

// ControlModel is a model action.
type ControlModel struct {
	Model string `json:"model"`
	Id    string `json:"id"`
}

func (ControlModel) Kind() ControlActionKind { return ControlActionModel }

// ControlLifecycle is a lifecycle action.
type ControlLifecycle struct {
	Verb LifecycleVerb `json:"verb"`
}

func (ControlLifecycle) Kind() ControlActionKind { return ControlActionLifecycle }

// ControlAbort is an abort action.
type ControlAbort struct{}

func (ControlAbort) Kind() ControlActionKind { return ControlActionAbort }

// ControlAck tells whether the caller should wait for an acknowledgement.
type ControlAck string

const (
	ControlAckExpected ControlAck = "expected"
	ControlAckEcho     ControlAck = "echo"
	ControlAckNone     ControlAck = "none"
)

// Valid reports whether the acknowledgement mode is valid.
func (v ControlAck) Valid() bool {
	return v == ControlAckExpected || v == ControlAckEcho || v == ControlAckNone
}

// WriteAck describes the acknowledgement or queued status of one write.
type WriteAck string

const (
	WriteAckExpected WriteAck = "expected"
	WriteAckEcho     WriteAck = "echo"
	WriteAckNone     WriteAck = "none"
	WriteAckQueued   WriteAck = "queued"
)

// Valid reports whether the write acknowledgement is valid.
func (v WriteAck) Valid() bool {
	return v == WriteAckExpected || v == WriteAckEcho || v == WriteAckNone || v == WriteAckQueued
}

// DeliveryAcks lists the acknowledgement results one write can report.
var DeliveryAcks = [...]DeliveryAck{DeliveryAckQueued, DeliveryAckSent}

// DeliveryAck describes what the sender of one write learns.
type DeliveryAck string

const (
	DeliveryAckQueued DeliveryAck = "queued"
	DeliveryAckSent   DeliveryAck = "sent"
)

// Valid reports whether the delivery acknowledgement is valid.
func (v DeliveryAck) Valid() bool { return v == DeliveryAckQueued || v == DeliveryAckSent }

// ControlBoundaryOutcome is the outcome of a control boundary.
type ControlBoundaryOutcome interface {
	Kind() ControlBoundaryOutcomeKind
}

// ControlBoundaryOutcomeKind identifies a boundary outcome shape.
type ControlBoundaryOutcomeKind string

const (
	ControlBoundaryInvoke ControlBoundaryOutcomeKind = "invoke"
	ControlBoundaryAnswer ControlBoundaryOutcomeKind = "answer"
)

// ControlBoundaryInvokeOutcome invokes a control action with an acknowledgement mode.
type ControlBoundaryInvokeOutcome struct {
	Ack ControlAck `json:"ack"`
}

func (ControlBoundaryInvokeOutcome) Kind() ControlBoundaryOutcomeKind { return ControlBoundaryInvoke }

// ControlBoundaryAnswerOutcome answers without invoking a control action.
type ControlBoundaryAnswerOutcome struct {
	Text   string `json:"text"`
	Reason string `json:"reason"`
}

func (ControlBoundaryAnswerOutcome) Kind() ControlBoundaryOutcomeKind { return ControlBoundaryAnswer }
