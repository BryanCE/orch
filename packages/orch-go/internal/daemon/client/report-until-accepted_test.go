package client_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// longPollMs is a poll interval no case reaches, so a case that sleeps fails by its own timeout instead of waiting.
const longPollMs = 60_000

// caseKey is the agent key every case reports for.
const caseKey = "agent-one"

// scriptedOrchd is a fake orchd that hangs up on its first requests, as an orchd that is not up yet does, and answers
// the rest by method. It records the methods it answered, in order.
type scriptedOrchd struct {
	mu       sync.Mutex
	hangups  int
	methods  []string
	answerBy func(method string) clienttest.Reply
}

// answer is the fake's answer to one request line's method.
func (s *scriptedOrchd) answer(method string) clienttest.Reply {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hangups > 0 {
		s.hangups--
		return clienttest.Reply{Hangup: true}
	}
	s.methods = append(s.methods, method)
	return s.answerBy(method)
}

// answered is the methods the fake answered, in order.
func (s *scriptedOrchd) answered() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.methods...)
}

// registeredAnd answers agent-wait as the agent registered, and every other request with report.
func registeredAnd(report clienttest.Reply) func(method string) clienttest.Reply {
	return func(method string) clienttest.Reply {
		if method == "agent-wait" {
			return clienttest.Reply{Result: `{"reached":true,"state":null}`}
		}
		return report
	}
}

// notRegistered answers agent-wait as the agent did not register in time.
func notRegistered(string) clienttest.Reply {
	return clienttest.Reply{Result: `{"reached":false,"state":null}`}
}

// reportWaitTiming is the timing the cases send with: a one-second report and a five-second wait.
func reportClock() func() time.Time {
	fixed := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time { return fixed }
}

func expiringReportClock() func() time.Time {
	fixed := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	calls := 0
	return func() time.Time {
		calls++
		if calls > 1 {
			return fixed.Add(time.Minute)
		}
		return fixed
	}
}

func reportWaitTiming(pollMs int64) client.ReportTiming {
	return client.ReportTiming{TimeoutMs: 1000, WaitMs: 5000, PollMs: pollMs}
}

// reportStatusParams is the report every case sends, as the TypeScript cases send it.
func reportStatusParams() wire.ReportStatusParams {
	idle := orchd.AgentStateIdle
	return wire.ReportStatusParams{Key: caseKey, Status: orchd.StatusPatch{State: idle}}
}

// reporterOf is the reporter the cases pass: the agent's key, and a caller with no launch or session.
func reporterOf() client.Reporter {
	return client.Reporter{Key: caseKey, Caller: orchd.Caller{Pid: 1}}
}

// TestReportUntilAcceptedRegisteredThenAccepted has the agent registered and the report accepted: the result is true,
// and the report follows the wait with no sleep between them.
func TestReportUntilAcceptedRegisteredThenAccepted(t *testing.T) {
	dir := clienttest.Dir(t)
	fake := &scriptedOrchd{answerBy: registeredAnd(clienttest.Reply{Result: `{"ok":true}`})}
	clienttest.ServeAnswers(t, dir, fake.answer)
	accepted, err := client.ReportUntilAccepted(t.Context(), reportClock(), types.OrchDir(dir), reporterOf(), wire.ReportStatusCall(reportStatusParams()), reportWaitTiming(longPollMs))
	if err != nil {
		t.Fatal(err)
	}
	if !accepted {
		t.Fatal("the report was not accepted")
	}
	if got := fake.answered(); !reflect.DeepEqual(got, []string{"agent-wait", "report-status"}) {
		t.Fatalf("requests answered = %v, want agent-wait then report-status", got)
	}
}

// TestReportUntilAcceptedNotRegisteredInTime has the agent not registered before the wait ends: the result is false,
// and the report is never sent.
func TestReportUntilAcceptedNotRegisteredInTime(t *testing.T) {
	dir := clienttest.Dir(t)
	fake := &scriptedOrchd{answerBy: notRegistered}
	clienttest.ServeAnswers(t, dir, fake.answer)
	timing := client.ReportTiming{TimeoutMs: 1000, WaitMs: 50, PollMs: longPollMs}
	accepted, err := client.ReportUntilAccepted(t.Context(), expiringReportClock(), types.OrchDir(dir), reporterOf(), wire.ReportStatusCall(reportStatusParams()), timing)
	if err != nil {
		t.Fatal(err)
	}
	if accepted {
		t.Fatal("a report for an agent not registered was accepted")
	}
	if got := fake.answered(); !reflect.DeepEqual(got, []string{"agent-wait"}) {
		t.Fatalf("requests answered = %v, want agent-wait only", got)
	}
}

// TestReportUntilAcceptedRefusedReportIsFalseAtOnce has the agent registered and the report refused: the result is
// false, and nothing is sent again.
func TestReportUntilAcceptedRefusedReportIsFalseAtOnce(t *testing.T) {
	dir := clienttest.Dir(t)
	fake := &scriptedOrchd{answerBy: registeredAnd(clienttest.Reply{Refused: true})}
	clienttest.ServeAnswers(t, dir, fake.answer)
	accepted, err := client.ReportUntilAccepted(t.Context(), reportClock(), types.OrchDir(dir), reporterOf(), wire.ReportStatusCall(reportStatusParams()), reportWaitTiming(longPollMs))
	if err != nil {
		t.Fatal(err)
	}
	if accepted {
		t.Fatal("a refused report was accepted")
	}
	if got := fake.answered(); !reflect.DeepEqual(got, []string{"agent-wait", "report-status"}) {
		t.Fatalf("requests answered = %v, want agent-wait then report-status", got)
	}
}

// TestReportUntilAcceptedUnreachableIsTriedAgain has orchd unreachable for its first request: the wait is tried again
// after one poll, and the report is then accepted.
func TestReportUntilAcceptedUnreachableIsTriedAgain(t *testing.T) {
	dir := clienttest.Dir(t)
	fake := &scriptedOrchd{hangups: 1, answerBy: registeredAnd(clienttest.Reply{Result: `{"ok":true}`})}
	clienttest.ServeAnswers(t, dir, fake.answer)
	accepted, err := client.ReportUntilAccepted(t.Context(), reportClock(), types.OrchDir(dir), reporterOf(), wire.ReportStatusCall(reportStatusParams()), reportWaitTiming(30))
	if err != nil {
		t.Fatal(err)
	}
	if !accepted {
		t.Fatal("the report was not accepted after orchd was reached")
	}
	if got := fake.answered(); !reflect.DeepEqual(got, []string{"agent-wait", "report-status"}) {
		t.Fatalf("requests answered = %v, want agent-wait then report-status", got)
	}
}
