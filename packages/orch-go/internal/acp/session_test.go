package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	acpgo "github.com/BryanCE/orch/packages/acp-go"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// testWait bounds every wait of these tests.
const testWait = 5 * time.Second

// fullCapabilities is an agent that offers load, resume and close.
const fullCapabilities = `{"loadSession":true,"sessionCapabilities":{"resume":{},"close":{}}}`

// rpcLine is one JSON-RPC line, as either side reads it.
type rpcLine struct {
	// ID is the request id, absent on a notification.
	ID json.RawMessage `json:"id,omitempty"`
	// Method is the method, absent on a response.
	Method string `json:"method,omitempty"`
	// Params are the request's or notification's parameters.
	Params json.RawMessage `json:"params,omitempty"`
	// Result is a response's result.
	Result json.RawMessage `json:"result,omitempty"`
}

// rpcFailure makes the fake agent answer a request with an error that carries this message.
type rpcFailure string

// setConfigParams are the parameters of a session/set_config_option request.
type setConfigParams struct {
	// ConfigID is the option to set.
	ConfigID string `json:"configId"`
	// Value is the value to select.
	Value string `json:"value"`
}

// fakeAgent is the agent end of a pair of io.Pipe streams: it reads what the client writes and
// answers each request through reply.
type fakeAgent struct {
	t       *testing.T
	reply   func(agent *fakeAgent, method string, params json.RawMessage) any
	out     io.Writer
	writeMu sync.Mutex
	seen    chan rpcLine
	replies chan rpcLine
	mu      sync.Mutex
	lines   []rpcLine
	nextID  int
}

// newFakeAgent connects a fake agent to a client's streams.
func newFakeAgent(t *testing.T, reply func(agent *fakeAgent, method string, params json.RawMessage) any) (*fakeAgent, AcpStreams) {
	t.Helper()
	agentReads, clientWrites := io.Pipe()
	clientReads, agentWrites := io.Pipe()
	agent := &fakeAgent{t: t, reply: reply, out: agentWrites, seen: make(chan rpcLine, 256), replies: make(chan rpcLine, 16)}
	t.Cleanup(func() {
		_ = agentReads.Close()
		_ = agentWrites.Close()
	})
	go agent.serve(agentReads)
	return agent, AcpStreams{Input: clientWrites, Output: clientReads}
}

func (a *fakeAgent) serve(in io.Reader) {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 1<<16), 1<<20)
	for scanner.Scan() {
		var line rpcLine
		if json.Unmarshal(scanner.Bytes(), &line) != nil {
			continue
		}
		switch {
		case line.Method == "":
			a.replies <- line
		case len(line.ID) == 0:
			a.record(line)
		default:
			a.record(line)
			go a.answer(line)
		}
	}
}

func (a *fakeAgent) record(line rpcLine) {
	a.mu.Lock()
	a.lines = append(a.lines, line)
	a.mu.Unlock()
	a.seen <- line
}

func (a *fakeAgent) answer(line rpcLine) {
	result := a.reply(a, line.Method, line.Params)
	if failure, ok := result.(rpcFailure); ok {
		a.send(map[string]any{"jsonrpc": "2.0", "id": line.ID, "error": map[string]any{"code": -32000, "message": string(failure)}})
		return
	}
	a.send(map[string]any{"jsonrpc": "2.0", "id": line.ID, "result": result})
}

func (a *fakeAgent) send(message any) {
	encoded, err := json.Marshal(message)
	if err != nil {
		a.t.Errorf("marshal %v: %v", message, err)
		return
	}
	a.writeMu.Lock()
	defer a.writeMu.Unlock()
	_, _ = a.out.Write(append(encoded, '\n'))
}

// notify sends a notification to the client.
func (a *fakeAgent) notify(method string, params any) {
	a.send(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

// request sends a request to the client and returns the result it answers with.
func (a *fakeAgent) request(method string, params any) json.RawMessage {
	a.mu.Lock()
	a.nextID++
	id := fmt.Sprintf("agent-%d", a.nextID)
	a.mu.Unlock()
	a.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	select {
	case line := <-a.replies:
		return line.Result
	case <-time.After(testWait):
		a.t.Errorf("the client never answered %s", method)
		return nil
	}
}

// expect waits until the client has sent a line of the method.
func (a *fakeAgent) expect(method string) rpcLine {
	a.t.Helper()
	timeout := time.After(testWait)
	for {
		select {
		case line := <-a.seen:
			if line.Method == method {
				return line
			}
		case <-timeout:
			a.t.Fatalf("no %s reached the agent", method)
		}
	}
}

// requestsOf lists the lines of one method the client has sent so far.
func (a *fakeAgent) requestsOf(method string) []rpcLine {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []rpcLine
	for _, line := range a.lines {
		if line.Method == method {
			out = append(out, line)
		}
	}
	return out
}

// agentConfig is the state of a scripted agent.
type agentConfig struct {
	mu           sync.Mutex
	protocol     int
	capabilities string
	model        string
	effort       string
	sessionID    string
	effortFirst  bool
	sessions     int
	prompt       func(agent *fakeAgent, params json.RawMessage) any
	created      func(agent *fakeAgent, id string)
	load         func(agent *fakeAgent)
}

func newAgentConfig() *agentConfig {
	return &agentConfig{protocol: 1, capabilities: fullCapabilities, model: "fast", effort: "low"}
}

// options is the config options the agent reports now.
func (c *agentConfig) options() string {
	model := fmt.Sprintf(`{"id":"model","name":"Model","type":"select","category":"model","currentValue":%q,"options":[{"value":"fast","name":"Fast"},{"value":"deep","name":"Deep"}]}`, c.model)
	effort := fmt.Sprintf(`{"id":"effort","name":"Effort","type":"select","category":"thought_level","currentValue":%q,"options":[{"value":"low","name":"Low"},{"value":"high","name":"High"}]}`, c.effort)
	if c.effortFirst {
		return "[" + effort + "," + model + "]"
	}
	return "[" + model + "," + effort + "]"
}

// reply answers the methods a client sends.
func (c *agentConfig) reply(agent *fakeAgent, method string, params json.RawMessage) any {
	switch method {
	case "initialize":
		return json.RawMessage(fmt.Sprintf(`{"protocolVersion":%d,"agentCapabilities":%s,"agentInfo":{"name":"fake","version":"0.1"}}`, c.protocol, c.capabilities))
	case "session/new":
		c.mu.Lock()
		c.sessions++
		id := fmt.Sprintf("s%d", c.sessions)
		if c.sessionID != "" {
			id = c.sessionID
		}
		c.model, c.effort = "fast", "low"
		options := c.options()
		created := c.created
		c.mu.Unlock()
		if created != nil {
			created(agent, id)
		}
		return json.RawMessage(fmt.Sprintf(`{"sessionId":%q,"configOptions":%s}`, id, options))
	case "session/load":
		if c.load != nil {
			c.load(agent)
		}
		return json.RawMessage(fmt.Sprintf(`{"configOptions":%s}`, c.options()))
	case "session/set_config_option":
		var request setConfigParams
		if err := json.Unmarshal(params, &request); err != nil {
			return rpcFailure(err.Error())
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if request.ConfigID == "model" {
			c.model = request.Value
		} else {
			c.effort = request.Value
		}
		return json.RawMessage(fmt.Sprintf(`{"configOptions":%s}`, c.options()))
	case "session/prompt":
		if c.prompt != nil {
			return c.prompt(agent, params)
		}
		return json.RawMessage(`{"stopReason":"end_turn"}`)
	}
	return json.RawMessage(`{}`)
}

// recordingHandlers is an AcpSessionHandlers that keeps what it receives.
type recordingHandlers struct {
	mu         sync.Mutex
	updates    []acpgo.SessionUpdate
	loads      int
	permission func(ctx context.Context, ask types.SessionAsk) (*string, error)
}

func (h *recordingHandlers) OnUpdate(update acpgo.SessionUpdate) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.updates = append(h.updates, update)
}

func (h *recordingHandlers) OnLoad() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.loads++
}

func (h *recordingHandlers) OnPermission(ctx context.Context, ask types.SessionAsk) (*string, error) {
	if h.permission == nil {
		return nil, nil
	}
	return h.permission(ctx, ask)
}

func (h *recordingHandlers) received() []acpgo.SessionUpdate {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]acpgo.SessionUpdate(nil), h.updates...)
}

var testClientInfo = AcpClientInfo{Name: "orch", Version: "1.0.0"}

// openTestSession opens a session on a scripted agent.
func openTestSession(t *testing.T, config *agentConfig, handlers AcpSessionHandlers, open AcpOpen) (*fakeAgent, AcpSession) {
	t.Helper()
	agent, streams := newFakeAgent(t, config.reply)
	session, err := OpenAcpSession(t.Context(), streams, open, handlers, testClientInfo)
	if err != nil {
		t.Fatalf("OpenAcpSession: %v", err)
	}
	t.Cleanup(func() { _ = session.Close(context.Background()) })
	return agent, session
}

// paramsOf decodes the parameters of a line into a map.
func paramsOf(t *testing.T, line rpcLine) map[string]any {
	t.Helper()
	var params map[string]any
	if err := json.Unmarshal(line.Params, &params); err != nil {
		t.Fatalf("decode params %s: %v", line.Params, err)
	}
	return params
}

func chunkUpdate(session, text string) map[string]any {
	return map[string]any{"sessionId": session, "update": map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": text}}}
}

func TestProbeAcpAgent(t *testing.T) {
	_, streams := newFakeAgent(t, newAgentConfig().reply)
	probe, err := ProbeAcpAgent(t.Context(), streams, testClientInfo)
	if err != nil {
		t.Fatalf("ProbeAcpAgent: %v", err)
	}
	if probe.Name == nil || *probe.Name != "fake" || probe.Version == nil || *probe.Version != "0.1" {
		t.Errorf("probe names %v %v, want fake 0.1", probe.Name, probe.Version)
	}
	if probe.ProtocolVersion != 1 || !probe.Load || !probe.Resume {
		t.Errorf("probe = %+v, want protocol 1 with load and resume", probe)
	}
}

func TestProbeAcpAgentWithoutAgentInfo(t *testing.T) {
	_, streams := newFakeAgent(t, func(*fakeAgent, string, json.RawMessage) any {
		return json.RawMessage(`{"protocolVersion":1}`)
	})
	probe, err := ProbeAcpAgent(t.Context(), streams, testClientInfo)
	if err != nil {
		t.Fatalf("ProbeAcpAgent: %v", err)
	}
	if probe.Name != nil || probe.Version != nil || probe.Load || probe.Resume {
		t.Errorf("probe = %+v, want no names and no offers", probe)
	}
}

func TestProbeAcpAgentReportsAnErrorAnswer(t *testing.T) {
	_, streams := newFakeAgent(t, func(*fakeAgent, string, json.RawMessage) any { return rpcFailure("not today") })
	if _, err := ProbeAcpAgent(t.Context(), streams, testClientInfo); err == nil || !strings.Contains(err.Error(), "not today") {
		t.Fatalf("ProbeAcpAgent error = %v, want the agent's message", err)
	}
}

func TestOpenAcpSessionNew(t *testing.T) {
	agent, session := openTestSession(t, newAgentConfig(), &recordingHandlers{}, AcpOpenNew{Cwd: "/work"})
	if session.SessionID() != "s1" {
		t.Errorf("SessionID = %q, want s1", session.SessionID())
	}
	offer := session.Offer()
	if !offer.Load || !offer.Resume || !offer.Close {
		t.Errorf("offer = %+v, want load, resume and close", offer)
	}
	if offer.ModelOption == nil || *offer.ModelOption != "model" {
		t.Errorf("model option = %v, want model", offer.ModelOption)
	}
	initialize := paramsOf(t, agent.requestsOf("initialize")[0])
	if initialize["protocolVersion"] != float64(1) {
		t.Errorf("initialize protocolVersion = %v, want 1", initialize["protocolVersion"])
	}
	if info, _ := initialize["clientInfo"].(map[string]any); info["name"] != "orch" || info["version"] != "1.0.0" {
		t.Errorf("initialize clientInfo = %v, want orch 1.0.0", initialize["clientInfo"])
	}
	created := paramsOf(t, agent.requestsOf("session/new")[0])
	if created["cwd"] != "/work" {
		t.Errorf("session/new cwd = %v, want /work", created["cwd"])
	}
	if servers, ok := created["mcpServers"].([]any); !ok || len(servers) != 0 {
		t.Errorf("session/new mcpServers = %v, want an empty list", created["mcpServers"])
	}
}

func TestOpenAcpSessionRejectsABadOpen(t *testing.T) {
	_, streams := newFakeAgent(t, newAgentConfig().reply)
	if _, err := OpenAcpSession(t.Context(), streams, nil, &recordingHandlers{}, testClientInfo); err == nil {
		t.Fatal("OpenAcpSession accepted a nil open")
	}
}

func TestOpenAcpSessionRefusesAProtocolMismatch(t *testing.T) {
	config := newAgentConfig()
	config.protocol = 2
	_, streams := newFakeAgent(t, config.reply)
	_, err := OpenAcpSession(t.Context(), streams, AcpOpenNew{Cwd: "/work"}, &recordingHandlers{}, testClientInfo)
	if err == nil || err.Error() != "ACP protocol version 2 does not match client version 1" {
		t.Fatalf("error = %v, want the version mismatch", err)
	}
}

func TestOpenAcpSessionRefusesWhatTheAgentDoesNotOffer(t *testing.T) {
	cases := []struct {
		open AcpOpen
		want string
	}{
		{AcpOpenExisting{Cwd: "/work", SessionId: "old"}, "Agent offers neither session/load nor session/resume"},
		{AcpOpenLoad{Cwd: "/work", SessionId: "old"}, "Agent does not offer session/load"},
		{AcpOpenResume{Cwd: "/work", SessionId: "old"}, "Agent does not offer session/resume"},
	}
	for _, c := range cases {
		config := newAgentConfig()
		config.capabilities = `{}`
		_, streams := newFakeAgent(t, config.reply)
		_, err := OpenAcpSession(t.Context(), streams, c.open, &recordingHandlers{}, testClientInfo)
		if err == nil || err.Error() != c.want {
			t.Errorf("open %s error = %v, want %q", c.open.Kind(), err, c.want)
		}
	}
}

func TestOpenAcpSessionExistingResumesWhenLoadIsNotOffered(t *testing.T) {
	config := newAgentConfig()
	config.capabilities = `{"sessionCapabilities":{"resume":{}}}`
	handlers := &recordingHandlers{}
	agent, session := openTestSession(t, config, handlers, AcpOpenExisting{Cwd: "/work", SessionId: "old"})
	if session.SessionID() != "old" {
		t.Errorf("SessionID = %q, want old", session.SessionID())
	}
	resumed := agent.requestsOf("session/resume")
	if len(resumed) != 1 {
		t.Fatalf("got %d session/resume requests, want 1", len(resumed))
	}
	if params := paramsOf(t, resumed[0]); params["sessionId"] != "old" || params["cwd"] != "/work" {
		t.Errorf("session/resume params = %v, want old in /work", params)
	}
	if len(agent.requestsOf("session/load")) != 0 || handlers.loads != 0 {
		t.Error("a resume loaded the session")
	}
	if session.Offer().Close {
		t.Error("the agent did not offer close")
	}
}

func TestOpenAcpSessionExistingLoadsAndReplays(t *testing.T) {
	config := newAgentConfig()
	config.load = func(agent *fakeAgent) {
		agent.notify("session/update", chunkUpdate("old", "earlier"))
		agent.notify("session/update", chunkUpdate("other", "not mine"))
	}
	handlers := &recordingHandlers{}
	agent, session := openTestSession(t, config, handlers, AcpOpenExisting{Cwd: "/work", SessionId: "old"})
	if session.SessionID() != "old" {
		t.Errorf("SessionID = %q, want old", session.SessionID())
	}
	if handlers.loads != 1 {
		t.Errorf("OnLoad called %d times, want 1", handlers.loads)
	}
	updates := handlers.received()
	if len(updates) != 1 {
		t.Fatalf("got %d updates, want the one of this session", len(updates))
	}
	if chunk, ok := updates[0].(acpgo.AgentMessageChunk); !ok || chunk.Content.(acpgo.TextContent).Text != "earlier" {
		t.Errorf("update = %#v, want the replayed chunk", updates[0])
	}
	if len(agent.requestsOf("session/load")) != 1 {
		t.Error("the session was not loaded")
	}
	if session.Offer().ModelOption == nil {
		t.Error("the options of the load response were not kept")
	}
}

func TestOpenAcpSessionDeliversUpdatesThatArriveBeforeTheSessionId(t *testing.T) {
	config := newAgentConfig()
	config.created = func(agent *fakeAgent, id string) {
		agent.notify("session/update", chunkUpdate(id, "early"))
		agent.notify("session/update", chunkUpdate("other", "stray"))
	}
	handlers := &recordingHandlers{}
	openTestSession(t, config, handlers, AcpOpenNew{Cwd: "/work"})
	updates := handlers.received()
	if len(updates) != 1 {
		t.Fatalf("got %d updates, want the one of the new session", len(updates))
	}
	if chunk, ok := updates[0].(acpgo.AgentMessageChunk); !ok || chunk.Content.(acpgo.TextContent).Text != "early" {
		t.Errorf("update = %#v, want the early chunk", updates[0])
	}
}

func TestAcpSessionSetModelAndThinking(t *testing.T) {
	agent, session := openTestSession(t, newAgentConfig(), &recordingHandlers{}, AcpOpenNew{Cwd: "/work"})
	if err := session.SetModel(t.Context(), "deep"); err != nil {
		t.Fatalf("SetModel: %v", err)
	}
	if err := session.SetModel(t.Context(), "deep"); err != nil {
		t.Fatalf("SetModel again: %v", err)
	}
	set := agent.requestsOf("session/set_config_option")
	if len(set) != 1 {
		t.Fatalf("got %d set requests, want 1: a selected value sends nothing", len(set))
	}
	if params := paramsOf(t, set[0]); params["sessionId"] != "s1" || params["configId"] != "model" || params["value"] != "deep" {
		t.Errorf("set params = %v, want model deep on s1", params)
	}
	err := session.SetModel(t.Context(), "bogus")
	if err == nil || err.Error() != "Agent offers no model bogus; it offers fast, deep" {
		t.Errorf("SetModel(bogus) error = %v", err)
	}
	applied, err := session.SetThinking(t.Context(), "high")
	if err != nil || !applied {
		t.Fatalf("SetThinking(high) = %v, %v, want true", applied, err)
	}
	applied, err = session.SetThinking(t.Context(), "max")
	if err != nil || applied {
		t.Fatalf("SetThinking(max) = %v, %v, want false", applied, err)
	}
	if len(agent.requestsOf("session/set_config_option")) != 2 {
		t.Error("an unoffered thinking level sent a request")
	}
}

func TestAcpSessionSetModelNeedsAModelOption(t *testing.T) {
	config := newAgentConfig()
	config.prompt = nil
	agent, streams := newFakeAgent(t, func(a *fakeAgent, method string, params json.RawMessage) any {
		if method == "session/new" {
			return json.RawMessage(`{"sessionId":"s1"}`)
		}
		return config.reply(a, method, params)
	})
	_ = agent
	session, err := OpenAcpSession(t.Context(), streams, AcpOpenNew{Cwd: "/work"}, &recordingHandlers{}, testClientInfo)
	if err != nil {
		t.Fatalf("OpenAcpSession: %v", err)
	}
	if session.Offer().ModelOption != nil {
		t.Errorf("model option = %v, want none", session.Offer().ModelOption)
	}
	if err := session.SetModel(t.Context(), "deep"); err == nil || err.Error() != "Agent does not offer a model config option" {
		t.Errorf("SetModel error = %v", err)
	}
	if applied, err := session.SetThinking(t.Context(), "high"); err != nil || applied {
		t.Errorf("SetThinking = %v, %v, want false", applied, err)
	}
}

func TestAcpSessionSetModeAndCancel(t *testing.T) {
	agent, session := openTestSession(t, newAgentConfig(), &recordingHandlers{}, AcpOpenNew{Cwd: "/work"})
	if err := session.SetMode(t.Context(), "plan"); err != nil {
		t.Fatalf("SetMode: %v", err)
	}
	if params := paramsOf(t, agent.requestsOf("session/set_mode")[0]); params["sessionId"] != "s1" || params["modeId"] != "plan" {
		t.Errorf("set_mode params = %v, want plan on s1", params)
	}
	if err := session.Cancel(t.Context()); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if params := paramsOf(t, agent.expect("session/cancel")); params["sessionId"] != "s1" {
		t.Errorf("cancel params = %v, want s1", params)
	}
}

func TestAcpSessionPromptDeliversUpdatesBeforeItsAnswer(t *testing.T) {
	config := newAgentConfig()
	config.prompt = func(agent *fakeAgent, params json.RawMessage) any {
		agent.notify("session/update", chunkUpdate("s1", "hi"))
		agent.notify("session/update", chunkUpdate("other", "stray"))
		return json.RawMessage(`{"stopReason":"max_tokens"}`)
	}
	handlers := &recordingHandlers{}
	agent, session := openTestSession(t, config, handlers, AcpOpenNew{Cwd: "/work"})
	stop, err := session.Prompt(t.Context(), "hello")
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	if stop != acpgo.StopReasonMaxTokens {
		t.Errorf("stop = %q, want max_tokens", stop)
	}
	updates := handlers.received()
	if len(updates) != 1 || updates[0].SessionUpdateKind() != "agent_message_chunk" {
		t.Fatalf("updates = %#v, want the one chunk of this session", updates)
	}
	params := paramsOf(t, agent.requestsOf("session/prompt")[0])
	blocks, _ := params["prompt"].([]any)
	if params["sessionId"] != "s1" || len(blocks) != 1 || blocks[0].(map[string]any)["text"] != "hello" || blocks[0].(map[string]any)["type"] != "text" {
		t.Errorf("prompt params = %v, want a text block on s1", params)
	}
}

func TestAcpSessionRunsOnePromptAtATime(t *testing.T) {
	release := make(chan struct{})
	config := newAgentConfig()
	config.prompt = func(agent *fakeAgent, params json.RawMessage) any {
		<-release
		return json.RawMessage(`{"stopReason":"end_turn"}`)
	}
	agent, session := openTestSession(t, config, &recordingHandlers{}, AcpOpenNew{Cwd: "/work"})
	done := make(chan error, 1)
	go func() {
		_, err := session.Prompt(t.Context(), "first")
		done <- err
	}()
	agent.expect("session/prompt")
	if _, err := session.Prompt(t.Context(), "second"); err == nil || err.Error() != "An ACP prompt is already running" {
		t.Errorf("second Prompt error = %v", err)
	}
	if _, err := session.Renew(t.Context()); err == nil || err.Error() != "An ACP prompt is running; cancel it before starting a new conversation" {
		t.Errorf("Renew error = %v", err)
	}
	close(release)
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("first Prompt: %v", err)
		}
	case <-time.After(testWait):
		t.Fatal("the first prompt never ended")
	}
}

func permissionRequest(sessionID string) map[string]any {
	return map[string]any{
		"sessionId": sessionID,
		"toolCall":  map[string]any{"toolCallId": "call-1", "title": "Run ls"},
		"options": []any{
			map[string]any{"optionId": "allow", "name": "Allow", "kind": "allow_once"},
			map[string]any{"optionId": "deny", "name": "Deny", "kind": "reject_once"},
		},
	}
}

func outcomeOfResult(t *testing.T, result json.RawMessage) map[string]any {
	t.Helper()
	var response struct {
		Outcome map[string]any `json:"outcome"`
	}
	if err := json.Unmarshal(result, &response); err != nil {
		t.Fatalf("decode permission result %s: %v", result, err)
	}
	return response.Outcome
}

func TestAcpSessionAnswersAPermissionRequest(t *testing.T) {
	results := make(chan json.RawMessage, 1)
	config := newAgentConfig()
	config.prompt = func(agent *fakeAgent, params json.RawMessage) any {
		results <- agent.request("session/request_permission", permissionRequest("s1"))
		return json.RawMessage(`{"stopReason":"end_turn"}`)
	}
	asked := make(chan types.SessionAsk, 1)
	handlers := &recordingHandlers{permission: func(ctx context.Context, ask types.SessionAsk) (*string, error) {
		asked <- ask
		choice := "allow"
		return &choice, nil
	}}
	_, session := openTestSession(t, config, handlers, AcpOpenNew{Cwd: "/work"})
	if _, err := session.Prompt(t.Context(), "go"); err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	outcome := outcomeOfResult(t, <-results)
	if outcome["outcome"] != "selected" || outcome["optionId"] != "allow" {
		t.Errorf("outcome = %v, want allow selected", outcome)
	}
	ask := <-asked
	if ask.ToolCallId != "call-1" || ask.Title != "Run ls" {
		t.Errorf("ask = %+v, want call-1 titled Run ls", ask)
	}
	encoded, err := json.Marshal(ask.Options)
	if err != nil {
		t.Fatalf("marshal options: %v", err)
	}
	var options []map[string]any
	if err := json.Unmarshal(encoded, &options); err != nil {
		t.Fatalf("decode options: %v", err)
	}
	want := []map[string]any{{"id": "allow", "label": "Allow", "kind": "allow-once"}, {"id": "deny", "label": "Deny", "kind": "reject-once"}}
	if len(options) != len(want) {
		t.Fatalf("options = %v, want %v", options, want)
	}
	for i := range want {
		for key, value := range want[i] {
			if options[i][key] != value {
				t.Errorf("option %d %s = %v, want %v", i, key, options[i][key], value)
			}
		}
	}
}

func TestAcpSessionCancelAnswersOpenAsksAsCancelled(t *testing.T) {
	results := make(chan json.RawMessage, 1)
	config := newAgentConfig()
	config.prompt = func(agent *fakeAgent, params json.RawMessage) any {
		results <- agent.request("session/request_permission", permissionRequest("s1"))
		return json.RawMessage(`{"stopReason":"cancelled"}`)
	}
	asked := make(chan struct{}, 1)
	handlers := &recordingHandlers{permission: func(ctx context.Context, ask types.SessionAsk) (*string, error) {
		asked <- struct{}{}
		<-ctx.Done()
		return nil, nil
	}}
	_, session := openTestSession(t, config, handlers, AcpOpenNew{Cwd: "/work"})
	done := make(chan acpgo.StopReason, 1)
	go func() {
		stop, _ := session.Prompt(t.Context(), "go")
		done <- stop
	}()
	select {
	case <-asked:
	case <-time.After(testWait):
		t.Fatal("the handler was never asked")
	}
	if err := session.Cancel(t.Context()); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	select {
	case result := <-results:
		if outcome := outcomeOfResult(t, result); outcome["outcome"] != "cancelled" {
			t.Errorf("outcome = %v, want cancelled", outcome)
		}
	case <-time.After(testWait):
		t.Fatal("the permission request was never answered")
	}
	if stop := <-done; stop != acpgo.StopReasonCancelled {
		t.Errorf("stop = %q, want cancelled", stop)
	}
}

func TestAcpSessionCancelsAPermissionRequestOfAnotherSession(t *testing.T) {
	results := make(chan json.RawMessage, 1)
	config := newAgentConfig()
	config.prompt = func(agent *fakeAgent, params json.RawMessage) any {
		results <- agent.request("session/request_permission", permissionRequest("other"))
		return json.RawMessage(`{"stopReason":"end_turn"}`)
	}
	asked := make(chan struct{}, 1)
	handlers := &recordingHandlers{permission: func(ctx context.Context, ask types.SessionAsk) (*string, error) {
		asked <- struct{}{}
		return nil, nil
	}}
	_, session := openTestSession(t, config, handlers, AcpOpenNew{Cwd: "/work"})
	if _, err := session.Prompt(t.Context(), "go"); err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	if outcome := outcomeOfResult(t, <-results); outcome["outcome"] != "cancelled" {
		t.Errorf("outcome = %v, want cancelled", outcome)
	}
	select {
	case <-asked:
		t.Error("the handler was asked about another session")
	default:
	}
}

func TestAcpSessionRenewCarriesTheOptionsModelFirst(t *testing.T) {
	config := newAgentConfig()
	config.effortFirst = true
	agent, session := openTestSession(t, config, &recordingHandlers{}, AcpOpenNew{Cwd: "/work"})
	if err := session.SetModel(t.Context(), "deep"); err != nil {
		t.Fatalf("SetModel: %v", err)
	}
	if applied, err := session.SetThinking(t.Context(), "high"); err != nil || !applied {
		t.Fatalf("SetThinking = %v, %v", applied, err)
	}
	renewed, err := session.Renew(t.Context())
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}
	if renewed != "s2" || session.SessionID() != "s2" {
		t.Errorf("Renew = %q and SessionID = %q, want s2", renewed, session.SessionID())
	}
	set := agent.requestsOf("session/set_config_option")
	if len(set) != 4 {
		t.Fatalf("got %d set requests, want 2 before and 2 after the renewal", len(set))
	}
	first, second := paramsOf(t, set[2]), paramsOf(t, set[3])
	if first["configId"] != "model" || first["value"] != "deep" || first["sessionId"] != "s2" {
		t.Errorf("first carried option = %v, want the model on s2", first)
	}
	if second["configId"] != "effort" || second["value"] != "high" || second["sessionId"] != "s2" {
		t.Errorf("second carried option = %v, want the thinking level on s2", second)
	}
	closed := agent.requestsOf("session/close")
	if len(closed) != 1 || paramsOf(t, closed[0])["sessionId"] != "s1" {
		t.Errorf("close requests = %v, want one for s1", closed)
	}
}

func TestAcpSessionCloseEndsTheConnection(t *testing.T) {
	agent, session := openTestSession(t, newAgentConfig(), &recordingHandlers{}, AcpOpenNew{Cwd: "/work"})
	if err := session.Close(t.Context()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case <-session.Ended():
	case <-time.After(testWait):
		t.Fatal("Ended never closed")
	}
	closed := agent.requestsOf("session/close")
	if len(closed) != 1 || paramsOf(t, closed[0])["sessionId"] != "s1" {
		t.Errorf("close requests = %v, want one for s1", closed)
	}
}

func TestAcpSessionEndsWhenTheAgentHangsUp(t *testing.T) {
	agent, session := openTestSession(t, newAgentConfig(), &recordingHandlers{}, AcpOpenNew{Cwd: "/work"})
	if closer, ok := agent.out.(io.Closer); ok {
		_ = closer.Close()
	}
	select {
	case <-session.Ended():
	case <-time.After(testWait):
		t.Fatal("Ended never closed after the agent's output closed")
	}
}

func TestParseAcpOpen(t *testing.T) {
	cases := []struct {
		data string
		want AcpOpen
	}{
		{`{"kind":"new","cwd":"/a"}`, AcpOpenNew{Cwd: "/a"}},
		{`{"kind":"existing","cwd":"/a","sessionId":"s"}`, AcpOpenExisting{Cwd: "/a", SessionId: "s"}},
		{`{"kind":"load","cwd":"/a","sessionId":"s"}`, AcpOpenLoad{Cwd: "/a", SessionId: "s"}},
		{`{"kind":"resume","cwd":"/a","sessionId":"s"}`, AcpOpenResume{Cwd: "/a", SessionId: "s"}},
	}
	for _, c := range cases {
		got, err := ParseAcpOpen([]byte(c.data))
		if err != nil || got != c.want {
			t.Errorf("ParseAcpOpen(%s) = %#v, %v, want %#v", c.data, got, err, c.want)
		}
		if !got.Kind().Valid() || openCwd(got) != "/a" {
			t.Errorf("ParseAcpOpen(%s) kind %q cwd %q", c.data, got.Kind(), openCwd(got))
		}
	}
	if _, err := ParseAcpOpen([]byte(`{"kind":"fork"}`)); err == nil || err.Error() != `unknown ACP open kind "fork"` {
		t.Errorf("ParseAcpOpen(fork) error = %v", err)
	}
	if _, err := ParseAcpOpen([]byte(`[`)); err == nil {
		t.Error("ParseAcpOpen accepted bad JSON")
	}
	if AcpOpenKind("fork").Valid() {
		t.Error("an undeclared kind is valid")
	}
	if id, ok := openSessionID(AcpOpenNew{Cwd: "/a"}); ok || id != "" {
		t.Errorf("openSessionID(new) = %q, %v", id, ok)
	}
	if id, ok := openSessionID(AcpOpenResume{SessionId: "s"}); !ok || id != "s" {
		t.Errorf("openSessionID(resume) = %q, %v", id, ok)
	}
}

func TestSelectValuesAndSelectedValue(t *testing.T) {
	var option acpgo.SessionConfigOption
	grouped := `{"id":"m","name":"M","type":"select","currentValue":"b","options":[{"group":"g","name":"G","options":[{"value":"a","name":"A"},{"value":"b","name":"B"}]}]}`
	if err := json.Unmarshal([]byte(grouped), &option); err != nil {
		t.Fatalf("decode grouped option: %v", err)
	}
	if got := strings.Join(selectValues(option), ","); got != "a,b" {
		t.Errorf("selectValues(grouped) = %q, want a,b", got)
	}
	if value, ok := selectedValue(option); !ok || value != "b" {
		t.Errorf("selectedValue = %q, %v, want b", value, ok)
	}
	var toggle acpgo.SessionConfigOption
	if err := json.Unmarshal([]byte(`{"id":"t","name":"T","type":"boolean","currentValue":true}`), &toggle); err != nil {
		t.Fatalf("decode boolean option: %v", err)
	}
	if values := selectValues(toggle); len(values) != 0 {
		t.Errorf("selectValues(boolean) = %v, want none", values)
	}
	if _, ok := selectedValue(toggle); ok {
		t.Error("a boolean option reports a selected value")
	}
}

func TestOptionKind(t *testing.T) {
	cases := map[acpgo.PermissionOptionKind]string{
		acpgo.PermissionOptionKindAllowOnce:    "allow-once",
		acpgo.PermissionOptionKindAllowAlways:  "allow-always",
		acpgo.PermissionOptionKindRejectOnce:   "reject-once",
		acpgo.PermissionOptionKindRejectAlways: "reject-always",
	}
	for kind, want := range cases {
		if got := optionKind(kind); got != want {
			t.Errorf("optionKind(%q) = %q, want %q", kind, got, want)
		}
	}
}
