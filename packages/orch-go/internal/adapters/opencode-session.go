package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	controlLinks "github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// providerID identifies an OpenCode provider.
type providerID string

// modelID identifies an OpenCode model.
type modelID string

// variantID identifies a model variant: a thinking level the model offers.
type variantID string

// messageID identifies an OpenCode message.
type messageID string

// permissionID identifies an OpenCode permission request.
type permissionID string

// inboxID identifies an OpenCode inbox entry.
type inboxID string

// sessionLaunch is what a launch asks of the session: its model and thinking level, and the variables its tools run with.
type sessionLaunch struct {
	Model    orchd.Optional[string]              `json:"model,omitzero"`
	Thinking orchd.Optional[orchd.ThinkingLevel] `json:"thinking,omitzero"`
	Env      map[string]string                   `json:"env"`
}

// ModelRef is a model as opencode's API takes it.
type modelRef struct {
	ProviderID providerID `json:"providerID"`
	ID         modelID    `json:"id"`
	Variant    variantID  `json:"variant,omitempty"`
}

// requestBody is a body orch sends to opencode's server.
type requestBody interface{ requestBody() }

func (sessionCreateBody) requestBody() {}
func (modelBody) requestBody()         {}
func (environmentBody) requestBody()   {}
func (decisionBody) requestBody()      {}
func (promptBody) requestBody()        {}

type sessionLocation struct {
	Directory string `json:"directory"`
}

type sessionCreateBody struct {
	Location sessionLocation `json:"location"`
	Model    *modelRef       `json:"model,omitempty"`
}

type modelBody struct {
	Model *modelRef `json:"model"`
}

type environmentBody struct {
	Variables map[string]string `json:"variables"`
}

type decisionBody struct {
	Decision string `json:"decision"`
}

type promptBody struct {
	Text     string `json:"text"`
	Delivery string `json:"delivery"`
}

// idleOutcomeState maps how an idle message closes a turn to its presence state.
func idleOutcomeState(outcome string) (orchd.AgentState, bool) {
	switch outcome {
	case "succeeded":
		return orchd.AgentStateDone, true
	case "failed":
		return orchd.AgentStateError, true
	case "interrupted":
		return orchd.AgentStateAborted, true
	}
	return "", false
}

func variantName(level types.ThinkingLevel) variantID {
	if level == types.ThinkingLevelOff {
		return "none"
	}
	return variantID(level)
}

func parseModel(spec string) (modelRef, error) {
	slash := strings.IndexByte(spec, '/')
	if slash <= 0 || slash == len(spec)-1 {
		return modelRef{}, fmt.Errorf("opencode names a model provider/model; %s is not one", spec)
	}
	return modelRef{ProviderID: providerID(spec[:slash]), ID: modelID(spec[slash+1:])}, nil
}

type serverModel struct {
	ProviderID providerID `json:"providerID"`
	ID         modelID    `json:"id"`
	Variants   []struct {
		ID variantID `json:"id"`
	} `json:"variants"`
}

type errorRecord struct {
	Message string `json:"message"`
}

type contentPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type sessionMessage struct {
	ID      messageID     `json:"id"`
	Type    string        `json:"type"`
	Outcome string        `json:"outcome"`
	Error   errorRecord   `json:"error"`
	Content []contentPart `json:"content"`
}

type permissionRequest struct {
	ID        permissionID `json:"id"`
	Message   string       `json:"message"`
	Action    string       `json:"action"`
	Resources []string     `json:"resources"`
}

type idRecord struct {
	ID types.SessionId `json:"id"`
}

type toolInput struct {
	Command  string `json:"command"`
	Path     string `json:"path"`
	FilePath string `json:"filePath"`
	Pattern  string `json:"pattern"`
	URL      string `json:"url"`
	Query    string `json:"query"`
}

func toolArgument(input json.RawMessage) string {
	if len(input) == 0 || input[0] != '{' {
		return ""
	}
	fields, err := decodeLoose[toolInput](input)
	if err != nil {
		return ""
	}
	for _, field := range []string{fields.Command, fields.Path, fields.FilePath, fields.Pattern, fields.URL, fields.Query} {
		if value := text.TextString(field); value.Set {
			return value.Value
		}
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

func contentText(parts []contentPart) string {
	var texts []string
	for _, part := range parts {
		if part.Type != "text" {
			continue
		}
		texts = append(texts, js.Trim(part.Text))
	}
	return strings.Join(texts, "\n")
}

// withThinking is ref with the model's variant for the thinking level, when it offers one; a level
// it does not offer is warned about and dropped.
func withThinking(ref modelRef, model serverModel, spec string, thinking orchd.Optional[types.ThinkingLevel], logger types.Logger) modelRef {
	if !thinking.Set {
		return ref
	}
	offered := make([]string, 0, len(model.Variants))
	for _, variant := range model.Variants {
		offered = append(offered, string(variant.ID))
	}
	variant := variantName(thinking.Value)
	if slices.Contains(offered, string(variant)) {
		ref.Variant = variant
		return ref
	}
	if logger != nil {
		logger.Warn("opencode.thinking-not-offered", orchlog.Text("model", spec), orchlog.Text("thinking", string(thinking.Value)), orchlog.Text("variants", strings.Join(offered, ", ")))
	}
	return ref
}

func launchModel(ctx context.Context, server opencodeServer, spec string, thinking orchd.Optional[types.ThinkingLevel], openContext types.SessionOpenContext) (modelRef, error) {
	ref, err := parseModel(spec)
	if err != nil {
		return modelRef{}, err
	}
	settings := openContext.Settings()
	wait := time.Duration(settings.Timeouts.ServerReadyMS) * time.Millisecond
	poll := time.Duration(settings.Timeouts.SpawnAttachPollMS) * time.Millisecond
	deadline := time.Now().Add(wait)
	for {
		response, callErr := server.Call(ctx, "GET", "/api/model", nil)
		if callErr != nil {
			return modelRef{}, callErr
		}
		models := dataRecords[serverModel](response)
		index := slices.IndexFunc(models, func(model serverModel) bool { return model.ProviderID == ref.ProviderID && model.ID == ref.ID })
		if index >= 0 {
			return withThinking(ref, models[index], spec, thinking, openContext.Logger), nil
		}
		if !time.Now().Before(deadline) {
			offered := make([]string, 0, len(models))
			for _, model := range models {
				offered = append(offered, string(model.ProviderID)+"/"+string(model.ID))
			}
			return modelRef{}, fmt.Errorf("opencode offers no model %s; it offers %s", spec, strings.Join(offered, ", "))
		}
		timer := time.NewTimer(poll)
		select {
		case <-ctx.Done():
			timer.Stop()
			return modelRef{}, ctx.Err()
		case <-timer.C:
		}
	}
}

func sessionPath(sessionID types.SessionId, suffix string) string {
	return "/api/session/" + url.PathEscape(string(sessionID)) + suffix
}

// openSessionID creates a session on the model, or checks the recorded one exists and moves it to
// the model, and returns its id.
func openSessionID(ctx context.Context, server opencodeServer, open types.SessionOpen, model *modelRef) (types.SessionId, error) {
	switch request := open.(type) {
	case types.SessionOpenNew:
		body := sessionCreateBody{Location: sessionLocation{Directory: request.Cwd}, Model: model}
		created, err := server.Call(ctx, "POST", "/api/session", body)
		if err != nil {
			return "", err
		}
		data, err := dataRecord[idRecord](created, "session create")
		if err != nil {
			return "", err
		}
		id := text.TextString(string(data.ID))
		if !id.Set {
			return "", fmt.Errorf("opencode created a session without an id")
		}
		return types.SessionId(id.Value), nil
	case types.SessionOpenExisting:
		if _, err := server.Call(ctx, "GET", sessionPath(request.SessionId, ""), nil); err != nil {
			return "", err
		}
		if model != nil {
			if _, err := server.Call(ctx, "POST", sessionPath(request.SessionId, "/model"), modelBody{Model: model}); err != nil {
				return "", err
			}
		}
		return request.SessionId, nil
	default:
		return "", fmt.Errorf("unknown session open kind %T", open)
	}
}

// openSessionOn creates a session or checks the recorded one exists, then applies its model and variables.
func openSessionOn(ctx context.Context, server opencodeServer, open types.SessionOpen, launch sessionLaunch, openContext types.SessionOpenContext) (types.SessionId, error) {
	var model *modelRef
	if launch.Model.Set {
		resolved, err := launchModel(ctx, server, launch.Model.Value, launch.Thinking, openContext)
		if err != nil {
			return "", err
		}
		model = &resolved
	}
	sessionID, err := openSessionID(ctx, server, open, model)
	if err != nil {
		return "", err
	}
	if _, err := server.Call(ctx, "PUT", sessionPath(sessionID, "/environment"), environmentBody{Variables: launch.Env}); err != nil {
		return "", err
	}
	return sessionID, nil
}

// terminalFollow moves the attached terminal program to a fresh session.
type terminalFollow func(sessionID types.SessionId) error

// followNothing is the follow of a session that no terminal program attaches to.
func followNothing(types.SessionId) error { return nil }

type sessionPending struct {
	deliveryID types.DeliveryId
	inbox      inboxID
}
type streamNotice struct {
	event  *serverEvent
	resync bool
	lost   error
}
type sessionLink struct {
	mu                    sync.Mutex
	server                opencodeServer
	cwd                   string
	launch                sessionLaunch
	follow                terminalFollow
	events                types.SessionLinkEvents
	openContext           types.SessionOpenContext
	ctx                   context.Context
	cancel                context.CancelFunc
	stop                  func()
	sessionID             types.SessionId
	current               sessionLaunch
	used, running, closed bool
	pending               []sessionPending
	turnText, turnMessage string
	toolNames             map[string]string
	asks                  map[types.QuestionId]string
	notices               chan streamNotice
	link                  *opencodeAgentLink
}
type opencodeAgentLink struct{ session *sessionLink }

// driveSession drives an open session through the shared server until the link closes or the server is lost.
func driveSession(server opencodeServer, openedID types.SessionId, cwd string, launch sessionLaunch, follow terminalFollow, events types.SessionLinkEvents, openContext types.SessionOpenContext) types.HeldSession {
	ctx, cancel := context.WithCancel(context.Background())
	s := &sessionLink{server: server, cwd: cwd, launch: launch, current: launch, follow: follow, events: events, openContext: openContext, ctx: ctx, cancel: cancel, sessionID: openedID, toolNames: map[string]string{}, asks: map[types.QuestionId]string{}, notices: make(chan streamNotice, 64)}
	link := &opencodeAgentLink{session: s}
	s.link = link
	s.stop = server.Listen(sessionListener{notices: s.notices})
	go s.readEvents()
	return types.HeldSession{Link: link, SessionId: openedID, Close: func(context.Context) error { link.Close(); return nil }}
}

type sessionListener struct{ notices chan<- streamNotice }

func (l sessionListener) Event(event serverEvent) {
	copy := event
	select {
	case l.notices <- streamNotice{event: &copy}:
	default:
	}
}
func (l sessionListener) Resync() {
	select {
	case l.notices <- streamNotice{resync: true}:
	default:
	}
}
func (l sessionListener) Lost(err error) {
	select {
	case l.notices <- streamNotice{lost: err}:
	default:
	}
}
func (s *sessionLink) readEvents() {
	for {
		select {
		case <-s.ctx.Done():
			return
		case notice := <-s.notices:
			if notice.lost != nil {
				s.mu.Lock()
				if !s.closed {
					message := notice.lost.Error()
					s.endTurn(orchd.AgentStateError, orchd.Some(message))
					s.events.OnError(notice.lost)
				}
				s.mu.Unlock()
				continue
			}
			if notice.resync {
				go s.catchUp()
				continue
			}
			if notice.event != nil {
				s.mu.Lock()
				if !s.closed && eventSessionID(notice.event.Data) == s.sessionID {
					s.onEvent(*notice.event)
				}
				s.mu.Unlock()
			}
		}
	}
}
func (s *sessionLink) emit(entries ...orchd.SessionViewEntry) {
	if len(entries) > 0 {
		s.events.OnEntries(entries)
	}
}
func (s *sessionLink) dropAsks() {
	for id := range s.asks {
		s.events.OnAskDropped(id)
	}
	clear(s.asks)
}
func (s *sessionLink) startTurn(id types.DeliveryId) {
	s.used = true
	s.running = true
	s.turnText = ""
	s.turnMessage = ""
	s.events.OnTurnStarted(id)
}
func (s *sessionLink) endTurn(state orchd.AgentState, message orchd.Optional[string]) {
	if !s.running {
		return
	}
	s.running = false
	s.dropAsks()
	s.events.OnTurnEnded(types.TurnOutcome{State: state, Error: message}, s.turnText)
}
func eventSessionID(data json.RawMessage) types.SessionId {
	event, err := decodeLoose[struct {
		SessionID types.SessionId `json:"sessionID"`
	}](data)
	if err != nil {
		return ""
	}
	return event.SessionID
}

type toolFinished struct {
	ID      types.ToolCallId `json:"id"`
	Content []contentPart    `json:"content"`
	Error   errorRecord      `json:"error"`
	failed  bool
}
type executionStarted struct{}
type inboxDelivered struct {
	InboxID inboxID `json:"inboxID"`
}
type textEnded struct {
	Text               string    `json:"text"`
	AssistantMessageID messageID `json:"assistantMessageID"`
}
type toolInputStarted struct {
	ID   types.ToolCallId `json:"id"`
	Name string           `json:"name"`
}
type toolCalled struct {
	ID    types.ToolCallId `json:"id"`
	Input json.RawMessage  `json:"input"`
}
type permissionReplied struct {
	RequestID types.RequestId `json:"requestID"`
}
type executionEnded struct {
	state orchd.AgentState
	Error errorRecord `json:"error"`
}

// sessionEvent is one stream event of a session, decoded into the shape its type names.
type sessionEvent interface{ sessionEvent() }

func (toolFinished) sessionEvent()      {}
func (executionStarted) sessionEvent()  {}
func (inboxDelivered) sessionEvent()    {}
func (textEnded) sessionEvent()         {}
func (toolInputStarted) sessionEvent()  {}
func (toolCalled) sessionEvent()        {}
func (permissionRequest) sessionEvent() {}
func (permissionReplied) sessionEvent() {}
func (executionEnded) sessionEvent()    {}

func parseSessionEvent(event serverEvent) (sessionEvent, error) {
	switch event.Type {
	case "session.execution.started":
		return executionStarted{}, nil
	case "session.inbox.delivered":
		return decodeLoose[inboxDelivered](event.Data)
	case "session.text.ended":
		return decodeLoose[textEnded](event.Data)
	case "session.tool.input.started":
		return decodeLoose[toolInputStarted](event.Data)
	case "session.tool.called":
		return decodeLoose[toolCalled](event.Data)
	case "session.tool.success", "session.tool.failed":
		finished, err := decodeLoose[toolFinished](event.Data)
		finished.failed = event.Type == "session.tool.failed"
		return finished, err
	case "permission.asked":
		return decodeLoose[permissionRequest](event.Data)
	case "permission.replied":
		return decodeLoose[permissionReplied](event.Data)
	case "session.execution.succeeded":
		return executionEnded{state: orchd.AgentStateDone}, nil
	case "session.execution.failed":
		ended, err := decodeLoose[executionEnded](event.Data)
		ended.state = orchd.AgentStateError
		return ended, err
	case "session.execution.interrupted":
		return executionEnded{state: orchd.AgentStateAborted}, nil
	}
	return nil, nil
}

func (s *sessionLink) toolName(id string) string {
	if name := s.toolNames[id]; name != "" {
		return name
	}
	return "tool"
}

func (s *sessionLink) onEvent(raw serverEvent) {
	event, err := parseSessionEvent(raw)
	if err != nil {
		return
	}
	switch event := event.(type) {
	case executionStarted:
		s.startTurn(s.shiftPending())
	case inboxDelivered:
		s.dropPending(event)
	case textEnded:
		s.sayText(event)
	case toolInputStarted:
		s.rememberToolName(event)
	case toolCalled:
		key := js.Trim(string(event.ID))
		calls := []orchd.SessionToolCall{{Arg: toolArgument(event.Input), Name: s.toolName(key)}}
		s.emit(orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole("assistant"), ToolCalls: calls})
	case toolFinished:
		s.finishTool(event)
	case permissionRequest:
		s.ask(event)
	case permissionReplied:
		s.settleAsk(string(event.RequestID))
	case executionEnded:
		s.endTurn(event.state, executionFailure(event))
	}
}

// rememberToolName keeps the name a tool call starts with, for the call's later events.
func (s *sessionLink) rememberToolName(event toolInputStarted) {
	id, name := text.TextString(string(event.ID)), text.TextString(event.Name)
	if id.Set && name.Set {
		s.toolNames[id.Value] = name.Value
	}
}

// dropPending forgets the pending delivery the inbox delivered.
func (s *sessionLink) dropPending(delivered inboxDelivered) {
	for i, p := range s.pending {
		if delivered.InboxID != "" && p.inbox == delivered.InboxID {
			s.pending = append(s.pending[:i], s.pending[i+1:]...)
			return
		}
	}
}

// sayText shows a finished text, joining it to the turn's text when it continues the same message.
func (s *sessionLink) sayText(event textEnded) {
	said := js.Trim(event.Text)
	message := js.Trim(string(event.AssistantMessageID))
	if message != "" && message == s.turnMessage && s.turnText != "" {
		s.turnText += "\n" + said
	} else {
		s.turnText = said
	}
	s.turnMessage = message
	s.emit(orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole("assistant"), Text: said})
}

// finishTool shows a finished tool call's output, or its failure, and forgets its name.
func (s *sessionLink) finishTool(event toolFinished) {
	key := js.Trim(string(event.ID))
	tool := s.toolName(key)
	delete(s.toolNames, key)
	said := contentText(event.Content)
	if failure := text.TextString(event.Error.Message); event.failed && failure.Set {
		said = failure.Value
	}
	s.emit(orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole("tool"), Tool: tool, Text: said, IsError: orchd.Some(event.failed)})
}

func executionFailure(ended executionEnded) orchd.Optional[string] {
	if ended.state != orchd.AgentStateError {
		return orchd.Optional[string]{}
	}
	return orchd.Some(turnFailure(ended.Error))
}

func (s *sessionLink) ask(request permissionRequest) {
	id := text.TextString(string(request.ID))
	if !id.Set {
		return
	}
	for _, v := range s.asks {
		if v == id.Value {
			return
		}
	}
	title := text.TextString(request.Message).Else(text.TextString(request.Action).Else("permission").Value + ": " + strings.Join(request.Resources, ", ")).Value
	q := types.SessionAsk{ToolCallId: types.ToolCallId(id.Value), Title: title, Options: []orchd.QuestionOption{
		{Id: "once", Label: "Allow once", Kind: orchd.AllowOnce},
		{Id: "always", Label: "Always allow", Kind: orchd.AllowAlways},
		{Id: "reject", Label: "Reject", Kind: orchd.RejectOnce},
	}}
	s.asks[types.QuestionId(s.events.OnAsk(q))] = id.Value
}
func (s *sessionLink) settleAsk(id string) {
	for q, request := range s.asks {
		if id == request {
			delete(s.asks, q)
			s.events.OnAskDropped(q)
			if len(s.asks) == 0 {
				s.events.OnAsksSettled()
			}
		}
	}
}
func (s *sessionLink) catchUp() {
	id := s.sessionID
	limit := s.openContext.Settings().Servers.BackfillMessages
	results := make([]json.RawMessage, 3)
	errs := make([]error, 3)
	paths := []struct{ method, path string }{{"GET", sessionPath(id, "/message") + "?order=desc&limit=" + fmt.Sprint(limit)}, {"GET", "/api/session/active"}, {"GET", sessionPath(id, "/permission")}}
	var wg sync.WaitGroup
	for i, p := range paths {
		wg.Add(1)
		go func(i int, p struct{ method, path string }) {
			defer wg.Done()
			results[i], errs[i] = s.server.Call(s.ctx, p.method, p.path, nil)
		}(i, p)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			s.events.OnError(fmt.Errorf("opencode catch-up after a stream gap failed: %s", err))
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || id != s.sessionID {
		return
	}
	// Oldest first.
	messages := dataRecords[sessionMessage](results[0])
	slices.Reverse(messages)
	s.takeDelivered(messages)
	active := sessionActive(results[1], id)
	lastIdle, lastUser := lastOfType(messages, "idle"), lastOfType(messages, "user")
	if s.running && !active && lastIdle > lastUser {
		s.endIdleTurn(messages, lastIdle)
	} else if !s.running && active {
		s.startTurn(s.shiftPending())
	}
	open := dataRecords[permissionRequest](results[2])
	s.settleClosedAsks(open)
	for _, request := range open {
		s.ask(request)
	}
}

// shiftPending takes the oldest delivery no turn has taken; its id, or "" when none waits.
func (s *sessionLink) shiftPending() types.DeliveryId {
	if len(s.pending) == 0 {
		return ""
	}
	oldest := s.pending[0]
	s.pending = s.pending[1:]
	return oldest.deliveryID
}

// takeDelivered drops each pending delivery opencode took in the gap, and starts the turn of one taken while idle.
func (s *sessionLink) takeDelivered(messages []sessionMessage) {
	for _, message := range messages {
		index := slices.IndexFunc(s.pending, func(entry sessionPending) bool { return entry.inbox != "" && string(message.ID) == string(entry.inbox) })
		if index < 0 {
			continue
		}
		taken := s.pending[index]
		s.pending = slices.Delete(s.pending, index, index+1)
		if !s.running {
			s.startTurn(taken.deliveryID)
		}
	}
}

// sessionActive reports whether opencode lists the session as running: an entry of a list, or a key of a record.
func sessionActive(response json.RawMessage, id types.SessionId) bool {
	active := envelopeData(response)
	if len(active) == 0 {
		return false
	}
	switch active[0] {
	case '[':
		return slices.ContainsFunc(dataRecords[idRecord](response), func(session idRecord) bool { return session.ID == id })
	case '{':
		sessions, err := decodeLoose[map[string]json.RawMessage](active)
		_, listed := sessions[string(id)]
		return err == nil && listed
	}
	return false
}

// lastOfType is the index of the newest message of one type, or -1.
func lastOfType(messages []sessionMessage, kind string) int {
	for index := len(messages) - 1; index >= 0; index-- {
		if messages[index].Type == kind {
			return index
		}
	}
	return -1
}

// turnFailure is why opencode says a turn failed.
func turnFailure(failure errorRecord) string {
	return text.TextString(failure.Message).Else("opencode reported the turn failed").Value
}

// endIdleTurn ends the turn an idle message closed in the gap, with the last text the assistant said before it.
func (s *sessionLink) endIdleTurn(messages []sessionMessage, lastIdle int) {
	if lastAssistant := lastOfType(messages[:lastIdle], "assistant"); lastAssistant >= 0 {
		if said := contentText(messages[lastAssistant].Content); said != "" && said != s.turnText {
			s.turnText = said
			s.emit(orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole("assistant"), Text: said})
		}
	}
	idle := messages[lastIdle]
	state, known := idleOutcomeState(js.Trim(idle.Outcome))
	if !known {
		state = orchd.AgentStateDone
	}
	var failure orchd.Optional[string]
	if state == orchd.AgentStateError {
		failure = orchd.Some(turnFailure(idle.Error))
	}
	s.endTurn(state, failure)
}

// settleClosedAsks settles each ask opencode no longer holds open.
func (s *sessionLink) settleClosedAsks(open []permissionRequest) {
	for _, requestID := range slices.Collect(maps.Values(s.asks)) {
		if !slices.ContainsFunc(open, func(request permissionRequest) bool { return string(request.ID) == requestID }) {
			s.settleAsk(requestID)
		}
	}
}
func (l *opencodeAgentLink) Takes() []types.BridgeAction {
	return []types.BridgeAction{"dispatch", "message", "answer", "model"}
}
func (l *opencodeAgentLink) Push(d orchd.BridgeDelivery) {
	s := l.session
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		s.events.OnError(controlLinks.ClosedLinkError("opencode", d))
		return
	}
	kind, err := d.Message.Kind()
	if err != nil {
		s.events.OnError(err)
		return
	}
	switch kind {
	case orchd.BridgeMessageKindAbort:
	case orchd.BridgeMessageKindDispatch:
		message, err := d.Message.AsDispatch()
		s.promptFrom(d, message.Text, "queue", err)
	case orchd.BridgeMessageKindMessage:
		message, err := d.Message.AsMessage()
		s.promptFrom(d, message.Text, "steer", err)
	case orchd.BridgeMessageKindAnswer:
		message, err := d.Message.AsAnswer()
		if err != nil {
			s.events.OnError(err)
			return
		}
		s.answer(d, message)
	case orchd.BridgeMessageKindModel:
		message, err := d.Message.AsModel()
		if err != nil {
			s.events.OnError(err)
			return
		}
		s.switchModel(d, message.Model)
	default:
		s.events.OnError(fmt.Errorf("unknown bridge action %q", kind))
	}
}

func (s *sessionLink) promptFrom(d orchd.BridgeDelivery, value, mode string, err error) {
	if err != nil {
		s.events.OnError(err)
		return
	}
	go s.prompt(d, value, mode)
}

func (s *sessionLink) answer(d orchd.BridgeDelivery, message orchd.BridgeMessageAnswer) {
	s.mu.Lock()
	request := s.asks[types.QuestionId(message.QuestionId)]
	delete(s.asks, types.QuestionId(message.QuestionId))
	s.mu.Unlock()
	if request == "" || !message.OptionId.Set {
		s.events.OnError(fmt.Errorf("No open opencode permission for %s", message.QuestionId))
		return
	}
	go func() {
		_, err := s.server.Call(s.ctx, "POST", sessionPath(s.sessionID, "/permission/"+url.PathEscape(request)+"/reply"), decisionBody{Decision: message.OptionId.Value})
		if err != nil {
			s.events.OnError(err)
			return
		}
		s.events.OnApplied(types.DeliveryId(d.Id))
		s.mu.Lock()
		if len(s.asks) == 0 {
			s.events.OnAsksSettled()
		}
		s.mu.Unlock()
	}()
}

func (s *sessionLink) switchModel(d orchd.BridgeDelivery, model string) {
	control.ApplyLinkModel(s.ctx, d, model, func(ctx context.Context, bare string, thinking orchd.Optional[types.ThinkingLevel]) (control.AppliedModel, error) {
		next, err := parseModel(bare)
		if err != nil {
			return control.AppliedModel{}, err
		}
		if thinking.Set {
			next.Variant = variantName(thinking.Value)
		}
		if _, err = s.server.Call(ctx, "POST", sessionPath(s.sessionID, "/model"), modelBody{Model: &next}); err != nil {
			return control.AppliedModel{}, err
		}
		s.mu.Lock()
		s.current.Model = orchd.Some(bare)
		s.current.Thinking = thinking
		s.mu.Unlock()
		return control.AppliedModel{Model: bare, Thinking: thinking}, nil
	}, s.events)
}

func (s *sessionLink) prompt(d orchd.BridgeDelivery, value, mode string) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.used = true
	id := s.sessionID
	s.mu.Unlock()
	response, err := s.server.Call(s.ctx, "POST", sessionPath(id, "/prompt"), promptBody{Text: value, Delivery: mode})
	if err != nil {
		s.events.OnError(err)
		return
	}
	data, _ := dataRecord[idRecord](response, "prompt")
	inbox := inboxID(text.TextString(string(data.ID)).Value)
	s.mu.Lock()
	s.pending = append(s.pending, sessionPending{deliveryID: types.DeliveryId(d.Id), inbox: inbox})
	s.mu.Unlock()
	v := value
	s.events.OnEntries([]orchd.SessionViewEntry{{Role: orchd.SessionViewEntryRole("user"), Text: v}})
	s.events.OnApplied(types.DeliveryId(d.Id))
}
func (l *opencodeAgentLink) Abort() func() {
	s := l.session
	s.mu.Lock()
	s.dropAsks()
	id := s.sessionID
	s.mu.Unlock()
	return func() {
		go func() {
			if _, err := s.server.Call(s.ctx, "POST", sessionPath(id, "/interrupt"), nil); err != nil {
				s.events.OnError(fmt.Errorf("opencode interrupt failed: %s", err))
			}
		}()
	}
}
func (l *opencodeAgentLink) Reset() func() error {
	return func() error {
		s := l.session
		s.mu.Lock()
		if s.running {
			s.mu.Unlock()
			return fmt.Errorf("a turn is running; abort it before starting a new conversation")
		}
		if !s.used {
			id := s.sessionID
			s.mu.Unlock()
			s.events.OnReset(id)
			return nil
		}
		current := s.current
		s.mu.Unlock()
		next, err := openSessionOn(s.ctx, s.server, types.SessionOpenNew{Cwd: s.cwd}, current, s.openContext)
		if err != nil {
			return err
		}
		if err := s.follow(next); err != nil {
			return err
		}
		s.mu.Lock()
		s.pending = nil
		s.dropAsks()
		s.sessionID = next
		s.used = false
		s.mu.Unlock()
		s.events.OnReset(next)
		return nil
	}
}
func (l *opencodeAgentLink) Close() {
	s := l.session
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.pending = nil
	s.dropAsks()
	stop := s.stop
	s.cancel()
	s.mu.Unlock()
	if stop != nil {
		stop()
	}
}
