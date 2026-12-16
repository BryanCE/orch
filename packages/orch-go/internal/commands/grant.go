package commands

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// Approve actions an agent asked for and was refused.
//
// With a signer set, approving is signing: garm shows the action from the
// bytes it signs and asks for the PIN on this terminal, and orchd records the
// approval only when the signature verifies. With none set, the gate is the
// terminal: an agent reaches orch through a pipe and cannot answer a prompt on
// one, so an answer here is evidence a human was present. Either way a
// non-interactive run refuses instead of defaulting to yes. The request id is
// NOT a secret and is not what makes this safe: it is printed to the agent too,
// and its job is to bind an answer to one exact action.

// listedRequest is one request waiting for approval, here or on a linked host.
type listedRequest = orchd.ListedGrantRequest

// confirmFunc asks the human a yes or no question. An error is a cancelled prompt.
type confirmFunc func(message string, initialValue bool) (bool, error)

// grantTerminal is the terminal `orch grant` asks its questions on.
type grantTerminal struct {
	// IsTerminal says whether stdin is a terminal.
	IsTerminal func() bool
	Confirm    confirmFunc
}

// ConfirmOn asks a yes or no question and reads one line from stdin.
func ConfirmOn(out *output.Output, stdin *os.File, message string, initialValue bool) (bool, error) {
	suffix := " [y/N] "
	if initialValue {
		suffix = " [Y/n] "
	}
	out.Print(message + suffix)
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && line == "" {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	if answer == "" {
		return initialValue, nil
	}
	return answer == "y" || answer == "yes", nil
}

// GrantTerminalOn is the terminal a grant is approved on, read from stdin.
func GrantTerminalOn(out *output.Output, stdin *os.File) grantTerminal {
	return grantTerminal{
		IsTerminal: func() bool { return util.IsTerminal(stdin) },
		Confirm: func(message string, initialValue bool) (bool, error) {
			return ConfirmOn(out, stdin, message, initialValue)
		},
	}
}

// shownRequest returns a request as the human reads it, with the linked host it waits on when it is not this one.
func shownRequest(request listedRequest) string {
	text := policy.RenderGrantRequest(orchd.GrantRequest{Id: request.Id, Kind: request.Kind, Params: request.Params, RequestedAt: request.RequestedAt, RequestedBy: request.RequestedBy})
	if !request.Host.Set {
		return text
	}
	return fmt.Sprintf("%s\n    %-10s %s", text, "on host", request.Host.Value)
}

func listRequests(out *output.Output, requests []listedRequest) {
	out.Print(fmt.Sprintf("\n%s awaiting approval:\n\n", util.CountOf(float64(len(requests)), "request")))
	for _, request := range requests {
		out.Print(shownRequest(request) + "\n\n")
	}
}

// approve approves `request`: with a signature when a signer is set, else by the answer just given.
func approve(ctx context.Context, out *output.Output, client types.DaemonClient, request listedRequest, signed bool) (orchd.Optional[float64], error) {
	if !signed {
		answer, err := WriteRpc(ctx, out, client, wire.GrantCall(wire.GrantParams{Target: request.Id, Decision: orchd.GrantDecision("approve")}), types.WriteGovernance{}, nil)
		if err != nil {
			return orchd.Optional[float64]{}, err
		}
		return answer.ExpiresAt, nil
	}
	expiresAt, err := signGrant(ctx, out, client, request.Id, run.Exec)
	if err != nil {
		return orchd.Optional[float64]{}, refusal.Die(fmt.Sprintf("grant %s is not approved: %s", request.Id, err.Error()))
	}
	expiry := float64(expiresAt)
	return orchd.Some(expiry), nil
}

func reviewRequest(ctx context.Context, out *output.Output, client types.DaemonClient, terminal grantTerminal, request listedRequest, signed bool, clock func() time.Time) error {
	out.Print("\n" + shownRequest(request) + "\n\n")
	answer, err := terminal.Confirm("Approve this exact action?", false)
	if err != nil || !answer {
		if _, err := WriteRpc(ctx, out, client, wire.GrantCall(wire.GrantParams{Target: request.Id, Decision: orchd.GrantDecision("deny")}), types.WriteGovernance{}, nil); err != nil {
			return err
		}
		out.Print("denied " + request.Id + ".\n")
		return nil
	}
	expiresAt, err := approve(ctx, out, client, request, signed)
	if err != nil {
		return err
	}
	now := types.Millis(clock())
	if !expiresAt.Set {
		expiresAt = orchd.Some(now)
	}
	minutes := int64(jsRound((expiresAt.Value - now) / units.MSPerMinute))
	out.Print(fmt.Sprintf("granted %s - one use, expires in %dm. The agent may now retry that exact command.\n", request.Id, minutes))
	return nil
}

func askGrantTest(ctx context.Context, out *output.Output, client types.DaemonClient, test orchd.Optional[string]) (wire.GrantTestResult, error) {
	return WriteRpc(ctx, out, client, wire.GrantTestCall(wire.GrantTestParams{Test: test}), types.WriteGovernance{}, nil)
}

// testSignature signs a request that approves nothing, then has orchd use it once as it uses a real grant.
func testSignature(ctx context.Context, out *output.Output, client types.DaemonClient, terminal grantTerminal) error {
	if !terminal.IsTerminal() {
		return refusal.Die("orch grant test asks for your PIN: run it in your own terminal.")
	}
	started, err := startGrantTest(ctx, out, client)
	if err != nil {
		return err
	}
	out.Print(fmt.Sprintf("Testing your %s signer. garm asks for your PIN; this approves nothing.\n", started.Signer))
	if _, err := signGrant(ctx, out, client, started.RequestId, run.Exec); err != nil {
		return refusal.Die("✗ your signature was not accepted: " + err.Error())
	}
	out.Print("✓ orchd checked your signature against your key\n")
	accepted, err := useGrantTest(ctx, out, client, started)
	if err != nil {
		return err
	}
	if !accepted {
		return refusal.Die("✗ orchd took your signature but refused the approval when it came to use it: report this, it is a bug in orch.")
	}
	out.Print("✓ the signed approval was used once, as a real grant is\n")
	out.Print(fmt.Sprintf("Your %s signer works.\n", started.Signer))
	return nil
}

// startGrantTest asks orchd for the test request and returns it once orchd has started it.
func startGrantTest(ctx context.Context, out *output.Output, client types.DaemonClient) (orchd.GrantTestResultAsked, error) {
	asked, err := askGrantTest(ctx, out, client, orchd.Optional[string]{})
	if err != nil {
		return orchd.GrantTestResultAsked{}, err
	}
	variant, err := asked.Variant()
	if err != nil {
		return orchd.GrantTestResultAsked{}, err
	}
	switch started := variant.(type) {
	case orchd.GrantTestResultAsked:
		return started, nil
	case orchd.GrantTestResultUsed:
	}
	return orchd.GrantTestResultAsked{}, refusal.Die("orchd did not start the test: run orch grant test again.")
}

// useGrantTest has orchd use the signed test approval once, and reports whether it was accepted.
func useGrantTest(ctx context.Context, out *output.Output, client types.DaemonClient, started orchd.GrantTestResultAsked) (bool, error) {
	usedAnswer, err := askGrantTest(ctx, out, client, orchd.Some(started.Test))
	if err != nil {
		return false, err
	}
	variant, err := usedAnswer.Variant()
	if err != nil {
		return false, err
	}
	switch used := variant.(type) {
	case orchd.GrantTestResultUsed:
		return used.Accepted, nil
	case orchd.GrantTestResultAsked:
		return false, fmt.Errorf("grant-test: unexpected state kind %q after the signature", orchd.GrantTestResultKindAsked)
	}
	return false, nil
}

// waitingRequests returns the requests waiting for the human, here and on the linked hosts; a host that did not answer is named.
func waitingRequests(ctx context.Context, out *output.Output, client types.DaemonClient) ([]listedRequest, error) {
	listed, err := ReadRpc(ctx, out, client, wire.GrantsCall(), nil)
	if err != nil {
		return nil, err
	}
	for _, missed := range listed.Unreachable {
		client.Logger.Warn("grant.host-unreachable", orchlog.Text("host", missed.Host), orchlog.Text("reason", missed.Reason))
	}
	requests := make([]listedRequest, len(listed.Requests))
	for i, request := range listed.Requests {
		requests[i] = listedRequest(request)
	}
	return requests, nil
}

// requestsToReview returns the requests to review on this terminal: the one named, or every one.
func requestsToReview(out *output.Output, terminal grantTerminal, requests []listedRequest, requested *string) ([]listedRequest, error) {
	if !terminal.IsTerminal() {
		listRequests(out, requests)
		return nil, refusal.Die("approving needs a terminal: open one and run 'orch grant <id>' yourself. No flag answers this prompt.")
	}
	if requested == nil {
		return requests, nil
	}
	for _, request := range requests {
		if request.Id == *requested {
			return []listedRequest{request}, nil
		}
	}
	return nil, refusal.Die(fmt.Sprintf("no pending request %s; 'orch grant list' shows what is waiting.", *requested))
}

// reviewRequests reviews each request in turn, signing each approval when a signer is set.
func reviewRequests(ctx context.Context, out *output.Output, client types.DaemonClient, terminal grantTerminal, requests []listedRequest, clock func() time.Time) error {
	signing, err := CurrentSigning(ctx, out, client)
	if err != nil {
		return refusal.Die(err.Error())
	}
	// Not chosen: orchd refuses the plain approval and says to choose.
	signed := signing != nil && SigningKind(signing) != "orch"
	for _, request := range requests {
		if err := reviewRequest(ctx, out, client, terminal, request, signed, clock); err != nil {
			return err
		}
	}
	return nil
}

// CmdGrant approves, lists or tests the actions agents asked for and were refused.
func CmdGrant(ctx context.Context, out *output.Output, services types.Services, args []string, terminal grantTerminal) error {
	invocation, err := ParseCommand("grant", args)
	if err != nil {
		return err
	}
	client := DaemonClientOf(services)
	name := invocation.Command.Name
	positional := invocation.Positional
	usage := cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	if name == "test" {
		if len(positional) > 0 {
			return usage
		}
		return testSignature(ctx, out, client, terminal)
	}
	limit := 1
	if name == "list" {
		limit = 0
	}
	if len(positional) > limit {
		return usage
	}
	requests, err := waitingRequests(ctx, out, client)
	if err != nil {
		return err
	}
	if len(requests) == 0 {
		out.Print("No requests are awaiting approval.\n")
		return nil
	}
	if name == "list" {
		listRequests(out, requests)
		return nil
	}
	var requested *string
	if len(positional) > 0 {
		requested = &positional[0]
	}
	toReview, err := requestsToReview(out, terminal, requests, requested)
	if err != nil {
		return err
	}
	return reviewRequests(ctx, out, client, terminal, toReview, services.Now)
}
