package acp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"sync"

	acpgo "github.com/BryanCE/orch/packages/acp-go"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AcpStreams are the agent process's stdin and stdout.
type AcpStreams struct {
	// Input is the agent's stdin: what the client writes.
	Input io.Writer
	// Output is the agent's stdout: what the client reads.
	Output io.Reader
}

// acpOpenKind identifies how a conversation is opened.
type acpOpenKind string

const (
	// AcpOpenKindNew starts a new conversation.
	AcpOpenKindNew acpOpenKind = "new"
	// AcpOpenKindExisting loads the session when the agent offers load, else resumes it.
	AcpOpenKindExisting acpOpenKind = "existing"
	// AcpOpenKindLoad loads the session and replays the whole conversation as updates.
	AcpOpenKindLoad acpOpenKind = "load"
	// AcpOpenKindResume resumes the session without replaying it.
	AcpOpenKindResume acpOpenKind = "resume"
)

// Valid reports whether the open kind is declared.
func (v acpOpenKind) Valid() bool {
	return v == AcpOpenKindNew || v == AcpOpenKindExisting || v == AcpOpenKindLoad || v == AcpOpenKindResume
}

// AcpOpen is how to open the conversation. `existing` loads the session when the agent offers load,
// else resumes it.
type AcpOpen interface {
	// Kind identifies the shape.
	Kind() acpOpenKind
}

// AcpOpenNew starts a new conversation in a working directory.
type AcpOpenNew struct {
	// Cwd is the session's working directory.
	Cwd string `json:"cwd"`
}

// AcpOpenExisting reopens a recorded session, by load when the agent offers it, else by resume.
type AcpOpenExisting struct {
	// Cwd is the session's working directory.
	Cwd string `json:"cwd"`
	// SessionId is the recorded session.
	SessionId string `json:"sessionId"`
}

// acpOpenLoad loads a recorded session.
type acpOpenLoad struct {
	// Cwd is the session's working directory.
	Cwd string `json:"cwd"`
	// SessionId is the recorded session.
	SessionId string `json:"sessionId"`
}

// acpOpenResume resumes a recorded session.
type acpOpenResume struct {
	// Cwd is the session's working directory.
	Cwd string `json:"cwd"`
	// SessionId is the recorded session.
	SessionId string `json:"sessionId"`
}

// Kind identifies this as a new conversation.
func (AcpOpenNew) Kind() acpOpenKind { return AcpOpenKindNew }

// Kind identifies this as an existing session.
func (AcpOpenExisting) Kind() acpOpenKind { return AcpOpenKindExisting }

// Kind identifies this as a load.
func (acpOpenLoad) Kind() acpOpenKind { return AcpOpenKindLoad }

// Kind identifies this as a resume.
func (acpOpenResume) Kind() acpOpenKind { return AcpOpenKindResume }

// openCwd is the working directory an open request names.
func openCwd(open AcpOpen) string {
	switch o := open.(type) {
	case AcpOpenNew:
		return o.Cwd
	case AcpOpenExisting:
		return o.Cwd
	case acpOpenLoad:
		return o.Cwd
	case acpOpenResume:
		return o.Cwd
	}
	return ""
}

// openSessionID is the recorded session an open request names, when it names one.
func openSessionID(open AcpOpen) (string, bool) {
	switch o := open.(type) {
	case AcpOpenExisting:
		return o.SessionId, true
	case acpOpenLoad:
		return o.SessionId, true
	case acpOpenResume:
		return o.SessionId, true
	}
	return "", false
}

// acpSessionHandlers receives updates and answers independent permission requests.
type acpSessionHandlers interface {
	// OnUpdate receives one update of the session.
	OnUpdate(update acpgo.SessionUpdate)
	// OnPermission answers a permission request with the id of the chosen option, or absent for none.
	// It blocks until there is an answer and returns when ctx ends.
	OnPermission(ctx context.Context, ask types.SessionAsk) (orchd.Optional[string], error)
	// OnLoad is called once, before a `session/load` request replays the whole conversation as updates.
	OnLoad()
}

// acpOffer is what the agent said it supports.
type acpOffer struct {
	// Load is whether the agent offers `session/load`.
	Load bool
	// Resume is whether the agent offers `session/resume`.
	Resume bool
	// Close is whether the agent offers `session/close`.
	Close bool
	// ModelOption is the id of the option that selects the model, or nil when there is none.
	ModelOption types.Null[string]
}

// AcpClientInfo is the client identity sent during initialization.
type AcpClientInfo struct {
	// Name is the client's name.
	Name string
	// Version is the client's version.
	Version string
}

// AcpSession is one conversation on a live ACP connection.
type AcpSession interface {
	// SessionID is the conversation's id now. Renew replaces it.
	SessionID() string
	// Offer is what the agent said it supports.
	Offer() acpOffer
	// Prompt sends one prompt and returns why the turn stopped.
	Prompt(ctx context.Context, text string) (acpgo.StopReason, error)
	// Cancel cancels the running turn and every open permission ask.
	Cancel(ctx context.Context) error
	// SetMode selects a session mode.
	SetMode(ctx context.Context, modeID string) error
	// SetModel selects one of the values the agent's model option offers; any other value is an error.
	SetModel(ctx context.Context, value string) error
	// SetThinking selects a thinking level the agent's thought-level option offers. It answers false,
	// and sends nothing, when the agent has no such option for the current model or does not offer the
	// level: it keeps its own.
	SetThinking(ctx context.Context, level string) (bool, error)
	// Renew starts a fresh conversation on the same connection, carrying over every selected option,
	// model first. It closes the old one when the agent offers close. It answers the new session id.
	Renew(ctx context.Context) (string, error)
	// Close closes the session and ends the connection.
	Close(ctx context.Context) error
	// Ended is closed once the connection has ended.
	Ended() <-chan struct{}
}

// thoughtLevel is the ACP category of the option that selects a thinking level.
const thoughtLevel = "thought_level"

// modelCategory is the ACP category of the option that selects the model.
const modelCategory = "model"

// selectValues is every value a select option offers, across its groups. A non-select option offers none.
func selectValues(option acpgo.SessionConfigOption) []string {
	var values []acpgo.SessionConfigValueId
	switch selection := option.Kind.(type) {
	case acpgo.SessionConfigSelect:
		values = selection.Values()
	default:
		return nil
	}
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = string(value)
	}
	return out
}

// selectedValue is the value a select option has selected now, and false for any other option.
func selectedValue(option acpgo.SessionConfigOption) (string, bool) {
	switch selection := option.Kind.(type) {
	case acpgo.SessionConfigSelect:
		return string(selection.CurrentValue), true
	default:
		return "", false
	}
}

// categoryOf is the category of an option, empty when it has none.
func categoryOf(option acpgo.SessionConfigOption) string {
	if option.Category == nil {
		return ""
	}
	return string(*option.Category)
}

// optionKind is the kind a question option reports for a permission option kind.
func optionKind(kind acpgo.PermissionOptionKind) string {
	switch kind {
	case acpgo.PermissionOptionKindAllowOnce:
		return "allow-once"
	case acpgo.PermissionOptionKindAllowAlways:
		return "allow-always"
	case acpgo.PermissionOptionKindRejectOnce:
		return "reject-once"
	case acpgo.PermissionOptionKindRejectAlways:
		return "reject-always"
	}
	return ""
}

// AcpAgentProbe is what an agent says about itself at initialization.
type AcpAgentProbe struct {
	// Name is the agent's name, nil when it gave none.
	Name orchd.Optional[string] `json:"name"`
	// Version is the agent's version, nil when it gave none.
	Version orchd.Optional[string] `json:"version"`
	// ProtocolVersion is the protocol version the agent answered with.
	ProtocolVersion int64 `json:"protocolVersion"`
	// Load is whether the agent offers `session/load`.
	Load bool `json:"load"`
	// Resume is whether the agent offers `session/resume`.
	Resume bool `json:"resume"`
}

// initializeAgent sends initialize and returns the agent's answer. Every ACP entry point shares this request.
func initializeAgent(ctx context.Context, conn *acpgo.Conn, info AcpClientInfo) (acpgo.InitializeResponse, error) {
	params := acpgo.InitializeRequest{ProtocolVersion: acpgo.ProtocolVersion, ClientInfo: &acpgo.Implementation{Name: info.Name, Version: info.Version}}
	var initialized acpgo.InitializeResponse
	err := conn.Call(ctx, acpgo.MethodInitialize, params, &initialized)
	return initialized, err
}

// offeredSessions says which ways to reopen a session the agent said it supports.
type sessionOffers struct {
	load    bool
	resume  bool
	closing bool
}

func offeredSessions(initialized acpgo.InitializeResponse) sessionOffers {
	caps := initialized.AgentCapabilities
	return sessionOffers{load: caps.LoadSession, resume: caps.SessionCapabilities.Resume != nil, closing: caps.SessionCapabilities.Close != nil}
}

// ProbeAcpAgent connects, initializes, and reports who the agent is and which ways it reopens a
// session. It opens no session and ends the connection.
func ProbeAcpAgent(ctx context.Context, streams AcpStreams, info AcpClientInfo) (probe AcpAgentProbe, retErr error) {
	conn := acpgo.NewConn(streams.Output, streams.Input, nil)
	defer func() {
		if err := conn.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close ACP connection: %w", err))
		}
		<-conn.Done()
	}()
	initialized, err := initializeAgent(ctx, conn, info)
	if err != nil {
		return AcpAgentProbe{}, err
	}
	offers := offeredSessions(initialized)
	probe = AcpAgentProbe{ProtocolVersion: int64(initialized.ProtocolVersion), Load: offers.load, Resume: offers.resume}
	if agent := initialized.AgentInfo; agent != nil {
		name, version := agent.Name, agent.Version
		probe.Name, probe.Version = orchd.Some(name), orchd.Some(version)
	}
	return probe, nil
}

// carriedOption is a selected option kept across a renewal.
type carriedOption struct {
	category string
	id       string
	value    string
}

// acpSession is the AcpSession over one connection.
type acpSession struct {
	conn     *acpgo.Conn
	handlers acpSessionHandlers
	cwd      string
	offer    acpOffer
	ended    chan struct{}

	// order serializes the decision about which session an update belongs to with its delivery, so
	// updates that arrive before the session id is known are delivered first and in order.
	order sync.Mutex
	early []acpgo.SessionNotification

	// mu guards the state below.
	mu        sync.Mutex
	id        string
	hasID     bool
	options   []acpgo.SessionConfigOption
	prompting bool
	asks      map[int]context.CancelFunc
	nextAsk   int
}

// acpClient is the client side of the connection: it takes updates and permission requests.
type acpClient struct {
	session *acpSession
}

// HandleRequest answers the one request an agent sends a client that offers no file system or
// terminal: a permission request.
func (c acpClient) HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error) {
	if method != acpgo.MethodRequestPermission {
		return nil, acpgo.ErrMethodNotFound(method)
	}
	var request acpgo.RequestPermissionRequest
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, err
	}
	return c.session.permission(ctx, request)
}

// HandleNotification takes the session updates of the session this client opened.
func (c acpClient) HandleNotification(_ context.Context, method string, params json.RawMessage) {
	if method != acpgo.MethodSessionUpdate {
		return
	}
	var notification acpgo.SessionNotification
	if err := json.Unmarshal(params, &notification); err != nil {
		return
	}
	c.session.update(notification)
}

// update delivers an update of this session, or holds it until the session id is known.
func (s *acpSession) update(notification acpgo.SessionNotification) {
	s.order.Lock()
	defer s.order.Unlock()
	s.mu.Lock()
	id, known := s.id, s.hasID
	s.mu.Unlock()
	if !known {
		s.early = append(s.early, notification)
		return
	}
	if string(notification.SessionID) == id {
		s.observe(notification.Update)
	}
}

// observe records the options an update reports and hands the update on.
func (s *acpSession) observe(update acpgo.SessionUpdate) {
	switch changed := update.(type) {
	case acpgo.ConfigOptionUpdated:
		s.mu.Lock()
		s.options = changed.ConfigOptions
		s.mu.Unlock()
	}
	s.handlers.OnUpdate(update)
}

// cancelAsks cancels every permission ask that is still open.
func (s *acpSession) cancelAsks() {
	s.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(s.asks))
	for _, cancel := range s.asks {
		cancels = append(cancels, cancel)
	}
	s.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

// questionOptions are the options of a permission request, as question options.
func questionOptions(options []acpgo.PermissionOption) []orchd.QuestionOption {
	out := make([]orchd.QuestionOption, 0, len(options))
	for _, option := range options {
		out = append(out, orchd.QuestionOption{Id: string(option.OptionID), Kind: orchd.QuestionOptionKind(optionKind(option.Kind)), Label: option.Name})
	}
	return out
}

// permissionAnswer is what the handlers answered a permission request.
type permissionAnswer struct {
	optionID orchd.Optional[string]
	err      error
}

// permission asks the handlers about one permission request. An ask for another session, or one
// cancelled before it is answered, is answered as cancelled.
func (s *acpSession) permission(ctx context.Context, request acpgo.RequestPermissionRequest) (acpgo.RequestPermissionResponse, error) {
	s.mu.Lock()
	id, known := s.id, s.hasID
	s.mu.Unlock()
	if known && string(request.SessionID) != id {
		return acpgo.RequestPermissionResponse{Outcome: acpgo.OutcomeCancelled{}}, nil
	}
	askCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.mu.Lock()
	key := s.nextAsk
	s.nextAsk++
	s.asks[key] = cancel
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.asks, key)
		s.mu.Unlock()
	}()
	title := string(request.ToolCall.ToolCallID)
	if request.ToolCall.Title.Set && !request.ToolCall.Title.Null {
		title = request.ToolCall.Title.Value
	}
	ask := types.SessionAsk{ToolCallId: string(request.ToolCall.ToolCallID), Title: title, Options: questionOptions(request.Options)}
	answered := make(chan permissionAnswer, 1)
	go func() {
		optionID, err := s.handlers.OnPermission(askCtx, ask)
		answered <- permissionAnswer{optionID: optionID, err: err}
	}()
	select {
	case <-askCtx.Done():
		return acpgo.RequestPermissionResponse{Outcome: acpgo.OutcomeCancelled{}}, nil
	case answer := <-answered:
		if answer.err != nil {
			return acpgo.RequestPermissionResponse{}, answer.err
		}
		if !answer.optionID.Set {
			return acpgo.RequestPermissionResponse{Outcome: acpgo.OutcomeCancelled{}}, nil
		}
		selected := acpgo.SelectedPermissionOutcome{OptionID: acpgo.PermissionOptionId(answer.optionID.Value)}
		return acpgo.RequestPermissionResponse{Outcome: acpgo.OutcomeSelected{SelectedPermissionOutcome: selected}}, nil
	}
}

// newSessionParams are the parameters that start a conversation in the session's working directory.
func (s *acpSession) newSessionParams() acpgo.NewSessionRequest {
	return acpgo.NewSessionRequest{Cwd: s.cwd, McpServers: []acpgo.McpServer{}}
}

// openAcpSession opens one session over the supplied process streams. The ctx bounds the opening
// only: each later call takes its own.
func openAcpSession(ctx context.Context, streams AcpStreams, open AcpOpen, handlers acpSessionHandlers, info AcpClientInfo) (AcpSession, error) {
	if open == nil || !open.Kind().Valid() {
		return nil, errors.New("an ACP session needs an open request")
	}
	s := &acpSession{handlers: handlers, cwd: openCwd(open), ended: make(chan struct{}), asks: map[int]context.CancelFunc{}}
	if id, ok := openSessionID(open); ok {
		s.id, s.hasID = id, true
	}
	s.conn = acpgo.NewConn(streams.Output, streams.Input, acpClient{session: s})
	go func() {
		<-s.conn.Done()
		s.cancelAsks()
		close(s.ended)
	}()
	if err := s.start(ctx, open, info); err != nil {
		closeErr := s.conn.Close()
		<-s.ended
		return nil, errors.Join(err, closeErr)
	}
	return s, nil
}

// start initializes the agent and opens the conversation on it.
func (s *acpSession) start(ctx context.Context, open AcpOpen, info AcpClientInfo) error {
	initialized, err := initializeAgent(ctx, s.conn, info)
	if err != nil {
		return err
	}
	if int(initialized.ProtocolVersion) != acpgo.ProtocolVersion {
		return fmt.Errorf("ACP protocol version %d does not match client version %d", initialized.ProtocolVersion, acpgo.ProtocolVersion)
	}
	offers := offeredSessions(initialized)
	mode, err := openMode(open.Kind(), offers)
	if err != nil {
		return err
	}
	configOptions, createdID, err := s.openConversation(ctx, mode)
	if err != nil {
		return err
	}
	if err := s.adoptConversation(configOptions, createdID); err != nil {
		return err
	}
	var modelOption types.Null[string]
	if option, ok := s.optionOf(modelCategory); ok {
		modelOption = types.Null[string]{Set: true, Value: string(option.ID)}
	}
	s.offer = acpOffer{Load: offers.load, Resume: offers.resume, Close: offers.closing, ModelOption: modelOption}
	return nil
}

// openMode is how to open the conversation: an existing one loads when the agent offers load, else
// resumes. It refuses a mode the agent does not offer.
func openMode(requested acpOpenKind, offers sessionOffers) (acpOpenKind, error) {
	mode := requested
	if mode == AcpOpenKindExisting {
		if !offers.load && !offers.resume {
			return mode, errors.New("Agent offers neither session/load nor session/resume")
		}
		mode = AcpOpenKindResume
		if offers.load {
			mode = AcpOpenKindLoad
		}
	}
	if mode == AcpOpenKindLoad && !offers.load {
		return mode, errors.New("Agent does not offer session/load")
	}
	if mode == AcpOpenKindResume && !offers.resume {
		return mode, errors.New("Agent does not offer session/resume")
	}
	return mode, nil
}

// openConversation asks the agent for the conversation, and returns its options and, for a new one,
// its id.
func (s *acpSession) openConversation(ctx context.Context, mode acpOpenKind) ([]acpgo.SessionConfigOption, *string, error) {
	switch mode {
	case AcpOpenKindNew:
		var created acpgo.NewSessionResponse
		if err := s.conn.Call(ctx, acpgo.MethodSessionNew, s.newSessionParams(), &created); err != nil {
			return nil, nil, err
		}
		id := string(created.SessionID)
		return created.ConfigOptions, &id, nil
	case AcpOpenKindLoad:
		s.handlers.OnLoad()
		var loaded acpgo.LoadSessionResponse
		request := acpgo.LoadSessionRequest{McpServers: []acpgo.McpServer{}, Cwd: s.cwd, SessionID: acpgo.SessionId(s.currentID())}
		if err := s.conn.Call(ctx, acpgo.MethodSessionLoad, request, &loaded); err != nil {
			return nil, nil, err
		}
		return loaded.ConfigOptions, nil, nil
	case AcpOpenKindResume, AcpOpenKindExisting:
		var resumed acpgo.ResumeSessionResponse
		request := acpgo.ResumeSessionRequest{McpServers: []acpgo.McpServer{}, Cwd: s.cwd, SessionID: acpgo.SessionId(s.currentID())}
		if err := s.conn.Call(ctx, acpgo.MethodSessionResume, request, &resumed); err != nil {
			return nil, nil, err
		}
		return resumed.ConfigOptions, nil, nil
	}
	return nil, nil, nil
}

// adoptConversation records the opened conversation's id and options, and replays the updates that
// arrived for it before it opened.
func (s *acpSession) adoptConversation(configOptions []acpgo.SessionConfigOption, createdID *string) error {
	s.order.Lock()
	defer s.order.Unlock()
	s.mu.Lock()
	if createdID != nil {
		s.id, s.hasID = *createdID, true
	}
	id, known := s.id, s.hasID
	s.options = configOptions
	early := s.early
	s.early = nil
	s.mu.Unlock()
	if !known {
		return errors.New("Agent did not return a session id")
	}
	for _, notification := range early {
		if string(notification.SessionID) == id {
			s.observe(notification.Update)
		}
	}
	return nil
}

// currentID is the conversation's id now.
func (s *acpSession) currentID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.id
}

// SessionID is the conversation's id now. Renew replaces it.
func (s *acpSession) SessionID() string { return s.currentID() }

// Offer is what the agent said it supports.
func (s *acpSession) Offer() acpOffer { return s.offer }

// Ended is closed once the connection has ended.
func (s *acpSession) Ended() <-chan struct{} { return s.ended }

// optionOf is the option the agent reported for a category.
func (s *acpSession) optionOf(category string) (acpgo.SessionConfigOption, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, option := range s.options {
		if categoryOf(option) == category {
			return option, true
		}
	}
	return acpgo.SessionConfigOption{}, false
}

// selectOption selects `value` on an option, after checking the agent offers it.
func (s *acpSession) selectOption(ctx context.Context, option acpgo.SessionConfigOption, value, what string) error {
	offered := selectValues(option)
	if !slices.Contains(offered, value) {
		return fmt.Errorf("Agent offers no %s %s; it offers %s", what, value, strings.Join(offered, ", "))
	}
	if selected, ok := selectedValue(option); ok && selected == value {
		return nil
	}
	request := acpgo.SetSessionConfigOptionRequest{SessionID: acpgo.SessionId(s.currentID()), ConfigID: option.ID, Value: acpgo.ValueID(value)}
	var changed acpgo.SetSessionConfigOptionResponse
	if err := s.conn.Call(ctx, acpgo.MethodSessionSetConfig, request, &changed); err != nil {
		return err
	}
	s.mu.Lock()
	s.options = changed.ConfigOptions
	s.mu.Unlock()
	return nil
}

// Prompt sends one prompt and returns why the turn stopped.
func (s *acpSession) Prompt(ctx context.Context, text string) (acpgo.StopReason, error) {
	s.mu.Lock()
	if s.prompting {
		s.mu.Unlock()
		return "", errors.New("An ACP prompt is already running")
	}
	s.prompting = true
	id := s.id
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.prompting = false
		s.mu.Unlock()
	}()
	request := acpgo.PromptRequest{SessionID: acpgo.SessionId(id), Prompt: []acpgo.ContentBlock{acpgo.TextContent{Text: text}}}
	var result acpgo.PromptResponse
	if err := s.conn.Call(ctx, acpgo.MethodSessionPrompt, request, &result); err != nil {
		return "", err
	}
	return result.StopReason, nil
}

// Cancel cancels the running turn and every open permission ask.
func (s *acpSession) Cancel(ctx context.Context) error {
	s.cancelAsks()
	return s.conn.Notify(ctx, acpgo.MethodSessionCancel, acpgo.CancelNotification{SessionID: acpgo.SessionId(s.currentID())})
}

// SetMode selects a session mode.
func (s *acpSession) SetMode(ctx context.Context, modeID string) error {
	request := acpgo.SetSessionModeRequest{SessionID: acpgo.SessionId(s.currentID()), ModeID: acpgo.SessionModeId(modeID)}
	return s.conn.Call(ctx, acpgo.MethodSessionSetMode, request, nil)
}

// SetModel selects one of the values the agent's model option offers; any other value is an error.
func (s *acpSession) SetModel(ctx context.Context, value string) error {
	option, ok := s.optionOf(modelCategory)
	if !ok {
		return errors.New("Agent does not offer a model config option")
	}
	return s.selectOption(ctx, option, value, "model")
}

// SetThinking selects a thinking level the agent's thought-level option offers.
func (s *acpSession) SetThinking(ctx context.Context, level string) (bool, error) {
	option, ok := s.optionOf(thoughtLevel)
	if !ok || !slices.Contains(selectValues(option), level) {
		return false, nil
	}
	if err := s.selectOption(ctx, option, level, "thinking level"); err != nil {
		return false, err
	}
	return true, nil
}

// Renew starts a fresh conversation on the same connection, carrying over every selected option,
// model first. It closes the old one when the agent offers close.
func (s *acpSession) Renew(ctx context.Context) (string, error) {
	kept, previous, err := s.carriedOptions()
	if err != nil {
		return "", err
	}
	s.cancelAsks()
	var created acpgo.NewSessionResponse
	if err := s.conn.Call(ctx, acpgo.MethodSessionNew, s.newSessionParams(), &created); err != nil {
		return "", err
	}
	s.mu.Lock()
	s.id, s.hasID = string(created.SessionID), true
	s.options = created.ConfigOptions
	s.mu.Unlock()
	if err := s.reselect(ctx, kept); err != nil {
		return "", err
	}
	if s.offer.Close {
		if err := s.conn.Call(ctx, acpgo.MethodSessionClose, acpgo.CloseSessionRequest{SessionID: acpgo.SessionId(previous)}, nil); err != nil {
			return "", err
		}
	}
	return s.currentID(), nil
}

// carriedOptions are the selected options a renewal carries over, and the id of the conversation it
// replaces. It refuses while a prompt runs.
func (s *acpSession) carriedOptions() ([]carriedOption, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prompting {
		return nil, "", errors.New("An ACP prompt is running; cancel it before starting a new conversation")
	}
	var kept []carriedOption
	for _, option := range s.options {
		if value, ok := selectedValue(option); ok {
			kept = append(kept, carriedOption{category: categoryOf(option), id: string(option.ID), value: value})
		}
	}
	return kept, s.id, nil
}

// reselect selects each carried value the new conversation still offers, model first.
func (s *acpSession) reselect(ctx context.Context, kept []carriedOption) error {
	// The model goes first: which thinking levels an agent offers can depend on it.
	sort.SliceStable(kept, func(i, j int) bool {
		return kept[i].category == modelCategory && kept[j].category != modelCategory
	})
	for _, carried := range kept {
		option, found := s.optionByID(carried.id)
		if found && slices.Contains(selectValues(option), carried.value) {
			if err := s.selectOption(ctx, option, carried.value, carried.id); err != nil {
				return err
			}
		}
	}
	return nil
}

// optionByID is the option the agent reported with this id.
func (s *acpSession) optionByID(id string) (acpgo.SessionConfigOption, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, candidate := range s.options {
		if string(candidate.ID) == id {
			return candidate, true
		}
	}
	return acpgo.SessionConfigOption{}, false
}

// Close closes the session when the agent offers close, and ends the connection.
func (s *acpSession) Close(ctx context.Context) error {
	s.cancelAsks()
	var err error
	if s.offer.Close {
		err = s.conn.Call(ctx, acpgo.MethodSessionClose, acpgo.CloseSessionRequest{SessionID: acpgo.SessionId(s.currentID())}, nil)
	}
	closeErr := s.conn.Close()
	<-s.ended
	return errors.Join(err, closeErr)
}
