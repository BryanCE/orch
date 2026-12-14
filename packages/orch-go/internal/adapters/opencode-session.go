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
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SessionLaunch is what a launch asks of the session: its model and thinking level, and the variables its tools run with.
type SessionLaunch struct {
	Model    *string              `json:"model,omitempty"`
	Thinking *types.ThinkingLevel `json:"thinking,omitempty"`
	Env      map[string]string    `json:"env"`
}

// ModelRef is a model as opencode's API takes it.
type modelRef struct {
	ProviderID string `json:"providerID"`
	ID         string `json:"id"`
	Variant    string `json:"variant,omitempty"`
}

// PermissionOptions are the replies orch offers for a permission ask, in opencode's reply vocabulary.
var permissionOptions = []orchd.QuestionOption{
	{Id: "once", Label: "Allow once", Kind: orchd.AllowOnce},
	{Id: "always", Label: "Always allow", Kind: orchd.AllowAlways},
	{Id: "reject", Label: "Reject", Kind: orchd.RejectOnce},
}

// IdleOutcomes maps how an idle message closes a turn in presence terms.
var idleOutcomes = map[string]orchd.AgentState{"succeeded": orchd.AgentStateDone, "failed": orchd.AgentStateError, "interrupted": orchd.AgentStateAborted}

func variantName(level types.ThinkingLevel) string {
	if level == types.ThinkingLevelOff {
		return "none"
	}
	return string(level)
}

func parseModel(spec string) (modelRef, error) {
	slash := strings.IndexByte(spec, '/')
	if slash <= 0 || slash == len(spec)-1 {
		return modelRef{}, fmt.Errorf("opencode names a model provider/model; %s is not one", spec)
	}
	return modelRef{ProviderID: spec[:slash], ID: spec[slash+1:]}, nil
}

func dataList(response any) []map[string]any {
	outer, ok := response.(map[string]any)
	if !ok {
		return nil
	}
	items, ok := outer["data"].([]any)
	if !ok {
		return nil
	}
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if record, ok := item.(map[string]any); ok {
			result = append(result, record)
		}
	}
	return result
}

func toolArgument(input any) string {
	record, ok := input.(map[string]any)
	if !ok {
		return ""
	}
	for _, key := range []string{"command", "path", "filePath", "pattern", "url", "query"} {
		if value := text.TextValue(record[key]); value != nil {
			return *value
		}
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

func toolText(content any) string                 { return contentText(content) }
func assistantText(message map[string]any) string { return contentText(message["content"]) }

func contentText(content any) string {
	parts, ok := content.([]any)
	if !ok {
		return ""
	}
	var texts []string
	for _, part := range parts {
		record, ok := part.(map[string]any)
		if !ok || record["type"] != "text" {
			continue
		}
		value := text.TextValue(record["text"])
		if value == nil {
			texts = append(texts, "")
		} else {
			texts = append(texts, *value)
		}
	}
	return strings.Join(texts, "\n")
}

func launchModel(ctx context.Context, server OpencodeServer, spec string, thinking *types.ThinkingLevel, openContext types.SessionOpenContext) (modelRef, error) {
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
		models := dataList(response)
		for _, model := range models {
			if model["providerID"] != ref.ProviderID || model["id"] != ref.ID {
				continue
			}
			if thinking == nil {
				return ref, nil
			}
			var variants []string
			if list, ok := model["variants"].([]any); ok {
				for _, variant := range list {
					if record, ok := variant.(map[string]any); ok {
						if id, ok := record["id"].(string); ok {
							variants = append(variants, id)
						}
					}
				}
			}
			variant := variantName(*thinking)
			for _, offered := range variants {
				if offered == variant {
					ref.Variant = variant
					return ref, nil
				}
			}
			if openContext.Logger != nil {
				modelJSON, _ := json.Marshal(spec)
				thinkingJSON, _ := json.Marshal(*thinking)
				variantsJSON, _ := json.Marshal(strings.Join(variants, ", "))
				openContext.Logger.Warn("opencode.thinking-not-offered", map[string]types.LogValue{"model": modelJSON, "thinking": thinkingJSON, "variants": variantsJSON}, nil)
			}
			return ref, nil
		}
		if !time.Now().Before(deadline) {
			offered := make([]string, 0, len(models))
			for _, model := range models {
				offered = append(offered, fmt.Sprintf("%v/%v", model["providerID"], model["id"]))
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

func sessionPath(sessionID, suffix string) string {
	return "/api/session/" + url.PathEscape(sessionID) + suffix
}

// OpenSessionOn creates a session or checks the recorded one exists, then applies its model and variables.
func OpenSessionOn(ctx context.Context, server OpencodeServer, open types.SessionOpen, launch SessionLaunch, openContext types.SessionOpenContext) (string, error) {
	var model *modelRef
	if launch.Model != nil {
		resolved, err := launchModel(ctx, server, *launch.Model, launch.Thinking, openContext)
		if err != nil {
			return "", err
		}
		model = &resolved
	}
	var sessionID string
	switch request := open.(type) {
	case types.SessionOpenNew:
		body := map[string]any{"location": map[string]string{"directory": request.Cwd}}
		if model != nil {
			body["model"] = model
		}
		created, err := server.Call(ctx, "POST", "/api/session", body)
		if err != nil {
			return "", err
		}
		data, err := DataOf(created, "session create")
		if err != nil {
			return "", err
		}
		id := text.TextValue(data["id"])
		if id == nil {
			return "", fmt.Errorf("opencode created a session without an id")
		}
		sessionID = *id
	case types.SessionOpenExisting:
		if _, err := server.Call(ctx, "GET", sessionPath(request.SessionId, ""), nil); err != nil {
			return "", err
		}
		sessionID = request.SessionId
		if model != nil {
			if _, err := server.Call(ctx, "POST", sessionPath(sessionID, "/model"), map[string]any{"model": model}); err != nil {
				return "", err
			}
		}
	default:
		return "", fmt.Errorf("unknown session open kind %T", open)
	}
	if _, err := server.Call(ctx, "PUT", sessionPath(sessionID, "/environment"), map[string]any{"variables": launch.Env}); err != nil {
		return "", err
	}
	return sessionID, nil
}

// TerminalFollow moves the attached terminal program to a fresh session.
type TerminalFollow func(sessionID string) error

type sessionPending struct{ deliveryID, inboxID string }
type streamNotice struct {
	event  *ServerEvent
	resync bool
	lost   error
}
type sessionLink struct {
	mu                    sync.Mutex
	server                OpencodeServer
	cwd                   string
	launch                SessionLaunch
	follow                TerminalFollow
	events                types.SessionLinkEvents
	openContext           types.SessionOpenContext
	ctx                   context.Context
	cancel                context.CancelFunc
	stop                  func()
	sessionID             string
	current               SessionLaunch
	used, running, closed bool
	pending               []sessionPending
	turnText, turnMessage string
	toolNames, asks       map[string]string
	notices               chan streamNotice
	link                  *opencodeAgentLink
}
type opencodeAgentLink struct{ session *sessionLink }

// DriveSession drives an open session through the shared server until the link closes or the server is lost.
func DriveSession(server OpencodeServer, openedID, cwd string, launch SessionLaunch, follow TerminalFollow, events types.SessionLinkEvents, openContext types.SessionOpenContext) types.HeldSession {
	ctx, cancel := context.WithCancel(context.Background())
	s := &sessionLink{server: server, cwd: cwd, launch: launch, current: launch, follow: follow, events: events, openContext: openContext, ctx: ctx, cancel: cancel, sessionID: openedID, toolNames: map[string]string{}, asks: map[string]string{}, notices: make(chan streamNotice, 64)}
	link := &opencodeAgentLink{session: s}
	s.link = link
	s.stop = server.Listen(sessionListener{notices: s.notices})
	go s.readEvents()
	return types.HeldSession{Link: link, SessionId: openedID, Close: func(context.Context) error { link.Close(); return nil }}
}

type sessionListener struct{ notices chan<- streamNotice }

func (l sessionListener) Event(event ServerEvent) {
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
					s.endTurn(orchd.AgentStateError, &message)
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
				if !s.closed && notice.event.Data["sessionID"] == s.sessionID {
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
func (s *sessionLink) startTurn(id string) {
	s.used = true
	s.running = true
	s.turnText = ""
	s.turnMessage = ""
	s.events.OnTurnStarted(id)
}
func (s *sessionLink) endTurn(state orchd.AgentState, message *string) {
	if !s.running {
		return
	}
	s.running = false
	s.dropAsks()
	s.events.OnTurnEnded(types.TurnOutcome{State: state, Error: message}, s.turnText)
}
func (s *sessionLink) onEvent(event ServerEvent) {
	d := event.Data
	switch event.Type {
	case "session.execution.started":
		s.startTurn(s.shiftPending())
	case "session.inbox.delivered":
		id := fmt.Sprint(d["inboxID"])
		for i, p := range s.pending {
			if p.inboxID == id {
				s.pending = append(s.pending[:i], s.pending[i+1:]...)
				break
			}
		}
	case "session.text.ended":
		textValue := text.TextValue(d["text"])
		value := ""
		if textValue != nil {
			value = *textValue
		}
		message := text.TextValue(d["assistantMessageID"])
		msg := ""
		if message != nil {
			msg = *message
		}
		if msg != "" && msg == s.turnMessage && s.turnText != "" {
			s.turnText += "\n" + value
		} else {
			s.turnText = value
		}
		s.turnMessage = msg
		v := value
		s.emit(orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole("assistant"), Text: &v})
	case "session.tool.input.started":
		id := text.TextValue(d["id"])
		name := text.TextValue(d["name"])
		if id != nil && name != nil {
			s.toolNames[*id] = *name
		}
	case "session.tool.called":
		id := text.TextValue(d["id"])
		key := ""
		if id != nil {
			key = *id
		}
		name := s.toolNames[key]
		if name == "" {
			name = "tool"
		}
		arg := toolArgument(d["input"])
		calls := []orchd.SessionToolCall{{Arg: arg, Name: name}}
		s.emit(orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole("assistant"), ToolCalls: &calls})
	case "session.tool.success", "session.tool.failed":
		id := text.TextValue(d["id"])
		key := ""
		if id != nil {
			key = *id
		}
		name := s.toolNames[key]
		if name == "" {
			name = "tool"
		}
		delete(s.toolNames, key)
		failed := event.Type == "session.tool.failed"
		value := toolText(d["content"])
		if failed {
			if e := RecordAt(d, "error"); e != nil {
				if v := text.TextValue(e["message"]); v != nil {
					value = *v
				}
			}
		}
		tool := name
		flag := failed
		s.emit(orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole("tool"), Tool: &tool, Text: &value, IsError: &flag})
	case "permission.asked":
		s.ask(d)
	case "permission.replied":
		s.settleAsk(d["requestID"])
	case "session.execution.succeeded":
		s.endTurn(orchd.AgentStateDone, nil)
	case "session.execution.failed":
		message := turnFailure(d)
		s.endTurn(orchd.AgentStateError, &message)
	case "session.execution.interrupted":
		s.endTurn(orchd.AgentStateAborted, nil)
	}
}
func (s *sessionLink) ask(request map[string]any) {
	id := text.TextValue(request["id"])
	if id == nil {
		return
	}
	for _, v := range s.asks {
		if v == *id {
			return
		}
	}
	var resources []string
	if list, ok := request["resources"].([]any); ok {
		for _, r := range list {
			if v, ok := r.(string); ok {
				resources = append(resources, v)
			}
		}
	}
	title := text.TextValue(request["message"])
	if title == nil {
		action := text.TextValue(request["action"])
		prefix := "permission"
		if action != nil {
			prefix = *action
		}
		prefix += ": " + strings.Join(resources, ", ")
		title = &prefix
	}
	q := types.SessionAsk{ToolCallId: *id, Title: *title, Options: permissionOptions}
	s.asks[s.events.OnAsk(q)] = *id
}
func (s *sessionLink) settleAsk(id any) {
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
	results := make([]any, 3)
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
	messages := dataList(results[0])
	slices.Reverse(messages)
	s.takeDelivered(messages)
	active := sessionActive(results[1], id)
	lastIdle, lastUser := lastOfType(messages, "idle"), lastOfType(messages, "user")
	if s.running && !active && lastIdle > lastUser {
		s.endIdleTurn(messages, lastIdle)
	} else if !s.running && active {
		s.startTurn(s.shiftPending())
	}
	open := dataList(results[2])
	s.settleClosedAsks(open)
	for _, request := range open {
		s.ask(request)
	}
}

// shiftPending takes the oldest delivery no turn has taken; its id, or "" when none waits.
func (s *sessionLink) shiftPending() string {
	if len(s.pending) == 0 {
		return ""
	}
	oldest := s.pending[0]
	s.pending = s.pending[1:]
	return oldest.deliveryID
}

// takeDelivered drops each pending delivery opencode took in the gap, and starts the turn of one taken while idle.
func (s *sessionLink) takeDelivered(messages []map[string]any) {
	for _, message := range messages {
		index := slices.IndexFunc(s.pending, func(entry sessionPending) bool { return message["id"] == entry.inboxID })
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
func sessionActive(response any, id string) bool {
	record, _ := response.(map[string]any)
	switch active := record["data"].(type) {
	case []any:
		return slices.ContainsFunc(active, func(session any) bool {
			entry, isRecord := session.(map[string]any)
			return isRecord && entry["id"] == id
		})
	case map[string]any:
		_, listed := active[id]
		return listed
	}
	return false
}

// lastOfType is the index of the newest message of one type, or -1.
func lastOfType(messages []map[string]any, kind string) int {
	for index := len(messages) - 1; index >= 0; index-- {
		if messages[index]["type"] == kind {
			return index
		}
	}
	return -1
}

// turnFailure is why opencode says a turn failed.
func turnFailure(record map[string]any) string {
	fallback := "opencode reported the turn failed"
	return text.FirstNonEmptyText(text.TextValue(RecordAt(record, "error")["message"]), &fallback)
}

// endIdleTurn ends the turn an idle message closed in the gap, with the last text the assistant said before it.
func (s *sessionLink) endIdleTurn(messages []map[string]any, lastIdle int) {
	if lastAssistant := lastOfType(messages[:lastIdle], "assistant"); lastAssistant >= 0 {
		if said := assistantText(messages[lastAssistant]); said != "" && said != s.turnText {
			s.turnText = said
			s.emit(orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole("assistant"), Text: &said})
		}
	}
	idle := messages[lastIdle]
	state, known := idleOutcomes[text.FirstNonEmptyText(text.TextValue(idle["outcome"]))]
	if !known {
		state = orchd.AgentStateDone
	}
	var failure *string
	if state == orchd.AgentStateError {
		message := turnFailure(idle)
		failure = &message
	}
	s.endTurn(state, failure)
}

// settleClosedAsks settles each ask opencode no longer holds open.
func (s *sessionLink) settleClosedAsks(open []map[string]any) {
	for _, requestID := range slices.Collect(maps.Values(s.asks)) {
		if !slices.ContainsFunc(open, func(request map[string]any) bool { return request["id"] == requestID }) {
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
	raw, _ := json.Marshal(d.Message)
	var action struct {
		Action string `json:"action"`
	}
	_ = json.Unmarshal(raw, &action)
	switch action.Action {
	case "abort":
		return
	case "dispatch", "message":
		var m struct {
			Text string `json:"text"`
		}
		_ = json.Unmarshal(raw, &m)
		mode := "queue"
		if action.Action == "message" {
			mode = "steer"
		}
		go s.prompt(d, m.Text, mode)
	case "answer":
		var m struct {
			QuestionId string  `json:"questionId"`
			OptionId   *string `json:"optionId"`
		}
		_ = json.Unmarshal(raw, &m)
		s.mu.Lock()
		request := s.asks[m.QuestionId]
		delete(s.asks, m.QuestionId)
		s.mu.Unlock()
		if request == "" || m.OptionId == nil {
			s.events.OnError(fmt.Errorf("No open opencode permission for %s", m.QuestionId))
			return
		}
		go func() {
			_, err := s.server.Call(s.ctx, "POST", sessionPath(s.sessionID, "/permission/"+url.PathEscape(request)+"/reply"), map[string]any{"decision": *m.OptionId})
			if err != nil {
				s.events.OnError(err)
				return
			}
			s.events.OnApplied(d.Id)
			s.mu.Lock()
			if len(s.asks) == 0 {
				s.events.OnAsksSettled()
			}
			s.mu.Unlock()
		}()
	case "model":
		var m struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(raw, &m)
		control.ApplyLinkModel(s.ctx, d, m.Model, func(ctx context.Context, bare string, thinking *types.ThinkingLevel) (control.AppliedModel, error) {
			next, err := parseModel(bare)
			if err != nil {
				return control.AppliedModel{}, err
			}
			if thinking != nil {
				next.Variant = variantName(*thinking)
			}
			_, err = s.server.Call(ctx, "POST", sessionPath(s.sessionID, "/model"), map[string]any{"model": next})
			if err != nil {
				return control.AppliedModel{}, err
			}
			s.mu.Lock()
			s.current.Model = &bare
			s.current.Thinking = thinking
			s.mu.Unlock()
			return control.AppliedModel{Model: bare, Thinking: thinking}, nil
		}, s.events)
	}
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
	response, err := s.server.Call(s.ctx, "POST", sessionPath(id, "/prompt"), map[string]any{"text": value, "delivery": mode})
	if err != nil {
		s.events.OnError(err)
		return
	}
	data, _ := DataOf(response, "prompt")
	inbox := text.TextValue(data["id"])
	inboxID := ""
	if inbox != nil {
		inboxID = *inbox
	}
	s.mu.Lock()
	s.pending = append(s.pending, sessionPending{deliveryID: d.Id, inboxID: inboxID})
	s.mu.Unlock()
	v := value
	s.events.OnEntries([]orchd.SessionViewEntry{{Role: orchd.SessionViewEntryRole("user"), Text: &v}})
	s.events.OnApplied(d.Id)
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
		next, err := OpenSessionOn(s.ctx, s.server, types.SessionOpenNew{Cwd: s.cwd}, current, s.openContext)
		if err != nil {
			return err
		}
		if s.follow != nil {
			if err := s.follow(next); err != nil {
				return err
			}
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
