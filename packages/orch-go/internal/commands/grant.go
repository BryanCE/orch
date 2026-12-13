package commands

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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

// ListedRequest is one request waiting for approval, here or on a linked host.
type ListedRequest struct {
	Host        *string           `json:"host"`
	Id          string            `json:"id"`
	Kind        orchd.GrantKind   `json:"kind"`
	Params      map[string]string `json:"params"`
	RequestedAt float64           `json:"requestedAt"`
	RequestedBy *string           `json:"requestedBy"`
}

// ConfirmFunc asks the human a yes or no question. An error is a cancelled prompt.
type ConfirmFunc func(message string, initialValue bool) (bool, error)

// GrantTerminal is the terminal `orch grant` asks its questions on.
type GrantTerminal struct {
	// IsTerminal says whether stdin is a terminal.
	IsTerminal func() bool
	Confirm    ConfirmFunc
}

// StdinIsTerminal says whether stdin is a terminal.
func StdinIsTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// ConfirmOnTerminal asks a yes or no question on stdin and reads one line.
func ConfirmOnTerminal(message string, initialValue bool) (bool, error) {
	suffix := " [y/N] "
	if initialValue {
		suffix = " [Y/n] "
	}
	fmt.Fprint(os.Stdout, message+suffix)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	if answer == "" {
		return initialValue, nil
	}
	return answer == "y" || answer == "yes", nil
}

// DefaultGrantTerminal is the process's own terminal.
func DefaultGrantTerminal() GrantTerminal {
	return GrantTerminal{IsTerminal: StdinIsTerminal, Confirm: ConfirmOnTerminal}
}

func writeLine(text string) { fmt.Fprintln(os.Stdout, text) }

// shownRequest returns a request as the human reads it, with the linked host it waits on when it is not this one.
func shownRequest(request ListedRequest) string {
	text := policy.RenderGrantRequest(orchd.GrantRequest{Id: request.Id, Kind: request.Kind, Params: request.Params, RequestedAt: request.RequestedAt, RequestedBy: request.RequestedBy})
	if request.Host == nil {
		return text
	}
	return fmt.Sprintf("%s\n    %-10s %s", text, "on host", *request.Host)
}

func listRequests(requests []ListedRequest) {
	writeLine(fmt.Sprintf("\n%s awaiting approval:\n", util.CountOf(float64(len(requests)), "request")))
	for _, request := range requests {
		writeLine(shownRequest(request) + "\n")
	}
}

// grantAnswer is what orchd answers an approval with.
type grantAnswer struct {
	ExpiresAt *float64 `json:"expiresAt"`
}

// approve approves `request`: with a signature when a signer is set, else by the answer just given.
func approve(ctx context.Context, client types.DaemonClient, request ListedRequest, signed bool) (*float64, error) {
	if !signed {
		answer, err := WriteRpc[grantAnswer](ctx, client, "grant", wire.GrantParams{Target: request.Id, Decision: orchd.GrantDecision("approve")}, types.WriteGovernance{}, nil)
		if err != nil {
			return nil, err
		}
		return answer.ExpiresAt, nil
	}
	expiresAt, err := SignGrant(ctx, client, request.Id, run.Exec)
	if err != nil {
		return nil, Die(fmt.Sprintf("grant %s is not approved: %s", request.Id, util.ErrorMessage(err)))
	}
	expiry := float64(expiresAt)
	return &expiry, nil
}

func reviewRequest(ctx context.Context, client types.DaemonClient, terminal GrantTerminal, request ListedRequest, signed bool) error {
	writeLine("\n" + shownRequest(request) + "\n")
	answer, err := terminal.Confirm("Approve this exact action?", false)
	if err != nil || !answer {
		if _, err := WriteRpc[grantAnswer](ctx, client, "grant", wire.GrantParams{Target: request.Id, Decision: orchd.GrantDecision("deny")}, types.WriteGovernance{}, nil); err != nil {
			return err
		}
		writeLine("denied " + request.Id + ".")
		return nil
	}
	expiresAt, err := approve(ctx, client, request, signed)
	if err != nil {
		return err
	}
	now := float64(time.Now().UnixMilli())
	if expiresAt == nil {
		expiresAt = &now
	}
	minutes := int64(jsRound((*expiresAt - now) / units.MSPerMinute))
	writeLine(fmt.Sprintf("granted %s - one use, expires in %dm. The agent may now retry that exact command.", request.Id, minutes))
	return nil
}

// grantTestAnswer is what orchd answers a grant-test ask with.
type grantTestAnswer struct {
	State     string  `json:"state"`
	Signer    string  `json:"signer"`
	RequestId string  `json:"requestId"`
	Test      *string `json:"test"`
	Accepted  bool    `json:"accepted"`
}

func askGrantTest(ctx context.Context, client types.DaemonClient, test *string) (grantTestAnswer, error) {
	return WriteRpc[grantTestAnswer](ctx, client, "grant-test", wire.GrantTestParams{Test: test}, types.WriteGovernance{}, nil)
}

// testSignature signs a request that approves nothing, then has orchd use it once as it uses a real grant.
func testSignature(ctx context.Context, client types.DaemonClient, terminal GrantTerminal) error {
	if !terminal.IsTerminal() {
		return Die("orch grant test asks for your PIN: run it in your own terminal.")
	}
	asked, err := askGrantTest(ctx, client, nil)
	if err != nil {
		return err
	}
	if asked.State != "asked" {
		return Die("orchd did not start the test: run orch grant test again.")
	}
	writeLine(fmt.Sprintf("Testing your %s signer. garm asks for your PIN; this approves nothing.", asked.Signer))
	if _, err := SignGrant(ctx, client, asked.RequestId, run.Exec); err != nil {
		return Die("✗ your signature was not accepted: " + util.ErrorMessage(err))
	}
	writeLine("✓ orchd checked your signature against your key")
	used, err := askGrantTest(ctx, client, asked.Test)
	if err != nil {
		return err
	}
	if used.State != "used" || !used.Accepted {
		return Die("✗ orchd took your signature but refused the approval when it came to use it: report this, it is a bug in orch.")
	}
	writeLine("✓ the signed approval was used once, as a real grant is")
	writeLine(fmt.Sprintf("Your %s signer works.", asked.Signer))
	return nil
}

// waitingRequests returns the requests waiting for the human, here and on the linked hosts; a host that did not answer is named.
func waitingRequests(ctx context.Context, client types.DaemonClient) ([]ListedRequest, error) {
	listed, err := ReadRpc[wire.GrantsResult](ctx, client, "grants", nil, nil)
	if err != nil {
		return nil, err
	}
	for _, missed := range listed.Unreachable {
		host, _ := json.Marshal(missed.Host)
		reason, _ := json.Marshal(missed.Reason)
		client.Logger.Warn("grant.host-unreachable", map[string]types.LogValue{"host": types.LogValue(host), "reason": types.LogValue(reason)}, nil)
	}
	requests := make([]ListedRequest, len(listed.Requests))
	for i, request := range listed.Requests {
		requests[i] = ListedRequest(request)
	}
	return requests, nil
}

// requestsToReview returns the requests to review on this terminal: the one named, or every one.
func requestsToReview(terminal GrantTerminal, requests []ListedRequest, requested *string) ([]ListedRequest, error) {
	if !terminal.IsTerminal() {
		listRequests(requests)
		return nil, Die("approving needs a terminal: open one and run 'orch grant <id>' yourself. No flag answers this prompt.")
	}
	if requested == nil {
		return requests, nil
	}
	for _, request := range requests {
		if request.Id == *requested {
			return []ListedRequest{request}, nil
		}
	}
	return nil, Die(fmt.Sprintf("no pending request %s; 'orch grant list' shows what is waiting.", *requested))
}

// reviewRequests reviews each request in turn, signing each approval when a signer is set.
func reviewRequests(ctx context.Context, client types.DaemonClient, terminal GrantTerminal, requests []ListedRequest) error {
	signing, err := CurrentSigning(ctx, client)
	if err != nil {
		return Die(util.ErrorMessage(err))
	}
	// Not chosen: orchd refuses the plain approval and says to choose.
	signed := signing != nil && SigningKind(signing) != "orch"
	for _, request := range requests {
		if err := reviewRequest(ctx, client, terminal, request, signed); err != nil {
			return err
		}
	}
	return nil
}

// CmdGrant approves, lists or tests the actions agents asked for and were refused.
func CmdGrant(ctx context.Context, services types.Services, args []string, terminal GrantTerminal) error {
	invocation, err := ParseCommand("grant", args)
	if err != nil {
		return err
	}
	client := DaemonClientOf(services)
	name := invocation.Command.Name
	positional := invocation.Positional
	usage := cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	if name == "test" {
		if len(positional) > 0 {
			return usage
		}
		return testSignature(ctx, client, terminal)
	}
	limit := 1
	if name == "list" {
		limit = 0
	}
	if len(positional) > limit {
		return usage
	}
	requests, err := waitingRequests(ctx, client)
	if err != nil {
		return err
	}
	if len(requests) == 0 {
		writeLine("No requests are awaiting approval.")
		return nil
	}
	if name == "list" {
		listRequests(requests)
		return nil
	}
	var requested *string
	if len(positional) > 0 {
		requested = &positional[0]
	}
	toReview, err := requestsToReview(terminal, requests, requested)
	if err != nil {
		return err
	}
	return reviewRequests(ctx, client, terminal, toReview)
}
