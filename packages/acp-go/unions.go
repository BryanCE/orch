package acp

import (
	"encoding/json"
	"errors"
	"fmt"
)

// This file holds the protocol's tagged unions and the few object types whose
// wire shape no field table describes. Each union is a Go interface with a kind
// method, one type per variant, and an unmarshal<Union> and marshal<Union>
// function pair. The generated object codecs call that pair for every field,
// array item or map value of a union type.
//
// A variant whose payload is an object type of the schema uses the generated type
// of that object. Where one payload serves several tags, as ContentChunk does for
// three session updates, the variant is a small struct that embeds the payload.

// readTag reads the discriminator key of a JSON object. It returns the tag, the
// object without that key, and whether the key was present with a string value.
// A key that holds anything but a string counts as absent.
func readTag(data []byte, key string) (tag string, present bool, rest []byte, err error) {
	fields, err := codecObject(data)
	if err != nil {
		return "", false, nil, err
	}
	if fields == nil {
		return "", false, nil, errors.New("not a JSON object")
	}
	raw, ok := fields[key]
	if !ok {
		return "", false, data, nil
	}
	if err := json.Unmarshal(raw, &tag); err != nil {
		return "", false, data, nil
	}
	delete(fields, key)
	rest, err = json.Marshal(fields)
	return tag, true, rest, err
}

// requireTag is readTag for a union whose discriminator is mandatory.
func requireTag(data []byte, key, union string) (string, []byte, error) {
	tag, present, rest, err := readTag(data, key)
	if err != nil {
		return "", nil, fmt.Errorf("acp: %s: %w", union, err)
	}
	if !present {
		return "", nil, fmt.Errorf("acp: %s: missing discriminator %q", union, key)
	}
	return tag, rest, nil
}

// decodeAs decodes data into a V and returns it as the union type U.
func decodeAs[U, V any](data []byte) (U, error) {
	var zero U
	value, err := decodeValue[V](data)
	if err != nil {
		return zero, err
	}
	out, ok := any(value).(U)
	if !ok {
		return zero, fmt.Errorf("acp: %T is not a variant of %T", value, &zero)
	}
	return out, nil
}

// encodeTagged encodes value, an object, with the discriminator key written
// first.
func encodeTagged(value any, key, tag string) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	fields, err := codecObject(data)
	if err != nil {
		return nil, err
	}
	if fields == nil {
		return nil, fmt.Errorf("acp: %T does not encode as an object", value)
	}
	encodedTag, err := json.Marshal(tag)
	if err != nil {
		return nil, err
	}
	w := newObjWriter()
	w.put(key, encodedTag)
	w.mergeFields(fields)
	return w.finish()
}

// copyRaw returns a copy of raw JSON so a variant does not alias the caller's
// buffer.
func copyRaw(raw []byte) json.RawMessage { return append(json.RawMessage(nil), raw...) }

// takeField removes key from fields and decodes it into dst. A missing key is not
// an error.
func takeField(fields map[string]json.RawMessage, key string, dst any) error {
	raw, ok := fields[key]
	if !ok {
		return nil
	}
	delete(fields, key)
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return nil
}

// takeLenient is takeField for a member the schema marks lenient: a value that
// fails to decode is dropped.
func takeLenient(fields map[string]json.RawMessage, key string, dst any) {
	_ = takeField(fields, key, dst)
}

// requireKeys reports the first of keys that fields lacks.
func requireKeys(owner string, fields map[string]json.RawMessage, keys ...string) error {
	for _, key := range keys {
		if _, ok := fields[key]; !ok {
			return fmt.Errorf("acp: %s: missing required field %q", owner, key)
		}
	}
	return nil
}

// takeExtra stores whatever is left in fields as the unknown members.
func takeExtra(fields map[string]json.RawMessage, extra *Extra) {
	if len(fields) > 0 {
		*extra = Extra(fields)
	}
}

// ---- SessionUpdate ----

// SessionUpdate is one kind of update an agent streams while it works on a
// prompt, selected by the "sessionUpdate" member.
type SessionUpdate interface {
	// SessionUpdateKind returns the "sessionUpdate" tag of the variant.
	SessionUpdateKind() string
	isSessionUpdate()
}

// UserMessageChunk is a streamed piece of the user's message.
type UserMessageChunk struct{ ContentChunk }

// AgentMessageChunk is a streamed piece of the agent's reply.
type AgentMessageChunk struct{ ContentChunk }

// AgentThoughtChunk is a streamed piece of the agent's reasoning.
type AgentThoughtChunk struct{ ContentChunk }

// ToolCallStarted announces a new tool call.
type ToolCallStarted struct{ ToolCall }

// ToolCallUpdated reports progress on a tool call announced earlier.
type ToolCallUpdated struct{ ToolCallUpdate }

// PlanUpdate carries the agent's complete execution plan.
type PlanUpdate struct{ Plan }

// AvailableCommandsUpdated lists the commands the agent offers.
type AvailableCommandsUpdated struct{ AvailableCommandsUpdate }

// CurrentModeUpdated reports a change of the session mode.
type CurrentModeUpdated struct{ CurrentModeUpdate }

// ConfigOptionUpdated carries the full set of session configuration options.
type ConfigOptionUpdated struct{ ConfigOptionUpdate }

// SessionInfoUpdated carries a change of session metadata such as the title.
type SessionInfoUpdated struct{ SessionInfoUpdate }

// UsageUpdated reports context window use and cost.
type UsageUpdated struct{ UsageUpdate }

// NoticeUpdate carries a notice for the user that is not part of the history.
type NoticeUpdate struct{ Notice }

// CompactionUpdated creates or patches a context compaction.
type CompactionUpdated struct{ CompactionUpdate }

// CompactionSummaryChunkUpdate appends content to a compaction summary.
type CompactionSummaryChunkUpdate struct{ CompactionSummaryChunk }

// UnknownSessionUpdate is a session update this package does not define. Raw
// holds the whole update object, so it can be logged or passed on unchanged.
type UnknownSessionUpdate struct {
	// Kind is the value of the "sessionUpdate" member.
	Kind string
	// Raw is the complete JSON object of the update.
	Raw json.RawMessage
}

// SessionUpdateKind returns "user_message_chunk".
func (UserMessageChunk) SessionUpdateKind() string { return "user_message_chunk" }

// SessionUpdateKind returns "agent_message_chunk".
func (AgentMessageChunk) SessionUpdateKind() string { return "agent_message_chunk" }

// SessionUpdateKind returns "agent_thought_chunk".
func (AgentThoughtChunk) SessionUpdateKind() string { return "agent_thought_chunk" }

// SessionUpdateKind returns "tool_call".
func (ToolCallStarted) SessionUpdateKind() string { return "tool_call" }

// SessionUpdateKind returns "tool_call_update".
func (ToolCallUpdated) SessionUpdateKind() string { return "tool_call_update" }

// SessionUpdateKind returns "plan".
func (PlanUpdate) SessionUpdateKind() string { return "plan" }

// SessionUpdateKind returns "available_commands_update".
func (AvailableCommandsUpdated) SessionUpdateKind() string { return "available_commands_update" }

// SessionUpdateKind returns "current_mode_update".
func (CurrentModeUpdated) SessionUpdateKind() string { return "current_mode_update" }

// SessionUpdateKind returns "config_option_update".
func (ConfigOptionUpdated) SessionUpdateKind() string { return "config_option_update" }

// SessionUpdateKind returns "session_info_update".
func (SessionInfoUpdated) SessionUpdateKind() string { return "session_info_update" }

// SessionUpdateKind returns "usage_update".
func (UsageUpdated) SessionUpdateKind() string { return "usage_update" }

// SessionUpdateKind returns "notice".
func (NoticeUpdate) SessionUpdateKind() string { return "notice" }

// SessionUpdateKind returns "compaction_update".
func (CompactionUpdated) SessionUpdateKind() string { return "compaction_update" }

// SessionUpdateKind returns "compaction_summary_chunk".
func (CompactionSummaryChunkUpdate) SessionUpdateKind() string { return "compaction_summary_chunk" }

// SessionUpdateKind returns the tag the unknown update carried.
func (u UnknownSessionUpdate) SessionUpdateKind() string { return u.Kind }

func (UserMessageChunk) isSessionUpdate()             {}
func (AgentMessageChunk) isSessionUpdate()            {}
func (AgentThoughtChunk) isSessionUpdate()            {}
func (ToolCallStarted) isSessionUpdate()              {}
func (ToolCallUpdated) isSessionUpdate()              {}
func (PlanUpdate) isSessionUpdate()                   {}
func (AvailableCommandsUpdated) isSessionUpdate()     {}
func (CurrentModeUpdated) isSessionUpdate()           {}
func (ConfigOptionUpdated) isSessionUpdate()          {}
func (SessionInfoUpdated) isSessionUpdate()           {}
func (UsageUpdated) isSessionUpdate()                 {}
func (NoticeUpdate) isSessionUpdate()                 {}
func (CompactionUpdated) isSessionUpdate()            {}
func (CompactionSummaryChunkUpdate) isSessionUpdate() {}
func (UnknownSessionUpdate) isSessionUpdate()         {}

func unmarshalSessionUpdate(data []byte) (SessionUpdate, error) {
	tag, rest, err := requireTag(data, "sessionUpdate", "SessionUpdate")
	if err != nil {
		return nil, err
	}
	switch tag {
	case "user_message_chunk":
		return decodeAs[SessionUpdate, UserMessageChunk](rest)
	case "agent_message_chunk":
		return decodeAs[SessionUpdate, AgentMessageChunk](rest)
	case "agent_thought_chunk":
		return decodeAs[SessionUpdate, AgentThoughtChunk](rest)
	case "tool_call":
		return decodeAs[SessionUpdate, ToolCallStarted](rest)
	case "tool_call_update":
		return decodeAs[SessionUpdate, ToolCallUpdated](rest)
	case "plan":
		return decodeAs[SessionUpdate, PlanUpdate](rest)
	case "available_commands_update":
		return decodeAs[SessionUpdate, AvailableCommandsUpdated](rest)
	case "current_mode_update":
		return decodeAs[SessionUpdate, CurrentModeUpdated](rest)
	case "config_option_update":
		return decodeAs[SessionUpdate, ConfigOptionUpdated](rest)
	case "session_info_update":
		return decodeAs[SessionUpdate, SessionInfoUpdated](rest)
	case "usage_update":
		return decodeAs[SessionUpdate, UsageUpdated](rest)
	case "notice":
		return decodeAs[SessionUpdate, NoticeUpdate](rest)
	case "compaction_update":
		return decodeAs[SessionUpdate, CompactionUpdated](rest)
	case "compaction_summary_chunk":
		return decodeAs[SessionUpdate, CompactionSummaryChunkUpdate](rest)
	}
	return UnknownSessionUpdate{Kind: tag, Raw: copyRaw(data)}, nil
}

func marshalSessionUpdate(update SessionUpdate) ([]byte, error) {
	if update == nil {
		return nil, errNilUnion("session update")
	}
	if unknown, ok := update.(UnknownSessionUpdate); ok {
		return copyRaw(unknown.Raw), nil
	}
	return encodeTagged(update, "sessionUpdate", update.SessionUpdateKind())
}

// DecodeSessionUpdate decodes one session update object. A variant this package
// does not define decodes as an UnknownSessionUpdate.
func DecodeSessionUpdate(data []byte) (SessionUpdate, error) { return unmarshalSessionUpdate(data) }

// EncodeSessionUpdate encodes a session update with its "sessionUpdate" tag.
func EncodeSessionUpdate(update SessionUpdate) ([]byte, error) { return marshalSessionUpdate(update) }

// SessionNotification is the "session/update" notification: one update for one
// session.
type SessionNotification struct {
	// SessionID is the session the update belongs to.
	SessionID SessionId
	// Update is the update itself.
	Update SessionUpdate
	// Meta is the "_meta" object.
	Meta Meta
	// Extra holds the members the schema does not define.
	Extra Extra
}

// UnmarshalJSON decodes a session notification, selecting the update variant by
// its tag.
func (n *SessionNotification) UnmarshalJSON(data []byte) error {
	fields, err := codecObject(data)
	if err != nil {
		return fmt.Errorf("acp: SessionNotification: %w", err)
	}
	*n = SessionNotification{}
	if fields == nil {
		return nil
	}
	if err := requireKeys("SessionNotification", fields, "sessionId", "update"); err != nil {
		return err
	}
	if err := takeField(fields, "sessionId", &n.SessionID); err != nil {
		return fmt.Errorf("acp: SessionNotification.%w", err)
	}
	raw := fields["update"]
	delete(fields, "update")
	if n.Update, err = unmarshalSessionUpdate(raw); err != nil {
		return fmt.Errorf("acp: SessionNotification.update: %w", err)
	}
	takeLenient(fields, "_meta", &n.Meta)
	takeExtra(fields, &n.Extra)
	return nil
}

// MarshalJSON encodes a session notification.
func (n SessionNotification) MarshalJSON() ([]byte, error) {
	w := newObjWriter()
	putField(w, "sessionId", n.SessionID, encodeValue[SessionId])
	putField(w, "update", n.Update, marshalSessionUpdate)
	if len(n.Meta) > 0 {
		putField(w, "_meta", n.Meta, encodeValue[Meta])
	}
	w.extra(n.Extra)
	return w.finish()
}

// ---- ContentBlock ----

// ContentBlock is a piece of displayable content, selected by the "type" member.
// The variants are TextContent, ImageContent, AudioContent, ResourceLink and
// EmbeddedResource.
type ContentBlock interface {
	// ContentType returns the "type" tag of the variant.
	ContentType() string
	isContentBlock()
}

// ContentType returns "text".
func (TextContent) ContentType() string { return "text" }

// ContentType returns "image".
func (ImageContent) ContentType() string { return "image" }

// ContentType returns "audio".
func (AudioContent) ContentType() string { return "audio" }

// ContentType returns "resource_link".
func (ResourceLink) ContentType() string { return "resource_link" }

// ContentType returns "resource".
func (EmbeddedResource) ContentType() string { return "resource" }

func (TextContent) isContentBlock()      {}
func (ImageContent) isContentBlock()     {}
func (AudioContent) isContentBlock()     {}
func (ResourceLink) isContentBlock()     {}
func (EmbeddedResource) isContentBlock() {}

func unmarshalContentBlock(data []byte) (ContentBlock, error) {
	tag, rest, err := requireTag(data, "type", "ContentBlock")
	if err != nil {
		return nil, err
	}
	switch tag {
	case "text":
		return decodeAs[ContentBlock, TextContent](rest)
	case "image":
		return decodeAs[ContentBlock, ImageContent](rest)
	case "audio":
		return decodeAs[ContentBlock, AudioContent](rest)
	case "resource_link":
		return decodeAs[ContentBlock, ResourceLink](rest)
	case "resource":
		return decodeAs[ContentBlock, EmbeddedResource](rest)
	}
	return nil, fmt.Errorf("acp: ContentBlock: unknown type %q", tag)
}

func marshalContentBlock(block ContentBlock) ([]byte, error) {
	if block == nil {
		return nil, errNilUnion("content block")
	}
	return encodeTagged(block, "type", block.ContentType())
}

// DecodeContentBlock decodes a content block by its "type" tag. An unknown tag is
// an error.
func DecodeContentBlock(data []byte) (ContentBlock, error) { return unmarshalContentBlock(data) }

// EncodeContentBlock encodes a content block with its "type" tag.
func EncodeContentBlock(block ContentBlock) ([]byte, error) { return marshalContentBlock(block) }

// ---- ToolCallContent ----

// ToolCallContent is content a tool call produced, selected by the "type"
// member. Inside a tool call, an item of an unknown type is dropped.
type ToolCallContent interface {
	// ToolCallContentType returns the "type" tag of the variant.
	ToolCallContentType() string
	isToolCallContent()
}

// ContentToolCallContent is a standard content block shown for a tool call.
type ContentToolCallContent struct{ Content }

// DiffContent is a file modification shown as a diff.
type DiffContent struct{ Diff }

// TerminalContent embeds a terminal created with "terminal/create".
type TerminalContent struct{ Terminal }

// ToolCallContentType returns "content".
func (ContentToolCallContent) ToolCallContentType() string { return "content" }

// ToolCallContentType returns "diff".
func (DiffContent) ToolCallContentType() string { return "diff" }

// ToolCallContentType returns "terminal".
func (TerminalContent) ToolCallContentType() string { return "terminal" }

func (ContentToolCallContent) isToolCallContent() {}
func (DiffContent) isToolCallContent()            {}
func (TerminalContent) isToolCallContent()        {}

func unmarshalToolCallContent(data []byte) (ToolCallContent, error) {
	tag, rest, err := requireTag(data, "type", "ToolCallContent")
	if err != nil {
		return nil, err
	}
	switch tag {
	case "content":
		return decodeAs[ToolCallContent, ContentToolCallContent](rest)
	case "diff":
		return decodeAs[ToolCallContent, DiffContent](rest)
	case "terminal":
		return decodeAs[ToolCallContent, TerminalContent](rest)
	}
	return nil, fmt.Errorf("acp: ToolCallContent: unknown type %q", tag)
}

func marshalToolCallContent(content ToolCallContent) ([]byte, error) {
	if content == nil {
		return nil, errNilUnion("tool call content")
	}
	return encodeTagged(content, "type", content.ToolCallContentType())
}

// DecodeToolCallContent decodes tool call content by its "type" tag. An unknown
// tag is an error.
func DecodeToolCallContent(data []byte) (ToolCallContent, error) {
	return unmarshalToolCallContent(data)
}

// EncodeToolCallContent encodes tool call content with its "type" tag.
func EncodeToolCallContent(content ToolCallContent) ([]byte, error) {
	return marshalToolCallContent(content)
}

// ---- RequestPermissionOutcome ----

// RequestPermissionOutcome is the answer to a permission request, selected by
// the "outcome" member.
type RequestPermissionOutcome interface {
	// Outcome returns the "outcome" tag of the variant.
	Outcome() string
	isOutcome()
}

// OutcomeCancelled answers a permission request when the prompt turn was
// cancelled before the user chose.
type OutcomeCancelled struct{}

// OutcomeSelected answers a permission request with the option the user chose.
type OutcomeSelected struct{ SelectedPermissionOutcome }

// Outcome returns "cancelled".
func (OutcomeCancelled) Outcome() string { return "cancelled" }

// Outcome returns "selected".
func (OutcomeSelected) Outcome() string { return "selected" }

func (OutcomeCancelled) isOutcome() {}
func (OutcomeSelected) isOutcome()  {}

func unmarshalRequestPermissionOutcome(data []byte) (RequestPermissionOutcome, error) {
	tag, rest, err := requireTag(data, "outcome", "RequestPermissionOutcome")
	if err != nil {
		return nil, err
	}
	switch tag {
	case "cancelled":
		return OutcomeCancelled{}, nil
	case "selected":
		return decodeAs[RequestPermissionOutcome, OutcomeSelected](rest)
	}
	return nil, fmt.Errorf("acp: RequestPermissionOutcome: unknown outcome %q", tag)
}

func marshalRequestPermissionOutcome(outcome RequestPermissionOutcome) ([]byte, error) {
	if outcome == nil {
		return nil, errNilUnion("permission outcome")
	}
	return encodeTagged(outcome, "outcome", outcome.Outcome())
}

// DecodeRequestPermissionOutcome decodes a permission outcome by its "outcome"
// tag. An unknown tag is an error.
func DecodeRequestPermissionOutcome(data []byte) (RequestPermissionOutcome, error) {
	return unmarshalRequestPermissionOutcome(data)
}

// EncodeRequestPermissionOutcome encodes a permission outcome with its "outcome"
// tag.
func EncodeRequestPermissionOutcome(outcome RequestPermissionOutcome) ([]byte, error) {
	return marshalRequestPermissionOutcome(outcome)
}

// ---- McpServer ----

// McpServer is the configuration of an MCP server the agent should connect to,
// selected by the optional "type" member. A member-less configuration is a stdio
// server.
type McpServer interface {
	// McpServerType returns "http", "sse" or "stdio". Only "http" and "sse" are
	// written to the wire.
	McpServerType() string
	isMcpServer()
}

// McpServerType returns "http".
func (McpServerHttp) McpServerType() string { return "http" }

// McpServerType returns "sse".
func (McpServerSse) McpServerType() string { return "sse" }

// McpServerType returns "stdio".
func (McpServerStdio) McpServerType() string { return "stdio" }

func (McpServerHttp) isMcpServer()  {}
func (McpServerSse) isMcpServer()   {}
func (McpServerStdio) isMcpServer() {}

func unmarshalMcpServer(data []byte) (McpServer, error) {
	tag, present, rest, err := readTag(data, "type")
	if err != nil {
		return nil, fmt.Errorf("acp: McpServer: %w", err)
	}
	if !present {
		return decodeAs[McpServer, McpServerStdio](data)
	}
	switch tag {
	case "http":
		return decodeAs[McpServer, McpServerHttp](rest)
	case "sse":
		return decodeAs[McpServer, McpServerSse](rest)
	}
	return nil, fmt.Errorf("acp: McpServer: unknown type %q", tag)
}

func marshalMcpServer(server McpServer) ([]byte, error) {
	if server == nil {
		return nil, errNilUnion("MCP server")
	}
	if _, stdio := server.(McpServerStdio); stdio {
		return json.Marshal(server)
	}
	return encodeTagged(server, "type", server.McpServerType())
}

// ---- AuthMethod ----

// AuthMethod describes an authentication method an agent offers, selected by the
// optional "type" member. Any method that is not "terminal" is an agent method;
// an unrecognised "type" stays in that method's Extra.
type AuthMethod interface {
	// AuthMethodType returns "terminal" or "agent". Only "terminal" is written to
	// the wire.
	AuthMethodType() string
	isAuthMethod()
}

// AuthMethodType returns "terminal".
func (AuthMethodTerminal) AuthMethodType() string { return "terminal" }

// AuthMethodType returns "agent".
func (AuthMethodAgent) AuthMethodType() string { return "agent" }

func (AuthMethodTerminal) isAuthMethod() {}
func (AuthMethodAgent) isAuthMethod()    {}

func unmarshalAuthMethod(data []byte) (AuthMethod, error) {
	tag, present, rest, err := readTag(data, "type")
	if err != nil {
		return nil, fmt.Errorf("acp: AuthMethod: %w", err)
	}
	if present && tag == "terminal" {
		return decodeAs[AuthMethod, AuthMethodTerminal](rest)
	}
	return decodeAs[AuthMethod, AuthMethodAgent](data)
}

func marshalAuthMethod(method AuthMethod) ([]byte, error) {
	if method == nil {
		return nil, errNilUnion("auth method")
	}
	if _, agent := method.(AuthMethodAgent); agent {
		return json.Marshal(method)
	}
	return encodeTagged(method, "type", method.AuthMethodType())
}

// ---- EmbeddedResourceResource ----

// EmbeddedResourceResource is the payload of an embedded resource: text or
// binary contents. A "text" member selects TextResourceContents, a "blob" member
// BlobResourceContents.
type EmbeddedResourceResource interface {
	isEmbeddedResourceResource()
}

func (TextResourceContents) isEmbeddedResourceResource() {}
func (BlobResourceContents) isEmbeddedResourceResource() {}

func unmarshalEmbeddedResourceResource(data []byte) (EmbeddedResourceResource, error) {
	fields, err := codecObject(data)
	if err != nil {
		return nil, fmt.Errorf("acp: EmbeddedResourceResource: %w", err)
	}
	if _, ok := fields["text"]; ok {
		return decodeAs[EmbeddedResourceResource, TextResourceContents](data)
	}
	if _, ok := fields["blob"]; ok {
		return decodeAs[EmbeddedResourceResource, BlobResourceContents](data)
	}
	return nil, errors.New("acp: EmbeddedResourceResource: neither \"text\" nor \"blob\" is present")
}

func marshalEmbeddedResourceResource(resource EmbeddedResourceResource) ([]byte, error) {
	if resource == nil {
		return nil, errNilUnion("embedded resource")
	}
	return json.Marshal(resource)
}

// ---- AvailableCommandInput ----

// AvailableCommandInput is the input specification of a command. The only
// variant is UnstructuredCommandInput.
type AvailableCommandInput interface {
	isAvailableCommandInput()
}

func (UnstructuredCommandInput) isAvailableCommandInput() {}

func unmarshalAvailableCommandInput(data []byte) (AvailableCommandInput, error) {
	return decodeAs[AvailableCommandInput, UnstructuredCommandInput](data)
}

func marshalAvailableCommandInput(input AvailableCommandInput) ([]byte, error) {
	if input == nil {
		return nil, errNilUnion("command input")
	}
	return json.Marshal(input)
}

// ---- SessionConfigOption and its kinds ----

// SessionConfigOption is a session configuration option: the members every
// option has, plus a Kind selected by the "type" member. An option of an unknown
// type fails to decode, so inside an array it is dropped.
type SessionConfigOption struct {
	// ID identifies the option.
	ID SessionConfigId
	// Name is the human-readable label.
	Name string
	// Description is an optional description for the user.
	Description *string
	// Category is an optional semantic category, for display only.
	Category *SessionConfigOptionCategory
	// Kind is the typed payload: SessionConfigSelect or SessionConfigBoolean.
	// Members of the option the schema does not define are kept in its Extra.
	Kind SessionConfigKind
	// Meta is the "_meta" object.
	Meta Meta
}

// SessionConfigKind is the typed part of a session configuration option,
// selected by the "type" member.
type SessionConfigKind interface {
	// ConfigType returns the "type" tag of the variant.
	ConfigType() string
	isSessionConfigKind()
}

// ConfigType returns "select".
func (SessionConfigSelect) ConfigType() string { return "select" }

// ConfigType returns "boolean".
func (SessionConfigBoolean) ConfigType() string { return "boolean" }

func (SessionConfigSelect) isSessionConfigKind()  {}
func (SessionConfigBoolean) isSessionConfigKind() {}

// Values returns every value id the select offers, across groups.
func (s SessionConfigSelect) Values() []SessionConfigValueId {
	var out []SessionConfigValueId
	switch options := s.Options.(type) {
	case UngroupedOptions:
		for _, option := range options {
			out = append(out, option.Value)
		}
	case GroupedOptions:
		for _, group := range options {
			for _, option := range group.Options {
				out = append(out, option.Value)
			}
		}
	}
	return out
}

// UnmarshalJSON decodes a configuration option and selects its Kind by the
// "type" member.
func (o *SessionConfigOption) UnmarshalJSON(data []byte) error {
	fields, err := codecObject(data)
	if err != nil {
		return fmt.Errorf("acp: SessionConfigOption: %w", err)
	}
	*o = SessionConfigOption{}
	if fields == nil {
		return nil
	}
	if err := requireKeys("SessionConfigOption", fields, "id", "name", "type"); err != nil {
		return err
	}
	var tag string
	if err := errors.Join(
		takeField(fields, "id", &o.ID),
		takeField(fields, "name", &o.Name),
		takeField(fields, "type", &tag),
	); err != nil {
		return fmt.Errorf("acp: SessionConfigOption: %w", err)
	}
	takeLenient(fields, "description", &o.Description)
	takeLenient(fields, "category", &o.Category)
	takeLenient(fields, "_meta", &o.Meta)
	rest, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	switch tag {
	case "select":
		o.Kind, err = decodeAs[SessionConfigKind, SessionConfigSelect](rest)
	case "boolean":
		o.Kind, err = decodeAs[SessionConfigKind, SessionConfigBoolean](rest)
	default:
		err = fmt.Errorf("unknown type %q", tag)
	}
	if err != nil {
		return fmt.Errorf("acp: SessionConfigOption: %w", err)
	}
	return nil
}

// MarshalJSON encodes a configuration option with its "type" tag.
func (o SessionConfigOption) MarshalJSON() ([]byte, error) {
	if o.Kind == nil {
		return nil, errNilUnion("session config kind")
	}
	kind, err := json.Marshal(o.Kind)
	if err != nil {
		return nil, err
	}
	tag, err := json.Marshal(o.Kind.ConfigType())
	if err != nil {
		return nil, err
	}
	w := newObjWriter()
	putField(w, "id", o.ID, encodeValue[SessionConfigId])
	putField(w, "name", o.Name, encodeValue[string])
	if o.Description != nil {
		putField(w, "description", *o.Description, encodeValue[string])
	}
	if o.Category != nil {
		putField(w, "category", *o.Category, encodeValue[SessionConfigOptionCategory])
	}
	w.put("type", tag)
	if len(o.Meta) > 0 {
		putField(w, "_meta", o.Meta, encodeValue[Meta])
	}
	w.merge(kind)
	return w.finish()
}

// ---- SessionConfigSelectOptions ----

// SessionConfigSelectOptions is the list of values a select option offers: either
// a flat list of options or a list of groups. It is told apart by the shape of
// the items: a group has a "group" member.
type SessionConfigSelectOptions interface {
	isSessionConfigSelectOptions()
}

// UngroupedOptions is a flat list of select options.
type UngroupedOptions []SessionConfigSelectOption

// GroupedOptions is a list of select options grouped under headers.
type GroupedOptions []SessionConfigSelectGroup

func (UngroupedOptions) isSessionConfigSelectOptions() {}
func (GroupedOptions) isSessionConfigSelectOptions()   {}

func unmarshalSessionConfigSelectOptions(data []byte) (SessionConfigSelectOptions, error) {
	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("acp: SessionConfigSelectOptions: %w", err)
	}
	if len(items) > 0 {
		first, err := codecObject(items[0])
		if err != nil {
			return nil, fmt.Errorf("acp: SessionConfigSelectOptions: %w", err)
		}
		if _, grouped := first["group"]; grouped {
			groups, err := decodeSliceOf(decodeValue[SessionConfigSelectGroup], false)(data)
			if err != nil {
				return nil, fmt.Errorf("acp: SessionConfigSelectOptions: %w", err)
			}
			return GroupedOptions(groups), nil
		}
	}
	options, err := decodeSliceOf(decodeValue[SessionConfigSelectOption], false)(data)
	if err != nil {
		return nil, fmt.Errorf("acp: SessionConfigSelectOptions: %w", err)
	}
	return UngroupedOptions(options), nil
}

func marshalSessionConfigSelectOptions(options SessionConfigSelectOptions) ([]byte, error) {
	switch v := options.(type) {
	case UngroupedOptions:
		return encodeSliceOf(encodeValue[SessionConfigSelectOption])(v)
	case GroupedOptions:
		return encodeSliceOf(encodeValue[SessionConfigSelectGroup])(v)
	}
	return nil, errNilUnion("select options")
}

// ---- SetSessionConfigOptionRequest ----

// ConfigValue is the value a "session/set_config_option" request sets: a value id
// or a boolean.
type ConfigValue interface {
	isConfigValue()
}

// ValueID selects one of the values of a select option. It is written as a bare
// string, with no "type" member.
type ValueID SessionConfigValueId

// BoolValue sets a boolean option. It is written with "type": "boolean".
type BoolValue bool

func (ValueID) isConfigValue()   {}
func (BoolValue) isConfigValue() {}

// SetSessionConfigOptionRequest is the parameter object of
// "session/set_config_option".
type SetSessionConfigOptionRequest struct {
	// SessionID is the session whose option is set.
	SessionID SessionId
	// ConfigID is the option to set.
	ConfigID SessionConfigId
	// Value is the new value: a ValueID or a BoolValue.
	Value ConfigValue
	// Meta is the "_meta" object.
	Meta Meta
	// Extra holds the members the schema does not define.
	Extra Extra
}

// UnmarshalJSON decodes the request. A "type" of "boolean" makes the value a
// BoolValue; otherwise the value must be a string and becomes a ValueID.
func (r *SetSessionConfigOptionRequest) UnmarshalJSON(data []byte) error {
	fields, err := codecObject(data)
	if err != nil {
		return fmt.Errorf("acp: SetSessionConfigOptionRequest: %w", err)
	}
	*r = SetSessionConfigOptionRequest{}
	if fields == nil {
		return nil
	}
	if err := requireKeys("SetSessionConfigOptionRequest", fields, "sessionId", "configId", "value"); err != nil {
		return err
	}
	if err := takeField(fields, "sessionId", &r.SessionID); err != nil {
		return fmt.Errorf("acp: SetSessionConfigOptionRequest.%w", err)
	}
	if err := takeField(fields, "configId", &r.ConfigID); err != nil {
		return fmt.Errorf("acp: SetSessionConfigOptionRequest.%w", err)
	}
	var tag string
	if raw, ok := fields["type"]; ok && json.Unmarshal(raw, &tag) == nil && tag == "boolean" {
		delete(fields, "type")
		var b bool
		if err := takeField(fields, "value", &b); err != nil {
			return fmt.Errorf("acp: SetSessionConfigOptionRequest.%w", err)
		}
		r.Value = BoolValue(b)
	} else {
		var id SessionConfigValueId
		if err := takeField(fields, "value", &id); err != nil {
			return fmt.Errorf("acp: SetSessionConfigOptionRequest.%w", err)
		}
		r.Value = ValueID(id)
	}
	takeLenient(fields, "_meta", &r.Meta)
	takeExtra(fields, &r.Extra)
	return nil
}

// MarshalJSON encodes the request; a BoolValue carries "type": "boolean".
func (r SetSessionConfigOptionRequest) MarshalJSON() ([]byte, error) {
	w := newObjWriter()
	putField(w, "sessionId", r.SessionID, encodeValue[SessionId])
	putField(w, "configId", r.ConfigID, encodeValue[SessionConfigId])
	switch value := r.Value.(type) {
	case BoolValue:
		w.put("type", []byte(`"boolean"`))
		putField(w, "value", bool(value), encodeValue[bool])
	case ValueID:
		putField(w, "value", SessionConfigValueId(value), encodeValue[SessionConfigValueId])
	default:
		return nil, errNilUnion("config value")
	}
	if len(r.Meta) > 0 {
		putField(w, "_meta", r.Meta, encodeValue[Meta])
	}
	w.extra(r.Extra)
	return w.finish()
}

// ---- Elicitation ----

// ElicitationMode is how an elicitation asks for input, selected by the "mode"
// member. The variants are ElicitationFormMode, ElicitationUrlMode and
// UnknownElicitationMode.
type ElicitationMode interface {
	// ElicitationModeName returns the "mode" tag of the variant.
	ElicitationModeName() string
	isElicitationMode()
}

// ElicitationModeName returns "form".
func (ElicitationFormMode) ElicitationModeName() string { return "form" }

// ElicitationModeName returns "url".
func (ElicitationUrlMode) ElicitationModeName() string { return "url" }

// UnknownElicitationMode is an elicitation mode this package does not define.
// Such a mode must not be rendered as a known input control, but its payload is
// kept so the request can be stored or forwarded.
type UnknownElicitationMode struct {
	// Name is the value of the "mode" member.
	Name string
	// Raw is a JSON object holding the members of the request that belong to the
	// mode: everything except "message", "mode", "_meta" and the scope members.
	Raw json.RawMessage
}

// ElicitationModeName returns the mode the request carried.
func (u UnknownElicitationMode) ElicitationModeName() string { return u.Name }

func (ElicitationFormMode) isElicitationMode()    {}
func (ElicitationUrlMode) isElicitationMode()     {}
func (UnknownElicitationMode) isElicitationMode() {}

// ElicitationScope says what an elicitation belongs to: a session, optionally
// with a tool call, or a JSON-RPC request outside any session. The members are
// flattened into the request: "sessionId" selects the session scope and
// "requestId" the request scope; exactly one is present.
type ElicitationScope interface {
	isElicitationScope()
}

func (ElicitationSessionScope) isElicitationScope() {}
func (ElicitationRequestScope) isElicitationScope() {}

// CreateElicitationRequest is the parameter object of "elicitation/create": a
// message, a mode that says how to ask, and the scope the request belongs to.
type CreateElicitationRequest struct {
	// Message tells the user what input is needed.
	Message string
	// Mode is the ElicitationFormMode, ElicitationUrlMode or
	// UnknownElicitationMode of the request.
	Mode ElicitationMode
	// Scope is an ElicitationSessionScope or an ElicitationRequestScope.
	Scope ElicitationScope
	// Meta is the "_meta" object. Members of the request the schema does not
	// define are kept in the Extra of a form or URL mode, or in the Raw payload of
	// an unknown mode.
	Meta Meta
}

// UnmarshalJSON decodes the request, splitting the flattened scope and mode
// payload out of the single JSON object.
func (r *CreateElicitationRequest) UnmarshalJSON(data []byte) error {
	fields, err := codecObject(data)
	if err != nil {
		return fmt.Errorf("acp: CreateElicitationRequest: %w", err)
	}
	*r = CreateElicitationRequest{}
	if fields == nil {
		return nil
	}
	if err := requireKeys("CreateElicitationRequest", fields, "message", "mode"); err != nil {
		return err
	}
	var mode string
	if err := takeField(fields, "message", &r.Message); err != nil {
		return fmt.Errorf("acp: CreateElicitationRequest.%w", err)
	}
	if err := takeField(fields, "mode", &mode); err != nil {
		return fmt.Errorf("acp: CreateElicitationRequest.%w", err)
	}
	takeLenient(fields, "_meta", &r.Meta)

	scope := map[string]json.RawMessage{}
	for _, key := range []string{"sessionId", "toolCallId", "requestId"} {
		if raw, ok := fields[key]; ok {
			scope[key] = raw
			delete(fields, key)
		}
	}
	_, session := scope["sessionId"]
	_, request := scope["requestId"]
	scopeJSON, err := json.Marshal(scope)
	if err != nil {
		return err
	}
	switch {
	case session && request:
		return errors.New("acp: CreateElicitationRequest: both \"sessionId\" and \"requestId\" are present")
	case session:
		r.Scope, err = decodeAs[ElicitationScope, ElicitationSessionScope](scopeJSON)
	case request:
		r.Scope, err = decodeAs[ElicitationScope, ElicitationRequestScope](scopeJSON)
	default:
		err = errors.New("acp: CreateElicitationRequest: neither \"sessionId\" nor \"requestId\" is present")
	}
	if err != nil {
		return err
	}

	rest, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	switch mode {
	case "form":
		r.Mode, err = decodeAs[ElicitationMode, ElicitationFormMode](rest)
	case "url":
		r.Mode, err = decodeAs[ElicitationMode, ElicitationUrlMode](rest)
	default:
		r.Mode = UnknownElicitationMode{Name: mode, Raw: rest}
	}
	if err != nil {
		return fmt.Errorf("acp: CreateElicitationRequest: %w", err)
	}
	return nil
}

// MarshalJSON encodes the request with the scope and mode payload flattened into
// one object.
func (r CreateElicitationRequest) MarshalJSON() ([]byte, error) {
	if r.Mode == nil {
		return nil, errNilUnion("elicitation mode")
	}
	if r.Scope == nil {
		return nil, errNilUnion("elicitation scope")
	}
	w := newObjWriter()
	putField(w, "message", r.Message, encodeValue[string])
	putField(w, "mode", r.Mode.ElicitationModeName(), encodeValue[string])
	if len(r.Meta) > 0 {
		putField(w, "_meta", r.Meta, encodeValue[Meta])
	}
	scope, err := json.Marshal(r.Scope)
	if err != nil {
		return nil, err
	}
	w.merge(scope)
	if unknown, ok := r.Mode.(UnknownElicitationMode); ok {
		w.merge(unknown.Raw)
	} else {
		payload, err := json.Marshal(r.Mode)
		if err != nil {
			return nil, err
		}
		w.merge(payload)
	}
	return w.finish()
}

// CreateElicitationResponse is the answer to an elicitation request, selected by
// the "action" member. The variants are ElicitationAccept, ElicitationDecline,
// ElicitationCancel and UnknownElicitationAction.
type CreateElicitationResponse interface {
	// Action returns the "action" tag of the variant.
	Action() string
	isElicitationResponse()
}

// ElicitationAccept means the user accepted and may have provided content.
type ElicitationAccept struct {
	// Content is what the user entered, keyed by the property names of the
	// requested schema. It is nil when the user provided none.
	Content map[string]json.RawMessage
	// Meta is the "_meta" object.
	Meta Meta
	// Extra holds the members the schema does not define.
	Extra Extra
}

// ElicitationDecline means the user declined the elicitation.
type ElicitationDecline struct {
	// Meta is the "_meta" object.
	Meta Meta
	// Extra holds the members the schema does not define.
	Extra Extra
}

// ElicitationCancel means the elicitation was cancelled.
type ElicitationCancel struct {
	// Meta is the "_meta" object.
	Meta Meta
	// Extra holds the members the schema does not define.
	Extra Extra
}

// UnknownElicitationAction is an action this package does not define. It must
// not be treated as a known action; Raw keeps the whole response object.
type UnknownElicitationAction struct {
	// Name is the value of the "action" member.
	Name string
	// Raw is the complete JSON object of the response.
	Raw json.RawMessage
}

// Action returns "accept".
func (ElicitationAccept) Action() string { return "accept" }

// Action returns "decline".
func (ElicitationDecline) Action() string { return "decline" }

// Action returns "cancel".
func (ElicitationCancel) Action() string { return "cancel" }

// Action returns the action the response carried.
func (u UnknownElicitationAction) Action() string { return u.Name }

func (ElicitationAccept) isElicitationResponse()        {}
func (ElicitationDecline) isElicitationResponse()       {}
func (ElicitationCancel) isElicitationResponse()        {}
func (UnknownElicitationAction) isElicitationResponse() {}

// UnmarshalJSON decodes the accept payload, which has no "action" member.
func (a *ElicitationAccept) UnmarshalJSON(data []byte) error {
	fields, err := codecObject(data)
	if err != nil {
		return fmt.Errorf("acp: ElicitationAccept: %w", err)
	}
	*a = ElicitationAccept{}
	if fields == nil {
		return nil
	}
	if err := takeField(fields, "content", &a.Content); err != nil {
		return fmt.Errorf("acp: ElicitationAccept.%w", err)
	}
	takeLenient(fields, "_meta", &a.Meta)
	takeExtra(fields, &a.Extra)
	return nil
}

// MarshalJSON encodes the accept payload.
func (a ElicitationAccept) MarshalJSON() ([]byte, error) {
	w := newObjWriter()
	if a.Content != nil {
		putField(w, "content", a.Content, encodeValue[map[string]json.RawMessage])
	}
	if len(a.Meta) > 0 {
		putField(w, "_meta", a.Meta, encodeValue[Meta])
	}
	w.extra(a.Extra)
	return w.finish()
}

// decodeMetaExtra decodes an object that has only "_meta" and unknown members.
func decodeMetaExtra(owner string, data []byte, meta *Meta, extra *Extra) error {
	fields, err := codecObject(data)
	if err != nil {
		return fmt.Errorf("acp: %s: %w", owner, err)
	}
	*meta, *extra = nil, nil
	if fields == nil {
		return nil
	}
	takeLenient(fields, "_meta", meta)
	takeExtra(fields, extra)
	return nil
}

// encodeMetaExtra encodes an object that has only "_meta" and unknown members.
func encodeMetaExtra(meta Meta, extra Extra) ([]byte, error) {
	w := newObjWriter()
	if len(meta) > 0 {
		putField(w, "_meta", meta, encodeValue[Meta])
	}
	w.extra(extra)
	return w.finish()
}

// UnmarshalJSON decodes the decline payload, which has no "action" member.
func (d *ElicitationDecline) UnmarshalJSON(data []byte) error {
	return decodeMetaExtra("ElicitationDecline", data, &d.Meta, &d.Extra)
}

// MarshalJSON encodes the decline payload.
func (d ElicitationDecline) MarshalJSON() ([]byte, error) { return encodeMetaExtra(d.Meta, d.Extra) }

// UnmarshalJSON decodes the cancel payload, which has no "action" member.
func (c *ElicitationCancel) UnmarshalJSON(data []byte) error {
	return decodeMetaExtra("ElicitationCancel", data, &c.Meta, &c.Extra)
}

// MarshalJSON encodes the cancel payload.
func (c ElicitationCancel) MarshalJSON() ([]byte, error) { return encodeMetaExtra(c.Meta, c.Extra) }

func unmarshalCreateElicitationResponse(data []byte) (CreateElicitationResponse, error) {
	tag, rest, err := requireTag(data, "action", "CreateElicitationResponse")
	if err != nil {
		return nil, err
	}
	switch tag {
	case "accept":
		return decodeAs[CreateElicitationResponse, ElicitationAccept](rest)
	case "decline":
		return decodeAs[CreateElicitationResponse, ElicitationDecline](rest)
	case "cancel":
		return decodeAs[CreateElicitationResponse, ElicitationCancel](rest)
	}
	return UnknownElicitationAction{Name: tag, Raw: copyRaw(data)}, nil
}

func marshalCreateElicitationResponse(response CreateElicitationResponse) ([]byte, error) {
	if response == nil {
		return nil, errNilUnion("elicitation response")
	}
	if unknown, ok := response.(UnknownElicitationAction); ok {
		return copyRaw(unknown.Raw), nil
	}
	return encodeTagged(response, "action", response.Action())
}

// ---- ElicitationPropertySchema ----

// ElicitationPropertySchema describes one field of an elicitation form, selected
// by the "type" member. The variants are StringPropertySchema,
// NumberPropertySchema, IntegerPropertySchema, BooleanPropertySchema,
// MultiSelectPropertySchema and UnknownElicitationProperty.
type ElicitationPropertySchema interface {
	// ElicitationPropertyType returns the "type" tag of the variant.
	ElicitationPropertyType() string
	isElicitationPropertySchema()
}

// UnknownElicitationProperty is a property schema of a type this package does not
// define. It must not be rendered as a known input control.
type UnknownElicitationProperty struct {
	// Type is the value of the "type" member.
	Type string
	// Raw is the complete JSON object of the property schema.
	Raw json.RawMessage
}

// ElicitationPropertyType returns "string".
func (StringPropertySchema) ElicitationPropertyType() string { return "string" }

// ElicitationPropertyType returns "number".
func (NumberPropertySchema) ElicitationPropertyType() string { return "number" }

// ElicitationPropertyType returns "integer".
func (IntegerPropertySchema) ElicitationPropertyType() string { return "integer" }

// ElicitationPropertyType returns "boolean".
func (BooleanPropertySchema) ElicitationPropertyType() string { return "boolean" }

// ElicitationPropertyType returns "array".
func (MultiSelectPropertySchema) ElicitationPropertyType() string { return "array" }

// ElicitationPropertyType returns the type the property carried.
func (u UnknownElicitationProperty) ElicitationPropertyType() string { return u.Type }

func (StringPropertySchema) isElicitationPropertySchema()       {}
func (NumberPropertySchema) isElicitationPropertySchema()       {}
func (IntegerPropertySchema) isElicitationPropertySchema()      {}
func (BooleanPropertySchema) isElicitationPropertySchema()      {}
func (MultiSelectPropertySchema) isElicitationPropertySchema()  {}
func (UnknownElicitationProperty) isElicitationPropertySchema() {}

func unmarshalElicitationPropertySchema(data []byte) (ElicitationPropertySchema, error) {
	tag, rest, err := requireTag(data, "type", "ElicitationPropertySchema")
	if err != nil {
		return nil, err
	}
	switch tag {
	case "string":
		return decodeAs[ElicitationPropertySchema, StringPropertySchema](rest)
	case "number":
		return decodeAs[ElicitationPropertySchema, NumberPropertySchema](rest)
	case "integer":
		return decodeAs[ElicitationPropertySchema, IntegerPropertySchema](rest)
	case "boolean":
		return decodeAs[ElicitationPropertySchema, BooleanPropertySchema](rest)
	case "array":
		return decodeAs[ElicitationPropertySchema, MultiSelectPropertySchema](rest)
	}
	return UnknownElicitationProperty{Type: tag, Raw: copyRaw(data)}, nil
}

func marshalElicitationPropertySchema(property ElicitationPropertySchema) ([]byte, error) {
	if property == nil {
		return nil, errNilUnion("elicitation property schema")
	}
	if unknown, ok := property.(UnknownElicitationProperty); ok {
		return copyRaw(unknown.Raw), nil
	}
	return encodeTagged(property, "type", property.ElicitationPropertyType())
}

// ---- MultiSelectItems ----

// MultiSelectItems describes the items of a multi-select property: plain strings
// with "type": "string", titled items that have no "type" and an "anyOf" list, or
// an unknown typed form.
type MultiSelectItems interface {
	// MultiSelectItemsType returns "string" for plain items, "" for titled items
	// and the carried type for an unknown form.
	MultiSelectItemsType() string
	isMultiSelectItems()
}

// UnknownMultiSelectItems is an item schema of a type this package does not
// define.
type UnknownMultiSelectItems struct {
	// Type is the value of the "type" member.
	Type string
	// Raw is the complete JSON object of the item schema.
	Raw json.RawMessage
}

// MultiSelectItemsType returns "string".
func (StringMultiSelectItems) MultiSelectItemsType() string { return "string" }

// MultiSelectItemsType returns "": titled items carry no type on the wire.
func (TitledMultiSelectItems) MultiSelectItemsType() string { return "" }

// MultiSelectItemsType returns the type the item schema carried.
func (u UnknownMultiSelectItems) MultiSelectItemsType() string { return u.Type }

func (StringMultiSelectItems) isMultiSelectItems()  {}
func (TitledMultiSelectItems) isMultiSelectItems()  {}
func (UnknownMultiSelectItems) isMultiSelectItems() {}

func unmarshalMultiSelectItems(data []byte) (MultiSelectItems, error) {
	tag, present, rest, err := readTag(data, "type")
	if err != nil {
		return nil, fmt.Errorf("acp: MultiSelectItems: %w", err)
	}
	if present {
		if tag == "string" {
			return decodeAs[MultiSelectItems, StringMultiSelectItems](rest)
		}
		return UnknownMultiSelectItems{Type: tag, Raw: copyRaw(data)}, nil
	}
	fields, err := codecObject(data)
	if err != nil {
		return nil, fmt.Errorf("acp: MultiSelectItems: %w", err)
	}
	if _, titled := fields["anyOf"]; titled {
		return decodeAs[MultiSelectItems, TitledMultiSelectItems](data)
	}
	return nil, errors.New("acp: MultiSelectItems: neither \"type\" nor \"anyOf\" is present")
}

func marshalMultiSelectItems(items MultiSelectItems) ([]byte, error) {
	if items == nil {
		return nil, errNilUnion("multi-select items")
	}
	switch v := items.(type) {
	case UnknownMultiSelectItems:
		return copyRaw(v.Raw), nil
	case TitledMultiSelectItems:
		return json.Marshal(v)
	}
	return encodeTagged(items, "type", items.MultiSelectItemsType())
}
