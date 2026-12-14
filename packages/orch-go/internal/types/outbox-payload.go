package types

import (
	"encoding/json"
	"fmt"
)

// OutboxPayload is what one outbox write asks an agent to do. It is closed: only the payloads below
// implement it, so a write the outbox cannot read back does not compile.
type OutboxPayload interface {
	outboxAction() string
}

// OutboxActionOf is the action an outbox payload asks for.
func OutboxActionOf(payload OutboxPayload) string { return payload.outboxAction() }

// DispatchPayload is work for an agent: a task.
type DispatchPayload struct {
	Text string
}

// MessagePayload is a message to an agent from another.
type MessagePayload struct {
	From   string
	Sender string
	Text   string
}

// AnswerPayload is the answer to a question an agent asked. OptionID is the option picked, or nil.
type AnswerPayload struct {
	Text       string
	QuestionID string
	OptionID   *string
}

// ModelPayload changes an agent's model.
type ModelPayload struct {
	Model string
}

// AbortPayload stops the run an agent is in.
type AbortPayload struct{}

func (DispatchPayload) outboxAction() string { return "dispatch" }
func (MessagePayload) outboxAction() string  { return "message" }
func (AnswerPayload) outboxAction() string   { return "answer" }
func (ModelPayload) outboxAction() string    { return "model" }
func (AbortPayload) outboxAction() string    { return "abort" }

func (p DispatchPayload) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Action string `json:"action"`
		Text   string `json:"text"`
	}{p.outboxAction(), p.Text})
}

func (p MessagePayload) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Action string `json:"action"`
		From   string `json:"from"`
		Sender string `json:"sender"`
		Text   string `json:"text"`
	}{p.outboxAction(), p.From, p.Sender, p.Text})
}

func (p AnswerPayload) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Action     string  `json:"action"`
		Text       string  `json:"text"`
		QuestionID string  `json:"questionId"`
		OptionID   *string `json:"optionId"`
	}{p.outboxAction(), p.Text, p.QuestionID, p.OptionID})
}

func (p ModelPayload) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Action string `json:"action"`
		Model  string `json:"model"`
	}{p.outboxAction(), p.Model})
}

func (p AbortPayload) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Action string `json:"action"`
	}{p.outboxAction()})
}

// DecodeOutboxPayload reads the payload of an outbox row. It refuses a payload no kind above writes: an unknown
// action, or a field the kind requires that is missing or not what it should be.
func DecodeOutboxPayload(raw []byte) (OutboxPayload, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("outbox payload is not an object: %w", err)
	}
	var action string
	if json.Unmarshal(fields["action"], &action) != nil {
		return nil, fmt.Errorf("outbox payload has no action")
	}
	text := func(key string) (string, error) {
		var value string
		if raw, present := fields[key]; !present || json.Unmarshal(raw, &value) != nil {
			return "", fmt.Errorf("outbox %s payload has no %s", action, key)
		}
		return value, nil
	}
	switch action {
	case "dispatch":
		body, err := text("text")
		return DispatchPayload{Text: body}, err
	case "message":
		return decodeMessage(text)
	case "answer":
		return decodeAnswer(fields, text)
	case "model":
		model, err := text("model")
		return ModelPayload{Model: model}, err
	case "abort":
		return AbortPayload{}, nil
	}
	return nil, fmt.Errorf("outbox payload has an unknown action %q", action)
}

func decodeMessage(text func(string) (string, error)) (OutboxPayload, error) {
	body, err := text("text")
	if err != nil {
		return nil, err
	}
	from, err := text("from")
	if err != nil {
		return nil, err
	}
	sender, err := text("sender")
	return MessagePayload{From: from, Sender: sender, Text: body}, err
}

func decodeAnswer(fields map[string]json.RawMessage, text func(string) (string, error)) (OutboxPayload, error) {
	body, err := text("text")
	if err != nil {
		return nil, err
	}
	question, err := text("questionId")
	if err != nil {
		return nil, err
	}
	var option *string
	if raw, present := fields["optionId"]; !present || json.Unmarshal(raw, &option) != nil {
		return nil, fmt.Errorf("outbox answer payload has no optionId")
	}
	return AnswerPayload{Text: body, QuestionID: question, OptionID: option}, nil
}
