// Package server handles daemon server HTTP protocol envelopes.
package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

// The HTTP envelope of the daemon protocol: HTTP start lines are REST calls routed by orchd.Routes;
// connections without a start line carry bare JSON request lines.

// envelopeCallID is the request id a REST call carries: one call, one id.
const envelopeCallID = 1

// exchangeSocket is what the envelope writes its refusals and its stream header to.
type exchangeSocket interface {
	Write(text string) bool
	End()
}

// restCall is one REST call: its params from the path, the query and the JSON body in, its answer out.
type restCall struct {
	match  wire.RouteMatch
	verb   string
	query  url.Values
	caller orchd.Optional[string]
}

// httpExchange is one REST call whose body is being read.
type httpExchange struct {
	// unread is the body bytes not yet read.
	unread int
	Call   restCall
}

// envelopeOptions is what the envelope reads a connection for.
type envelopeOptions struct {
	// Token is the bearer token an exchange must carry, absent where the transport itself is private.
	Token orchd.Optional[string]
	// OnExchange is called when an exchange's head is accepted.
	OnExchange func(httpExchange)
	// OnLine is called with each request line, and with the request line a REST call becomes.
	OnLine func(string)
	// Routing is the route table a REST call is matched against.
	Routing envelopeRouting
}

type envelopeHead struct {
	call   restCall
	length orchd.Optional[int]
	bearer orchd.Optional[string]
	caller orchd.Optional[string]
}

type envelopePhase int

const (
	phaseStart envelopePhase = iota
	phaseLines
	phaseClosed
	phaseHead
	phaseBody
)

var (
	envelopeStartLine = regexp.MustCompile(`^([A-Z]+) ([^` + js.SpaceClass + `]+) HTTP/1\.[01]$`)
	envelopeBearer    = regexp.MustCompile(`(?i)^Bearer +`)
	envelopeDigits    = regexp.MustCompile(`^[0-9]+$`)
)

// envelopeAccepted is the head a stream call is answered with before its lines.
const envelopeAccepted = "HTTP/1.1 200 OK\r\nContent-Type: " + orchd.ContentTypesLines + "\r\nConnection: close\r\n\r\n"

// envelopeRouting is every method's route as the router reads it, and the fields of each method's params.
type envelopeRouting struct {
	match  func(verb, path string) wire.RouteOutcome
	fields map[string][]orchd.RouteField
}

// envelopeRoutingOf builds the routing of routes. A route table that does not build is the error.
func envelopeRoutingOf(routes []orchd.Route) (envelopeRouting, error) {
	table := make(map[string]wire.Route, len(routes))
	fields := make(map[string][]orchd.RouteField, len(routes))
	for _, route := range routes {
		method := string(route.Method)
		table[method] = wire.Route{Verb: route.Verb, Path: route.Path, Tag: route.Tag, Summary: route.Summary, Internal: route.Internal}
		fields[method] = route.Fields
	}
	match, err := wire.RouteMatcher(table)
	if err != nil {
		return envelopeRouting{}, fmt.Errorf("server: the route table does not build: %w", err)
	}
	return envelopeRouting{match: match, fields: fields}, nil
}

// callResponse is the one-reply result or error carried by a REST call.
type callResponse struct {
	Kind   string          `json:"kind"`
	Result json.RawMessage `json:"result"`
	Error  *orchd.RPCError `json:"error,omitempty"`
}

// callAnswer formats the whole HTTP response to a one-reply call.
func callAnswer(response callResponse) (string, error) {
	var status int
	var encoded []byte
	var err error
	switch response.Kind {
	case "reply":
		status = http.StatusOK
		if len(response.Result) == 0 {
			encoded = []byte("null")
			break
		}
		// JSON.stringify writes no whitespace, however the result arrived.
		var compact bytes.Buffer
		if err := json.Compact(&compact, response.Result); err != nil {
			return "", err
		}
		encoded = compact.Bytes()
	case "error":
		if response.Error == nil {
			return "", fmt.Errorf("error response has no error")
		}
		var found bool
		status, found = orchd.StatusByCode[string(response.Error.Code)]
		if !found {
			return "", fmt.Errorf("unknown RPC error code %q", response.Error.Code)
		}
		encoded, err = json.Marshal(response.Error)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unsupported reply line kind %q", response.Kind)
	}
	statusText := http.StatusText(status)
	if statusText == "" {
		return "", fmt.Errorf("unknown HTTP status %d", status)
	}
	return fmt.Sprintf("HTTP/1.1 %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", status, statusText, orchd.ContentTypesJSON, len(encoded), encoded), nil
}

// envelopeReader is the state of one connection's envelope: where in a request it stands and the bytes
// it has not consumed.
type envelopeReader struct {
	socket   exchangeSocket
	options  envelopeOptions
	phase    envelopePhase
	head     envelopeHead
	exchange *httpExchange
	buffer   []byte
	err      error
}

// refuse answers a request with its status and ends the connection.
func (r *envelopeReader) refuse(status string) envelopePhase {
	r.socket.Write("HTTP/1.1 " + status + "\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
	r.socket.End()
	return phaseClosed
}

func (r *envelopeReader) readStartLine(line string) envelopePhase {
	start := envelopeStartLine.FindStringSubmatch(line)
	if start == nil {
		return phaseLines
	}
	target := start[2]
	path, search := target, ""
	if queryIndex := strings.Index(target, "?"); queryIndex >= 0 {
		path, search = target[:queryIndex], target[queryIndex+1:]
	}
	verb := strings.ToLower(start[1])
	if !wire.IsHTTPVerb(verb) {
		return r.refuse("405 Method Not Allowed")
	}
	switch found := r.options.Routing.match(verb, path).(type) {
	case wire.RouteMatch:
		query, _ := url.ParseQuery(search)
		r.head = envelopeHead{call: restCall{match: found, verb: verb, query: query}}
		return phaseHead
	case wire.NoVerb:
		return r.refuse("405 Method Not Allowed")
	case wire.NoPath:
	}
	return r.refuse("404 Not Found")
}

func (r *envelopeReader) withHeader(line string) {
	colon := strings.Index(line, ":")
	nameEnd := colon
	if colon < 0 {
		nameEnd = max(len(line)-1, 0)
	}
	name := strings.ToLower(strings.TrimSpace(line[:nameEnd]))
	text := strings.TrimSpace(line[colon+1:])
	switch name {
	case "content-length":
		r.head.length = orchd.Optional[int]{}
		if envelopeDigits.MatchString(text) {
			if number, err := strconv.ParseUint(text, 10, 64); err == nil && number <= js.MaxSafeInteger {
				length := int(number)
				r.head.length = orchd.Some(length)
			}
		}
	case "authorization":
		bearer := envelopeBearer.ReplaceAllString(text, "")
		r.head.bearer = orchd.Some(bearer)
	case protocol.CallerHeader:
		r.head.caller = orchd.Some(text)
	}
}

func (r *envelopeReader) openExchange() envelopePhase {
	length := r.head.length
	if !length.Set && wire.IsBodylessVerb(r.head.call.verb) {
		length = orchd.Some(0)
	}
	if !length.Set {
		return r.refuse("411 Length Required")
	}
	if r.options.Token.Set && (!r.head.bearer.Set || r.head.bearer.Value != r.options.Token.Value) {
		return r.refuse("401 Unauthorized")
	}
	call := r.head.call
	call.caller = r.head.caller
	exchange := &httpExchange{unread: length.Value, Call: call}
	r.exchange = exchange
	if r.options.OnExchange != nil {
		r.options.OnExchange(*exchange)
	}
	return phaseBody
}

// envelopeTakesNoParams reports whether a method's params schema is the undefined one: it accepts no
// params at all, where an optional object accepts an empty one.
func envelopeTakesNoParams(method string) bool {
	schemas := wire.Protocol()
	if _, err := schemas.Params(method, nil); err != nil {
		return false
	}
	_, err := schemas.Params(method, []byte("{}"))
	return err != nil
}

// decodeBodyParams reads the JSON object a call's body carries; a bodyless verb or an empty body carries none.
func decodeBodyParams(call restCall, text string) (map[string]json.RawMessage, bool) {
	bodyParams := map[string]json.RawMessage{}
	if wire.IsBodylessVerb(call.verb) || strings.TrimSpace(text) == "" {
		return bodyParams, true
	}
	if orchjson.Kind([]byte(text)) != '{' || !json.Valid([]byte(text)) || json.Unmarshal([]byte(text), &bodyParams) != nil {
		return nil, false
	}
	return bodyParams, true
}

// parseCallerParam returns the raw caller header a call carries, nil when it carries none.
func parseCallerParam(call restCall) (json.RawMessage, bool) {
	if !call.caller.Set {
		return nil, true
	}
	if !json.Valid([]byte(call.caller.Value)) {
		return nil, false
	}
	return json.RawMessage(call.caller.Value), true
}

// readBody validates the complete body before it sends a success header or dispatches a line.
func (r *envelopeReader) readBody() envelopePhase {
	exchange := r.exchange
	text := string(r.buffer[:exchange.unread])
	call := exchange.Call
	bodyParams, bodyOK := decodeBodyParams(call, text)
	if !bodyOK {
		return r.refuse("400 Bad Request")
	}
	caller, callerOK := parseCallerParam(call)
	if !callerOK {
		return r.refuse("400 Bad Request")
	}
	callerPresent := call.caller.Set
	method := call.match.Method
	params := wire.RouteParams(r.options.Routing.fields[method], call.query, bodyParams, call.match.PathParams, caller, callerPresent)
	exchange.unread = 0
	if wire.IsStreamMethod(method) {
		r.socket.Write(envelopeAccepted)
	}
	encodedMethod, err := json.Marshal(method)
	if err != nil {
		return r.refuse("400 Bad Request")
	}
	line := fmt.Sprintf(`{"id":%d,"method":%s`, envelopeCallID, encodedMethod)
	if !(envelopeTakesNoParams(method) && len(params) == 0) {
		encodedParams, err := json.Marshal(params)
		if err != nil {
			return r.refuse("400 Bad Request")
		}
		line += `,"params":` + string(encodedParams)
	}
	r.options.OnLine(line + "}")
	return phaseClosed
}

func (r *envelopeReader) readLine(raw string) envelopePhase {
	line := strings.TrimSuffix(raw, "\r")
	if r.phase == phaseHead {
		if line == "" {
			return r.openExchange()
		}
		r.withHeader(line)
		return phaseHead
	}
	next := r.phase
	if r.phase == phaseStart {
		next = r.readStartLine(line)
	}
	if next == phaseLines {
		r.options.OnLine(raw)
	}
	return next
}

func (r *envelopeReader) read(chunk []byte) error {
	if r.phase == phaseClosed {
		return r.err
	}
	r.buffer = append(r.buffer, chunk...)
	for {
		if r.phase == phaseBody {
			if len(r.buffer) < r.exchange.unread {
				return nil
			}
			r.phase = r.readBody()
			if r.err != nil {
				return r.err
			}
		}
		if r.phase == phaseClosed {
			r.buffer = nil
			return r.err
		}
		newline := bytes.IndexByte(r.buffer, '\n')
		if newline < 0 {
			return nil
		}
		raw := string(r.buffer[:newline])
		r.buffer = r.buffer[newline+1:]
		r.phase = r.readLine(raw)
		if r.err != nil {
			return r.err
		}
	}
}

// envelopeChunkReader consumes chunks, not lines: Content-Length also terminates a final line without a
// newline. An incomplete body is retained without dispatch; the end of the connection discards it.
func envelopeChunkReader(w exchangeSocket, options envelopeOptions) func([]byte) error {
	reader := &envelopeReader{socket: w, options: options, phase: phaseStart}
	return reader.read
}
