package protocol

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protogen"
)

func TestConstantsComeFromTheSchema(t *testing.T) {
	if DaemonFilesSocket != "orchd.sock" {
		t.Fatalf("DaemonFilesSocket = %q", DaemonFilesSocket)
	}
	if HTTPPathsNext != "/next" {
		t.Fatalf("HTTPPathsNext = %q", HTTPPathsNext)
	}
}

func TestGeneratedTypesMatchTheSchema(t *testing.T) {
	schema, err := os.ReadFile("../../../orch/protocol/rpc.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := protogen.Generate(schema)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("rpc_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("rpc_gen.go does not match rpc.schema.json; run `bun run protocol`")
	}
}

func TestAUnionReadsTheShapeItsTagNames(t *testing.T) {
	var ruling ToolGateResult
	if err := json.Unmarshal([]byte(`{"ruling":"refuse","reason":"read-only"}`), &ruling); err != nil {
		t.Fatal(err)
	}
	refuse, ok := ruling.Value.(*ToolGateResultRefuse)
	if !ok || refuse.Reason != "read-only" {
		t.Fatalf("want a refusal with its reason, got %#v", ruling.Value)
	}
	data, err := json.Marshal(ruling)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"ruling":"refuse","reason":"read-only"}` {
		t.Fatalf("round trip changed the line: %s", data)
	}
	if err := json.Unmarshal([]byte(`{"ruling":"maybe"}`), &ruling); err == nil {
		t.Fatal("an unknown ruling was read")
	}
}

func TestAUnionTagCanBeAnEnum(t *testing.T) {
	var signing SigningView
	if err := json.Unmarshal([]byte(`{"kind":"orch"}`), &signing); err != nil {
		t.Fatal(err)
	}
	if _, ok := signing.Value.(*SigningViewOrch); !ok {
		t.Fatalf("want orch's own grants, got %#v", signing.Value)
	}
	kind := SignerKind("").Values()[0]
	if err := json.Unmarshal([]byte(`{"kind":"`+string(kind)+`","keyName":"k"}`), &signing); err != nil {
		t.Fatal(err)
	}
	if signer, ok := signing.Value.(*SignerView); !ok || signer.KeyName != "k" {
		t.Fatalf("want garm's signer, got %#v", signing.Value)
	}
}

func TestAnEnumRefusesAValueItDoesNotList(t *testing.T) {
	var state AgentState
	if err := json.Unmarshal([]byte(`"daydreaming"`), &state); err == nil {
		t.Fatal("an unknown agent state was read")
	}
}

func TestALiteralRefusesAnyOtherValue(t *testing.T) {
	var ok Ok
	if err := json.Unmarshal([]byte(`{"ok":true}`), &ok); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"ok":false}`), &ok); err == nil {
		t.Fatal("ok false was read as ok true")
	}
}

func TestNullishKeepsAbsentAndNullApart(t *testing.T) {
	var patch StatusPatch
	if err := json.Unmarshal([]byte(`{"lastError":null,"task":"t"}`), &patch); err != nil {
		t.Fatal(err)
	}
	if !patch.LastError.IsNull() {
		t.Fatal("lastError null did not read as cleared")
	}
	if task, set := patch.Task.Get(); !set || task != "t" {
		t.Fatal("task did not read as set")
	}
	if !patch.Model.IsZero() {
		t.Fatal("an absent model read as present")
	}
	data, err := json.Marshal(patch)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"task":"t","lastError":null}` {
		t.Fatalf("round trip changed the patch: %s", data)
	}
}

func TestAListIsNeverNull(t *testing.T) {
	data, err := json.Marshal(OwnedAgentsResult{})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"keys":[]}` {
		t.Fatalf("a nil list marshalled as %s", data)
	}
}

func TestALooseObjectKeepsKeysItDoesNotName(t *testing.T) {
	var options TaskOptions
	if err := json.Unmarshal([]byte(`{"agent":"a","priority":3}`), &options); err != nil {
		t.Fatal(err)
	}
	if options.Agent == nil || *options.Agent != "a" || string(options.Extra["priority"]) != "3" {
		t.Fatalf("want agent and the extra key, got %#v", options)
	}
	data, err := json.Marshal(options)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"agent":"a","priority":3}` {
		t.Fatalf("round trip changed the options: %s", data)
	}
}

func TestARequestOmitsParamsAMethodDoesNotTake(t *testing.T) {
	line, err := CallDaemonStatus.Request(7, NoParams{})
	if err != nil {
		t.Fatal(err)
	}
	if string(line) != "{\"id\":7,\"method\":\"daemon-status\"}\n" {
		t.Fatalf("got %q", line)
	}
}

func TestARequestLineReadsBackAsTheMethodsParams(t *testing.T) {
	line, err := CallAck.Request(3, AckParams{ID: "row-1"})
	if err != nil {
		t.Fatal(err)
	}
	request, rpcError := ParseRequest(bytes.TrimSpace(line))
	if rpcError != nil {
		t.Fatal(rpcError)
	}
	if request.Method != MethodAck || request.ID == nil || *request.ID != 3 {
		t.Fatalf("got %#v", request)
	}
	params, err := CallAck.Params(request.Params)
	if err != nil || params.ID != "row-1" {
		t.Fatalf("got %#v, %v", params, err)
	}
}

func TestARequestForAnUnknownMethodIsMethodNotFound(t *testing.T) {
	_, rpcError := ParseRequest([]byte(`{"id":1,"method":"teleport"}`))
	if rpcError == nil || rpcError.Code != ErrorCodeMethodNotFound {
		t.Fatalf("got %v", rpcError)
	}
	_, rpcError = ParseRequest([]byte(`{nope`))
	if rpcError == nil || rpcError.Code != ErrorCodeInvalidRequest {
		t.Fatalf("got %v", rpcError)
	}
}
