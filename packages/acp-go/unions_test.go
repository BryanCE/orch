package acp

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// unionCase is one JSON example of a union variant and the Go type it must
// decode to.
type unionCase struct {
	name string
	in   string
	want string // the %T of the decoded value
}

// unionJSONEqual fails the test unless got and want are the same JSON value. Key
// order does not matter.
func unionJSONEqual(t *testing.T, got, want []byte) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("encoded output is not JSON: %v\n%s", err, got)
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("expected output is not JSON: %v\n%s", err, want)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("round trip changed the JSON\n got: %s\nwant: %s", got, want)
	}
}

// unionRoundTrip decodes every case with dec, checks the variant type, encodes
// the value with enc and requires the original JSON back.
func unionRoundTrip[U any](t *testing.T, cases []unionCase, dec func([]byte) (U, error), enc func(U) ([]byte, error)) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			value, err := dec([]byte(c.in))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got := fmt.Sprintf("%T", value); got != c.want {
				t.Fatalf("decoded to %s, want %s", got, c.want)
			}
			out, err := enc(value)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			unionJSONEqual(t, out, []byte(c.in))
		})
	}
}

// jsonExample is one named JSON document.
type jsonExample struct{ name, in string }

// failingCall is one named call that must return an error.
type failingCall struct {
	name string
	run  func() error
}

// structRoundTrip decodes each example into a T and requires the same JSON back.
func structRoundTrip[T any](t *testing.T, examples []jsonExample) {
	t.Helper()
	for _, e := range examples {
		t.Run(e.name, func(t *testing.T) {
			var value T
			if err := json.Unmarshal([]byte(e.in), &value); err != nil {
				t.Fatalf("decode: %v", err)
			}
			out, err := json.Marshal(value)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			unionJSONEqual(t, out, []byte(e.in))
		})
	}
}

func TestSessionUpdateVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"user_message_chunk", `{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"hi"},"messageId":"m1"}`, "acp.UserMessageChunk"},
		{"agent_message_chunk", `{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"hello"},"_meta":{"k":1}}`, "acp.AgentMessageChunk"},
		{"agent_thought_chunk", `{"sessionUpdate":"agent_thought_chunk","content":{"type":"text","text":"hmm"}}`, "acp.AgentThoughtChunk"},
		{"tool_call", `{"sessionUpdate":"tool_call","toolCallId":"call_1","title":"Read","kind":"read","status":"pending","content":[{"type":"content","content":{"type":"text","text":"x"}},{"type":"diff","path":"/a","oldText":"o","newText":"n"},{"type":"terminal","terminalId":"t1"}],"locations":[{"path":"/a","line":3}],"rawInput":{"path":"/a"},"rawOutput":"ok"}`, "acp.ToolCallStarted"},
		{"tool_call_update", `{"sessionUpdate":"tool_call_update","toolCallId":"call_1","status":"completed","title":null,"content":[{"type":"content","content":{"type":"text","text":"x"}}],"rawOutput":{"a":1}}`, "acp.ToolCallUpdated"},
		{"plan", `{"sessionUpdate":"plan","entries":[{"content":"do it","priority":"high","status":"pending"}]}`, "acp.PlanUpdate"},
		{"available_commands_update", `{"sessionUpdate":"available_commands_update","availableCommands":[{"name":"plan","description":"d","input":{"hint":"what"}},{"name":"x","description":"y"}]}`, "acp.AvailableCommandsUpdated"},
		{"current_mode_update", `{"sessionUpdate":"current_mode_update","currentModeId":"code"}`, "acp.CurrentModeUpdated"},
		{"config_option_update", `{"sessionUpdate":"config_option_update","configOptions":[{"id":"model","name":"Model","type":"select","currentValue":"a","options":[{"value":"a","name":"A"}]}]}`, "acp.ConfigOptionUpdated"},
		{"session_info_update", `{"sessionUpdate":"session_info_update","title":"T","updatedAt":null,"_meta":{"k":1}}`, "acp.SessionInfoUpdated"},
		{"usage_update", `{"sessionUpdate":"usage_update","used":10,"size":100,"cost":{"amount":0.5,"currency":"USD"}}`, "acp.UsageUpdated"},
		{"notice", `{"sessionUpdate":"notice","severity":"warning","title":"Heads up","description":"d"}`, "acp.NoticeUpdate"},
		{"compaction_update", `{"sessionUpdate":"compaction_update","compactionId":"c1","status":"in_progress","summary":[{"type":"text","text":"s"}]}`, "acp.CompactionUpdated"},
		{"compaction_summary_chunk", `{"sessionUpdate":"compaction_summary_chunk","compactionId":"c1","content":{"type":"text","text":"s"}}`, "acp.CompactionSummaryChunkUpdate"},
		{"unknown", `{"sessionUpdate":"future_thing","x":1}`, "acp.UnknownSessionUpdate"},
	}, unmarshalSessionUpdate, marshalSessionUpdate)
}

func TestUnknownSessionUpdateKeepsRawJSON(t *testing.T) {
	update, err := DecodeSessionUpdate([]byte(`{"sessionUpdate":"future_thing","x":{"y":[1,2]}}`))
	if err != nil {
		t.Fatal(err)
	}
	unknown, ok := update.(UnknownSessionUpdate)
	if !ok || unknown.Kind != "future_thing" || update.SessionUpdateKind() != "future_thing" {
		t.Fatalf("got %#v", update)
	}
	unionJSONEqual(t, unknown.Raw, []byte(`{"sessionUpdate":"future_thing","x":{"y":[1,2]}}`))
}

func TestSessionNotificationRoundTrip(t *testing.T) {
	structRoundTrip[SessionNotification](t, []jsonExample{
		{"with meta and extra", `{"sessionId":"s1","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"hi"}},"_meta":{"trace":"t"},"future":true}`},
	})
	var n SessionNotification
	if err := json.Unmarshal([]byte(`{"sessionId":"s1"}`), &n); err == nil {
		t.Fatal("a notification without an update decoded")
	}
}

func TestContentBlockVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"text", `{"type":"text","text":"hello","annotations":{"audience":["user","assistant"],"lastModified":"2026-01-01T00:00:00Z","priority":0.5},"_meta":{"k":"v"}}`, "acp.TextContent"},
		{"image", `{"type":"image","data":"AAA","mimeType":"image/png","uri":"file:///a.png"}`, "acp.ImageContent"},
		{"audio", `{"type":"audio","data":"AAA","mimeType":"audio/wav"}`, "acp.AudioContent"},
		{"resource_link", `{"type":"resource_link","name":"main.go","uri":"file:///main.go","mimeType":"text/x-go","size":120,"title":"T","description":"D"}`, "acp.ResourceLink"},
		{"resource text", `{"type":"resource","resource":{"uri":"file:///a","text":"hi","mimeType":"text/plain"}}`, "acp.EmbeddedResource"},
		{"resource blob", `{"type":"resource","resource":{"uri":"file:///a","blob":"AAA"},"annotations":{"priority":1}}`, "acp.EmbeddedResource"},
		{"unknown member kept", `{"type":"text","text":"a","future":1}`, "acp.TextContent"},
	}, DecodeContentBlock, EncodeContentBlock)
}

func TestToolCallContentVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"content", `{"type":"content","content":{"type":"text","text":"x"},"_meta":{"k":1}}`, "acp.ContentToolCallContent"},
		{"diff", `{"type":"diff","path":"/a","oldText":"o","newText":"n"}`, "acp.DiffContent"},
		{"diff of a new file", `{"type":"diff","path":"/a","newText":"n"}`, "acp.DiffContent"},
		{"terminal", `{"type":"terminal","terminalId":"t1"}`, "acp.TerminalContent"},
	}, DecodeToolCallContent, EncodeToolCallContent)
}

func TestRequestPermissionOutcomeVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"cancelled", `{"outcome":"cancelled"}`, "acp.OutcomeCancelled"},
		{"selected", `{"outcome":"selected","optionId":"allow_once"}`, "acp.OutcomeSelected"},
		{"selected with meta", `{"outcome":"selected","optionId":"allow_once","_meta":{"k":1}}`, "acp.OutcomeSelected"},
	}, DecodeRequestPermissionOutcome, EncodeRequestPermissionOutcome)
	outcome, err := DecodeRequestPermissionOutcome([]byte(`{"outcome":"selected","optionId":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	if selected := outcome.(OutcomeSelected); selected.OptionID != "x" {
		t.Fatalf("OptionID = %q", selected.OptionID)
	}
}

func TestSessionConfigOptionVariants(t *testing.T) {
	structRoundTrip[SessionConfigOption](t, []jsonExample{
		{"select", `{"id":"model","name":"Model","description":"d","category":"model","type":"select","currentValue":"a","options":[{"value":"a","name":"A","description":"first"},{"value":"b","name":"B"}]}`},
		{"select grouped", `{"id":"model","name":"Model","type":"select","currentValue":"a","options":[{"group":"g1","name":"G","options":[{"value":"a","name":"A"}]}]}`},
		{"boolean", `{"id":"flag","name":"Flag","type":"boolean","currentValue":true}`},
		{"custom category", `{"id":"x","name":"X","category":"_mine","type":"boolean","currentValue":false}`},
		{"meta and extra", `{"id":"x","name":"X","type":"boolean","currentValue":true,"_meta":{"k":1},"future":2}`},
	})
}

func TestSessionConfigOptionKinds(t *testing.T) {
	var option SessionConfigOption
	in := `{"id":"model","name":"Model","type":"select","currentValue":"a","options":[{"group":"g","name":"G","options":[{"value":"a","name":"A"},{"value":"b","name":"B"}]}]}`
	if err := json.Unmarshal([]byte(in), &option); err != nil {
		t.Fatal(err)
	}
	selected, ok := option.Kind.(SessionConfigSelect)
	if !ok || selected.ConfigType() != "select" {
		t.Fatalf("Kind = %#v", option.Kind)
	}
	if got := selected.Values(); !reflect.DeepEqual(got, []SessionConfigValueId{"a", "b"}) {
		t.Fatalf("Values = %v", got)
	}
	if err := json.Unmarshal([]byte(`{"id":"x","name":"X","type":"mystery"}`), &option); err == nil {
		t.Fatal("an option of an unknown type decoded")
	}
	var response NewSessionResponse
	body := `{"sessionId":"s","configOptions":[{"id":"a","name":"A","type":"mystery"},{"id":"b","name":"B","type":"boolean","currentValue":false}]}`
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.ConfigOptions) != 1 || response.ConfigOptions[0].ID != "b" {
		t.Fatalf("an option of an unknown type was not skipped: %#v", response.ConfigOptions)
	}
}

func TestSessionConfigSelectOptionsVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"ungrouped", `[{"value":"a","name":"A","description":"d"},{"value":"b","name":"B"}]`, "acp.UngroupedOptions"},
		{"grouped", `[{"group":"g","name":"G","options":[{"value":"a","name":"A"}]}]`, "acp.GroupedOptions"},
		{"empty", `[]`, "acp.UngroupedOptions"},
	}, unmarshalSessionConfigSelectOptions, marshalSessionConfigSelectOptions)
}

func TestSetSessionConfigOptionRequestVariants(t *testing.T) {
	structRoundTrip[SetSessionConfigOptionRequest](t, []jsonExample{
		{"value id", `{"sessionId":"s","configId":"c","value":"fast"}`},
		{"boolean", `{"sessionId":"s","configId":"c","type":"boolean","value":true}`},
		{"with extra", `{"sessionId":"s","configId":"c","value":"fast","_meta":{"k":1},"future":1}`},
	})
	var request SetSessionConfigOptionRequest
	if err := json.Unmarshal([]byte(`{"sessionId":"s","configId":"c","type":"boolean","value":true}`), &request); err != nil {
		t.Fatal(err)
	}
	if request.Value != BoolValue(true) {
		t.Fatalf("Value = %#v", request.Value)
	}
	if err := json.Unmarshal([]byte(`{"sessionId":"s","configId":"c","type":"boolean","value":"yes"}`), &request); err == nil {
		t.Fatal("a boolean request with a string value decoded")
	}
	if err := json.Unmarshal([]byte(`{"sessionId":"s","configId":"c","type":"unknown","value":"x"}`), &request); err != nil {
		t.Fatalf("an unknown type with a string value must decode as a value id: %v", err)
	}
	if request.Value != ValueID("x") {
		t.Fatalf("Value = %#v", request.Value)
	}
}

func TestMcpServerVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"stdio", `{"name":"n","command":"/bin/x","args":["a"],"env":[{"name":"K","value":"V"}]}`, "acp.McpServerStdio"},
		{"stdio empty lists", `{"name":"n","command":"/bin/x","args":[],"env":[]}`, "acp.McpServerStdio"},
		{"http", `{"type":"http","name":"n","url":"https://x","headers":[{"name":"A","value":"B"}]}`, "acp.McpServerHttp"},
		{"sse", `{"type":"sse","name":"n","url":"https://x","headers":[]}`, "acp.McpServerSse"},
	}, unmarshalMcpServer, marshalMcpServer)
	if _, err := unmarshalMcpServer([]byte(`{"type":"websocket","name":"n"}`)); err == nil {
		t.Fatal("an MCP server of an unknown type decoded")
	}
}

func TestAuthMethodVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"agent", `{"id":"a","name":"A","description":"d"}`, "acp.AuthMethodAgent"},
		{"terminal", `{"type":"terminal","id":"t","name":"T","args":["--login"],"env":{"K":"V"}}`, "acp.AuthMethodTerminal"},
		{"unknown type is an agent method", `{"type":"oauth","id":"a","name":"A"}`, "acp.AuthMethodAgent"},
	}, unmarshalAuthMethod, marshalAuthMethod)
}

func TestEmbeddedResourceResourceVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"text", `{"uri":"file:///a","text":"hi"}`, "acp.TextResourceContents"},
		{"blob", `{"uri":"file:///a","blob":"AAA","mimeType":"image/png"}`, "acp.BlobResourceContents"},
	}, unmarshalEmbeddedResourceResource, marshalEmbeddedResourceResource)
	if _, err := unmarshalEmbeddedResourceResource([]byte(`{"uri":"file:///a"}`)); err == nil {
		t.Fatal("a resource with neither text nor blob decoded")
	}
}

func TestAvailableCommandInputVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"unstructured", `{"hint":"what to do"}`, "acp.UnstructuredCommandInput"},
	}, unmarshalAvailableCommandInput, marshalAvailableCommandInput)
}

func TestElicitationPropertySchemaVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"string", `{"type":"string","title":"T","minLength":1,"maxLength":10,"pattern":"^a","format":"email","default":"a","enum":["a","b"],"oneOf":[{"const":"a","title":"A","description":"d"}]}`, "acp.StringPropertySchema"},
		{"number", `{"type":"number","title":"T","minimum":1.5,"maximum":9,"default":2.5}`, "acp.NumberPropertySchema"},
		{"integer", `{"type":"integer","minimum":1,"maximum":9,"default":2}`, "acp.IntegerPropertySchema"},
		{"boolean", `{"type":"boolean","description":"d","default":true}`, "acp.BooleanPropertySchema"},
		{"array", `{"type":"array","title":"T","minItems":1,"maxItems":3,"items":{"type":"string","enum":["a","b"]},"default":["a"]}`, "acp.MultiSelectPropertySchema"},
		{"unknown", `{"type":"_custom","k":1}`, "acp.UnknownElicitationProperty"},
	}, unmarshalElicitationPropertySchema, marshalElicitationPropertySchema)
}

func TestMultiSelectItemsVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"string", `{"type":"string","enum":["a","b"]}`, "acp.StringMultiSelectItems"},
		{"titled", `{"anyOf":[{"const":"a","title":"A"}]}`, "acp.TitledMultiSelectItems"},
		{"unknown", `{"type":"_custom","k":1}`, "acp.UnknownMultiSelectItems"},
	}, unmarshalMultiSelectItems, marshalMultiSelectItems)
	if _, err := unmarshalMultiSelectItems([]byte(`{"k":1}`)); err == nil {
		t.Fatal("items with neither a type nor anyOf decoded")
	}
}

func TestCreateElicitationRequestVariants(t *testing.T) {
	structRoundTrip[CreateElicitationRequest](t, []jsonExample{
		{"form in a session", `{"message":"Pick","mode":"form","sessionId":"s","toolCallId":"t","requestedSchema":{"type":"object","title":"T","properties":{"name":{"type":"string","title":"Name","enum":["a","b"]},"n":{"type":"integer","minimum":1}},"required":["name"]}}`},
		{"url outside a session", `{"message":"Open","mode":"url","requestId":7,"elicitationId":"e1","url":"https://example.com/auth","_meta":{"k":1}}`},
		{"string request id", `{"message":"Open","mode":"url","requestId":"7","elicitationId":"e1","url":"https://example.com/auth"}`},
		{"unknown mode", `{"message":"m","mode":"_custom","sessionId":"s","payload":{"a":1}}`},
	})
	var request CreateElicitationRequest
	if err := json.Unmarshal([]byte(`{"message":"m","mode":"form","sessionId":"s","requestedSchema":{}}`), &request); err != nil {
		t.Fatal(err)
	}
	if _, ok := request.Mode.(ElicitationFormMode); !ok {
		t.Fatalf("Mode = %#v", request.Mode)
	}
	if _, ok := request.Scope.(ElicitationSessionScope); !ok {
		t.Fatalf("Scope = %#v", request.Scope)
	}
	for _, bad := range []jsonExample{
		{"no scope", `{"message":"m","mode":"url","elicitationId":"e","url":"u"}`},
		{"both scopes", `{"message":"m","mode":"url","sessionId":"s","requestId":1,"elicitationId":"e","url":"u"}`},
		{"no mode", `{"message":"m","sessionId":"s"}`},
	} {
		if err := json.Unmarshal([]byte(bad.in), &request); err == nil {
			t.Errorf("%s: decoded", bad.name)
		}
	}
}

func TestCreateElicitationResponseVariants(t *testing.T) {
	unionRoundTrip(t, []unionCase{
		{"accept", `{"action":"accept","content":{"name":"a","n":1,"ok":true,"tags":["x"]}}`, "acp.ElicitationAccept"},
		{"accept without content", `{"action":"accept"}`, "acp.ElicitationAccept"},
		{"decline", `{"action":"decline","_meta":{"k":1}}`, "acp.ElicitationDecline"},
		{"cancel", `{"action":"cancel"}`, "acp.ElicitationCancel"},
		{"unknown", `{"action":"_later","a":1}`, "acp.UnknownElicitationAction"},
	}, unmarshalCreateElicitationResponse, marshalCreateElicitationResponse)
}

func TestUnionsRejectWhatTheTableSaysToReject(t *testing.T) {
	for _, c := range []failingCall{
		{"ContentBlock unknown type", func() error { _, err := DecodeContentBlock([]byte(`{"type":"hologram"}`)); return err }},
		{"ContentBlock no type", func() error { _, err := DecodeContentBlock([]byte(`{"text":"x"}`)); return err }},
		{"ToolCallContent unknown", func() error { _, err := DecodeToolCallContent([]byte(`{"type":"hologram"}`)); return err }},
		{"outcome unknown", func() error { _, err := DecodeRequestPermissionOutcome([]byte(`{"outcome":"maybe"}`)); return err }},
		{"SessionUpdate no tag", func() error { _, err := DecodeSessionUpdate([]byte(`{"content":{}}`)); return err }},
		{"not an object", func() error { _, err := DecodeContentBlock([]byte(`[1]`)); return err }},
	} {
		if err := c.run(); err == nil {
			t.Errorf("%s: decoded", c.name)
		}
	}
}

func TestUnionEncodersRejectNil(t *testing.T) {
	for _, c := range []failingCall{
		{"SessionUpdate", func() error { _, err := marshalSessionUpdate(nil); return err }},
		{"ContentBlock", func() error { _, err := marshalContentBlock(nil); return err }},
		{"ToolCallContent", func() error { _, err := marshalToolCallContent(nil); return err }},
		{"RequestPermissionOutcome", func() error { _, err := marshalRequestPermissionOutcome(nil); return err }},
		{"McpServer", func() error { _, err := marshalMcpServer(nil); return err }},
		{"AuthMethod", func() error { _, err := marshalAuthMethod(nil); return err }},
		{"EmbeddedResourceResource", func() error { _, err := marshalEmbeddedResourceResource(nil); return err }},
		{"AvailableCommandInput", func() error { _, err := marshalAvailableCommandInput(nil); return err }},
		{"SessionConfigOption kind", func() error { _, err := json.Marshal(SessionConfigOption{ID: "x", Name: "X"}); return err }},
		{"ElicitationPropertySchema", func() error { _, err := marshalElicitationPropertySchema(nil); return err }},
		{"MultiSelectItems", func() error { _, err := marshalMultiSelectItems(nil); return err }},
		{"CreateElicitationResponse", func() error { _, err := marshalCreateElicitationResponse(nil); return err }},
		{"SessionConfigSelectOptions", func() error { _, err := marshalSessionConfigSelectOptions(nil); return err }},
	} {
		if err := c.run(); err == nil {
			t.Errorf("%s: a nil value encoded", c.name)
		}
	}
}

// The tests below exercise the generated codecs through the union fields they
// carry.

func TestPromptRequestRoundTrip(t *testing.T) {
	structRoundTrip[PromptRequest](t, []jsonExample{
		{"prompt", `{"sessionId":"s","prompt":[{"type":"text","text":"hi"},{"type":"resource_link","name":"n","uri":"u"}],"_meta":{"k":1}}`},
	})
	var request PromptRequest
	if err := json.Unmarshal([]byte(`{"sessionId":"s"}`), &request); err == nil {
		t.Fatal("a prompt request without a prompt decoded")
	}
}

func TestInitializeResponseDefaultsAndRoundTrip(t *testing.T) {
	everything := `{"protocolVersion":1,"agentCapabilities":{"loadSession":true,"promptCapabilities":{"image":true,"embeddedContext":true},"mcpCapabilities":{"http":true},` +
		`"sessionCapabilities":{"list":{},"close":{},"systemPrompt":{"mode":{"override":{}}}},"auth":{"logout":{}}},` +
		`"authMethods":[{"id":"a","name":"A"},{"type":"terminal","id":"t","name":"T"}],"agentInfo":{"name":"x","title":"X","version":"1"},"_meta":{"k":1}}`
	structRoundTrip[InitializeResponse](t, []jsonExample{
		{"only the version", `{"protocolVersion":1}`},
		{"everything", everything},
	})
}

func TestNewSessionRequestWithMcpServers(t *testing.T) {
	structRoundTrip[NewSessionRequest](t, []jsonExample{
		{"servers", `{"cwd":"/w","mcpServers":[{"type":"http","name":"n","url":"u","headers":[]},{"name":"s","command":"/c","args":[],"env":[]}],"additionalDirectories":["/x"]}`},
	})
}

func TestToolCallDropsContentOfUnknownType(t *testing.T) {
	var call ToolCall
	in := `{"toolCallId":"c","title":"t","content":[{"type":"mystery"},{"type":"terminal","terminalId":"t"}]}`
	if err := json.Unmarshal([]byte(in), &call); err != nil {
		t.Fatal(err)
	}
	if len(call.Content) != 1 {
		t.Fatalf("Content = %#v", call.Content)
	}
	if _, ok := call.Content[0].(TerminalContent); !ok {
		t.Fatalf("Content[0] = %#v", call.Content[0])
	}
}

func TestLenientFieldFallsBackToZero(t *testing.T) {
	var call ToolCall
	if err := json.Unmarshal([]byte(`{"toolCallId":"c","title":"t","kind":5,"status":["x"]}`), &call); err != nil {
		t.Fatalf("a malformed lenient field rejected the message: %v", err)
	}
	if call.Kind != nil || call.Status != nil {
		t.Fatalf("Kind = %v, Status = %v", call.Kind, call.Status)
	}
	var strict ToolCall
	if err := json.Unmarshal([]byte(`{"toolCallId":5,"title":"t"}`), &strict); err == nil {
		t.Fatal("a malformed required field was accepted")
	}
}

func TestToolCallUpdateKeepsAbsentNullAndValueApart(t *testing.T) {
	var update ToolCallUpdate
	if err := json.Unmarshal([]byte(`{"toolCallId":"c","title":null,"status":"completed","rawOutput":null}`), &update); err != nil {
		t.Fatal(err)
	}
	if update.Kind.Set || !update.Title.Set || !update.Title.Null || !update.Status.Set || update.Status.Null || update.Status.Value != ToolCallStatusCompleted {
		t.Fatalf("update = %#v", update)
	}
	if !update.RawOutput.Set || !update.RawOutput.Null || update.RawInput.Set {
		t.Fatalf("raw = %#v / %#v", update.RawInput, update.RawOutput)
	}
	out, err := json.Marshal(update)
	if err != nil {
		t.Fatal(err)
	}
	unionJSONEqual(t, out, []byte(`{"toolCallId":"c","title":null,"status":"completed","rawOutput":null}`))
}

func TestSkipInvalidItemsKeepsTheRest(t *testing.T) {
	var annotations Annotations
	if err := json.Unmarshal([]byte(`{"audience":["user","robot",5]}`), &annotations); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(annotations.Audience, []Role{"user", "robot"}) {
		t.Fatalf("Audience = %v", annotations.Audience)
	}
	if annotations.Audience[1].IsKnown() {
		t.Fatal("an unlisted role reports as known")
	}
}

func TestNullIsEmptyDecodesToEmptySlice(t *testing.T) {
	var request CreateTerminalRequest
	if err := json.Unmarshal([]byte(`{"sessionId":"s","command":"ls","args":null,"env":null}`), &request); err != nil {
		t.Fatal(err)
	}
	if request.Args == nil || len(request.Args) != 0 || request.Env == nil || len(request.Env) != 0 {
		t.Fatalf("Args = %#v, Env = %#v", request.Args, request.Env)
	}
}

func TestUnknownMembersSurviveARoundTrip(t *testing.T) {
	var link ResourceLink
	in := `{"name":"n","uri":"u","brandNew":{"a":[1,2]}}`
	if err := json.Unmarshal([]byte(in), &link); err != nil {
		t.Fatal(err)
	}
	if string(link.Extra["brandNew"]) != `{"a":[1,2]}` {
		t.Fatalf("Extra = %v", link.Extra)
	}
	out, err := json.Marshal(link)
	if err != nil {
		t.Fatal(err)
	}
	unionJSONEqual(t, out, []byte(in))
}

func TestMetaRoundTrips(t *testing.T) {
	var cost Cost
	if err := json.Unmarshal([]byte(`{"amount":1,"currency":"USD","_meta":{"a":{"b":1}}}`), &cost); err != nil {
		t.Fatal(err)
	}
	if string(cost.Meta["a"]) != `{"b":1}` {
		t.Fatalf("Meta = %v", cost.Meta)
	}
	if err := json.Unmarshal([]byte(`{"amount":1,"currency":"USD","_meta":null}`), &cost); err != nil || cost.Meta != nil {
		t.Fatalf("a null _meta must be absent: %v %v", err, cost.Meta)
	}
}

func TestEmptyCapabilityObjectsAreKept(t *testing.T) {
	var caps ClientSessionCapabilities
	if err := json.Unmarshal([]byte(`{"compaction":{},"notices":{}}`), &caps); err != nil {
		t.Fatal(err)
	}
	if caps.Compaction == nil || caps.Notices == nil || caps.ConfigOptions != nil {
		t.Fatalf("caps = %#v", caps)
	}
	out, err := json.Marshal(caps)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"compaction":{}`) {
		t.Fatalf("an advertised empty capability was dropped: %s", out)
	}
}

func TestEnumsAcceptUnknownValues(t *testing.T) {
	var update CompactionUpdate
	if err := json.Unmarshal([]byte(`{"compactionId":"c","status":"_vendor_state"}`), &update); err != nil {
		t.Fatal(err)
	}
	if update.Status.IsKnown() || update.Status != "_vendor_state" {
		t.Fatalf("Status = %q", update.Status)
	}
	if !CompactionStatusCompleted.IsKnown() {
		t.Fatal("a listed status reports as unknown")
	}
}
