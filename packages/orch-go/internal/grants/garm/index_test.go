package garm_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const pinSigning = `{"state":"signer","signer":"pin","key_name":"primary","key":{"signer":"primary","algorithm":"ecdsa-p256-sha256","public_key":"PUB","always_verified":false}}`

// answers returns a Recorder that answers each call with the next reply, and fails the test when
// the code makes more calls than there are replies.
func answers(t *testing.T, replies ...string) *run.Recorder {
	t.Helper()
	next := 0
	return &run.Recorder{Reply: func(run.Command) ([]byte, error) {
		if next >= len(replies) {
			t.Fatalf("unexpected call %d", next+1)
		}
		reply := replies[next]
		next++
		return []byte(reply), nil
	}}
}

// guardFor is garm as orch reaches it for /orch, with the runner.
func guardFor(runner run.Runner) garm.Client {
	return garm.GarmOf(types.OrchDir("/orch"), types.GrantSettings{KeyName: "garm", ChallengeTTLMS: 120000, CallTimeoutMS: 10000, ApprovalTTLMS: 600000}, "/bin/garm", []string{"PATH=/bin", "GARM_DIR=/old"}, runner)
}

// assertCalls fails the test unless the Recorder saw exactly the commands want.
func assertCalls(t *testing.T, recorder *run.Recorder, want ...run.Recorded) {
	t.Helper()
	if !reflect.DeepEqual(recorder.Calls, want) {
		t.Fatalf("calls = %#v, want %#v", recorder.Calls, want)
	}
}

// garmCall is the command a garm call of input builds.
func garmCall(input string) run.Recorded {
	return run.Recorded{Name: "/bin/garm", Args: []string{"call"}, Input: input}
}

func TestCallRunsGarmInItsEnvironment(t *testing.T) {
	var env []string
	runner := func(_ context.Context, command run.Command) ([]byte, error) {
		env = command.Env
		return []byte(`{"ok":{"signing":null}}`), nil
	}
	if _, err := guardFor(runner).Signing(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []string{"PATH=/bin", "GARM_DIR=" + filepath.Join("/orch", "garm")}
	if !reflect.DeepEqual(env, want) {
		t.Fatalf("env = %q, want %q", env, want)
	}
}

func TestSigningReadsGarmsState(t *testing.T) {
	recorder := answers(t, `{"ok":{"signing":`+pinSigning+`}}`)
	signing, err := guardFor(recorder.Run).Signing(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if signing == nil || signing.Kind != types.SignerKindPIN || signing.KeyName != "primary" || signing.Key == nil || signing.Key.Signer != "primary" {
		t.Fatalf("signing = %#v", signing)
	}
	assertCalls(t, recorder, garmCall(`{"op":"state"}`))
}

func TestSigningRejectsUnknownSignerKind(t *testing.T) {
	recorder := answers(t, `{"ok":{"signing":{"state":"signer","signer":"unknown","key_name":"primary","key":{"signer":"primary","algorithm":"ecdsa-p256-sha256","public_key":"PUB","always_verified":false}}}}`)
	signing, err := guardFor(recorder.Run).Signing(context.Background())
	if signing != nil || err == nil || err.Error() != `Invalid option: expected one of "tpm"|"pin"|"hello"` {
		t.Fatalf("signing = %#v, error = %v", signing, err)
	}
}

func TestSigningWithoutStateIsNull(t *testing.T) {
	recorder := answers(t, `{"ok":{"signing":null}}`)
	signing, err := guardFor(recorder.Run).Signing(context.Background())
	if err != nil || signing != nil {
		t.Fatalf("signing = %#v, %v", signing, err)
	}
}

func TestSigningReadsTheOffState(t *testing.T) {
	recorder := answers(t, `{"ok":{"signing":{"state":"off"}}}`)
	signing, err := guardFor(recorder.Run).Signing(context.Background())
	if err != nil || signing == nil || signing.Kind != "off" || signing.Key != nil {
		t.Fatalf("signing = %#v, %v", signing, err)
	}
}

func TestSigningRejectsMalformedStates(t *testing.T) {
	for _, test := range []struct {
		name  string
		reply string
	}{
		{name: "unknown state", reply: `{"ok":{"signing":{"state":"maybe"}}}`},
		{name: "signer without its key", reply: `{"ok":{"signing":{"state":"signer","signer":"pin","key_name":"primary"}}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := answers(t, test.reply)
			signing, err := guardFor(recorder.Run).Signing(context.Background())
			if err == nil || signing != nil {
				t.Fatalf("signing = %#v, %v, want an error", signing, err)
			}
		})
	}
}

func TestSetSigningRejectsASignerWithoutItsKey(t *testing.T) {
	recorder := answers(t, `{"ok":{"state":"set","signing":{"state":"signer","signer":"pin","key_name":"primary"}}}`)
	step, err := guardFor(recorder.Run).SetSigning(context.Background(), "pin", nil)
	if err == nil || step.State != "" {
		t.Fatalf("step = %#v, %v, want an error", step, err)
	}
}

func TestRequestBuildsItsCall(t *testing.T) {
	recorder := answers(t, `{"ok":{"request":{"id":"r1","action":{"kind":"command.run","params":{"cmd":"ls"}},"by":"agent-1","at":5},"new":true}}`)
	by := "agent-1"
	got, err := guardFor(recorder.Run).Request(context.Background(), types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"cmd": "ls"}}, orchd.Some(by), true)
	if err != nil {
		t.Fatal(err)
	}
	if got.Id != "r1" || got.Kind != orchd.CommandRun || got.Params["cmd"] != "ls" || !got.RequestedBy.Set || got.RequestedBy.Value != "agent-1" || got.RequestedAt != 5 {
		t.Fatalf("request = %#v", got)
	}
	assertCalls(t, recorder, garmCall(`{"action":{"kind":"command.run","params":{"cmd":"ls"}},"by":"agent-1","op":"request","reuse":true}`))
}

func TestGateRequestsWhenNotAdmitted(t *testing.T) {
	recorder := answers(t,
		`{"ok":{"granted":false}}`,
		`{"ok":{"request":{"id":"r2","action":{"kind":"command.run","params":{"cmd":"ls"}},"by":null,"at":6},"new":true}}`,
	)
	verdict, err := guardFor(recorder.Run).Gate(context.Background(), types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"cmd": "ls"}}, orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if verdict.Granted || verdict.RequestID != "r2" {
		t.Fatalf("verdict = %#v", verdict)
	}
	assertCalls(t, recorder,
		garmCall(`{"action":{"kind":"command.run","params":{"cmd":"ls"}},"op":"admit"}`),
		garmCall(`{"action":{"kind":"command.run","params":{"cmd":"ls"}},"by":null,"op":"request","reuse":true}`),
	)
}

func TestGateGrantsWhenAdmitted(t *testing.T) {
	recorder := answers(t, `{"ok":{"granted":true}}`)
	verdict, err := guardFor(recorder.Run).Gate(context.Background(), types.GrantAction{Kind: types.GrantKindCommandRun}, orchd.Optional[string]{})
	if err != nil || !verdict.Granted {
		t.Fatalf("verdict = %#v, %v", verdict, err)
	}
	assertCalls(t, recorder, garmCall(`{"action":{"kind":"command.run","params":null},"op":"admit"}`))
}

func TestApproveBuildsItsCallWithTheApprovalTTL(t *testing.T) {
	recorder := answers(t, `{"ok":{"id":"r1","expires":700}}`)
	expires, err := guardFor(recorder.Run).Approve(context.Background(), "r1")
	if err != nil || expires != 700 {
		t.Fatalf("Approve = %v, %v", expires, err)
	}
	assertCalls(t, recorder, garmCall(`{"id":"r1","op":"approve","ttl_ms":600000}`))
}

func TestSetSigningAsksForApproval(t *testing.T) {
	recorder := answers(t, `{"ok":{"state":"needs-approval","id":"r3"}}`)
	step, err := guardFor(recorder.Run).SetSigning(context.Background(), "off", nil)
	if err != nil || step.State != "needs-approval" || step.RequestID != "r3" {
		t.Fatalf("step = %#v, %v", step, err)
	}
	assertCalls(t, recorder, garmCall(`{"key":null,"key_name":"garm","op":"set-signing","to":"off"}`))
}

func TestRefusalIsReturnedAsGuardRefusal(t *testing.T) {
	recorder := answers(t, `{"refused":{"code":"not-approved","message":"nobody signed"}}`)
	err := guardFor(recorder.Run).Deny(context.Background(), "r1")
	var refused grants.GuardRefusal
	if !errors.As(err, &refused) || refused.Code != "not-approved" || refused.Message != "nobody signed" {
		t.Fatalf("error = %#v", err)
	}
}

func TestFailedCallNamesGarmsStderr(t *testing.T) {
	runner := func(context.Context, run.Command) ([]byte, error) {
		return nil, &exec.ExitError{Stderr: []byte(" pin wrong \n")}
	}
	_, err := guardFor(runner).Pending(context.Background())
	if err == nil || err.Error() != "garm failed: pin wrong" {
		t.Fatalf("error = %v", err)
	}
}

func TestCallThatCannotRunFails(t *testing.T) {
	runner := func(context.Context, run.Command) ([]byte, error) {
		return nil, errors.New("no such file")
	}
	_, err := guardFor(runner).Pending(context.Background())
	if err == nil || err.Error() != "orchd cannot run garm at /bin/garm: no such file" {
		t.Fatalf("error = %v", err)
	}
}

func TestHeldSignerWithoutInstalledGarmAsksNothing(t *testing.T) {
	recorder := answers(t)
	held, err := garm.HeldSigner(context.Background(), guardFor(recorder.Run), false, filepath.Join(t.TempDir(), "missing"))
	if err != nil || held != nil {
		t.Fatalf("held = %#v, %v", held, err)
	}
	assertCalls(t, recorder)
}

func TestHeldSignerReadsTheSigner(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "garm")
	if err := os.WriteFile(binary, []byte("garm"), 0o600); err != nil {
		t.Fatal(err)
	}
	recorder := answers(t, `{"ok":{"signing":`+pinSigning+`}}`)
	held, err := garm.HeldSigner(context.Background(), guardFor(recorder.Run), false, binary)
	if err != nil || held == nil || held.Kind != types.SignerKindPIN || held.KeyName != "primary" || held.Key.Signer != "primary" {
		t.Fatalf("held = %#v, %v", held, err)
	}
	assertCalls(t, recorder, garmCall(`{"op":"state"}`))
}

func TestHeldSignerIsNullWhenGarmIsOff(t *testing.T) {
	recorder := answers(t, `{"ok":{"signing":{"state":"off"}}}`)
	held, err := garm.HeldSigner(context.Background(), guardFor(recorder.Run), true, "/bin/garm")
	if err != nil || held != nil {
		t.Fatalf("held = %#v, %v", held, err)
	}
}

func TestGarmLayerApprovesWithTheHeldSigner(t *testing.T) {
	recorder := answers(t, `{"ok":{"requests":[]}}`)
	signer := types.GrantSigner{Kind: types.SignerKindPIN, KeyName: "primary", Key: orchd.EnrolledKey{Signer: "primary"}}
	layer := garm.GarmLayer(guardFor(recorder.Run), signer)
	signing, err := layer.Signing(context.Background())
	if err != nil || signing == nil || signing.Kind != types.SignerKindPIN || signing.Key == nil || signing.Key.Signer != "primary" {
		t.Fatalf("signing = %#v, %v", signing, err)
	}
	got, err := layer.Signer(context.Background())
	if err != nil || got == nil || got.KeyName != "primary" {
		t.Fatalf("signer = %#v, %v", got, err)
	}
	pending, err := layer.Pending(context.Background())
	if err != nil || len(pending) != 0 {
		t.Fatalf("pending = %#v, %v", pending, err)
	}
	assertCalls(t, recorder, garmCall(`{"op":"pending"}`))
}
