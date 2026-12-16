package acp

import (
	"context"

	acpgo "github.com/BryanCE/orch/packages/acp-go"
)

type AcpOpenLoad = acpOpenLoad
type AcpOpenResume = acpOpenResume
type AcpSessionHandlers = acpSessionHandlers

var NewAcpEntryBuilder = newAcpEntryBuilder
var OpenAcpSession = openAcpSession
var OptionKind = optionKind
var RawText = rawText
var SelectValues = selectValues
var SelectedValue = selectedValue

type AcpSession = acpSession

var OutcomeOf = outcomeOf

func (o acpOffer) Close() bool { return o.close }

func (s *acpSession) Prompt(ctx context.Context, text string) (acpgo.StopReason, error) {
	return s.prompt(ctx, text)
}

func (s *acpSession) Cancel(ctx context.Context) error { return s.cancel(ctx) }

func (s *acpSession) SetMode(ctx context.Context, modeID string) error {
	return s.setMode(ctx, modeID)
}

func (s *acpSession) Renew(ctx context.Context) (string, error) { return s.renew(ctx) }

func (s *acpSession) Close(ctx context.Context) error { return s.close(ctx) }
