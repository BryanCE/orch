// Package server handles daemon server HTTP protocol envelopes.
package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

// The HTTP envelope of the daemon protocol: HTTP start lines are REST calls routed by orchd.Routes;
// connections without a start line carry bare JSON request lines.

// envelopeMaxSafeInteger is the largest whole number a JSON number carries without loss, which bounds a
// Content-Length the envelope accepts.
const envelopeMaxSafeInteger = 1<<53 - 1

// envelopeCallID is the request id a REST call carries: one call, one id.
const envelopeCallID = 1

// ExchangeSocket is what the envelope writes its refusals and its stream header to.
type ExchangeSocket interface {
	Write(text string) bool
	End()
}

// RestCall is one REST call: its params from the path, the query and the JSON body in, its answer out.
type RestCall struct {
	Match  wire.RouteMatch
	Verb   string
	Query  url.Values
	Caller *string
}

// HttpExchange is one REST call whose body is being read.
type HttpExchange struct {
	// Unread is the body bytes not yet read.
	Unread int
	Call   RestCall
}

// EnvelopeOptions is what the envelope reads a connection for.
type EnvelopeOptions struct {
	// Token is the bearer token an exchange must carry, or nil where the transport itself is private.
	Token *string
	// OnExchange is called when an exchange's head is accepted.
	OnExchange func(HttpExchange)
	// OnLine is called with each request line, and with the request line a REST call becomes.
	OnLine func(string)
}

type envelopeHead struct {
	call   RestCall
	length *int
	bearer *string
	caller *string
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
	envelopeStartLine = regexp.MustCompile(`^([A-Z]+) (\S+) HTTP/1\.[01]$`)
	envelopeAccepted  = "HTTP/1.1 200 OK\r\nContent-Type: " + protocol.ContentTypes["lines"] + "\r\nConnection: close\r\n\r\n"
	envelopeBearer    = regexp.MustCompile(`(?i)^Bearer +`)
	envelopeDigits    = regexp.MustCompile(`^[0-9]+$`)
)

// envelopeRoutes is every method's route as the router reads it, and the fields of each method's params.
var envelopeRoutes = sync.OnceValues(func() (func(string, string) any, map[string][]orchd.RouteField) {
	table := make(map[string]wire.Route, len(orchd.Routes))
	fields := make(map[string][]orchd.RouteField, len(orchd.Routes))
	for _, route := range orchd.Routes {
		method := string(route.Method)
		table[method] = wire.Route{Verb: route.Verb, Path: route.Path, Tag: route.Tag, Summary: route.Summary, Internal: route.Internal}
		fields[method] = route.Fields
	}
	match, err := wire.RouteMatcher(table)
	if err != nil {
		panic(fmt.Sprintf("server: the route table does not build: %v", err))
	}
	return match, fields
})

// CallResponse is the one-reply result or error carried by a REST call.
type CallResponse struct {
	Kind   string          `json:"kind"`
	Result json.RawMessage `json:"result"`
	Error  *orchd.RPCError `json:"error,omitempty"`
}

// CallAnswer formats the whole HTTP response to a one-reply call.
func CallAnswer(response CallResponse) (string, error) {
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
		status, found = protocol.STATUS_BY_CODE[string(response.Error.Code)]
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
	socket   ExchangeSocket
	options  EnvelopeOptions
	phase    envelopePhase
	head     envelopeHead
	exchange *HttpExchange
	buffer   []byte
}

// refuse answers a request with its status and ends the connection.
func (r *envelopeReader) refuse(status string) envelopePhase {
	r.socket.Write("HTTP/1.1 " + status + "\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
	r.socket.End()
	return phaseClosed
}

func envelopeVerb(value string) bool {
	for _, verb := range wire.HTTP_VERBS {
		if verb == value {
			return true
		}
	}
	return false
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
	if !envelopeVerb(verb) {
		return r.refuse("405 Method Not Allowed")
	}
	match, _ := envelopeRoutes()
	switch found := match(verb, path).(type) {
	case wire.RouteMatch:
		query, _ := url.ParseQuery(search)
		r.head = envelopeHead{call: RestCall{Match: found, Verb: verb, Query: query}}
		return phaseHead
	case string:
		if found == "no-path" {
			return r.refuse("404 Not Found")
		}
		return r.refuse("405 Method Not Allowed")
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
		r.head.length = nil
		if envelopeDigits.MatchString(text) {
			if number, err := strconv.ParseUint(text, 10, 64); err == nil && number <= envelopeMaxSafeInteger {
				length := int(number)
				r.head.length = &length
			}
		}
	case "authorization":
		bearer := envelopeBearer.ReplaceAllString(text, "")
		r.head.bearer = &bearer
	case protocol.CallerHeader:
		r.head.caller = &text
	}
}

func (r *envelopeReader) openExchange() envelopePhase {
	length := r.head.length
	if length == nil {
		if _, bodyless := wire.BODYLESS_VERBS[r.head.call.Verb]; bodyless {
			none := 0
			length = &none
		}
	}
	if length == nil {
		return r.refuse("411 Length Required")
	}
	if r.options.Token != nil && (r.head.bearer == nil || *r.head.bearer != *r.options.Token) {
		return r.refuse("401 Unauthorized")
	}
	call := r.head.call
	call.Caller = r.head.caller
	exchange := &HttpExchange{Unread: *length, Call: call}
	r.exchange = exchange
	if r.options.OnExchange != nil {
		r.options.OnExchange(*exchange)
	}
	return phaseBody
}

// envelopeDecode parses text as one JSON value, keeping numbers as written.
func envelopeDecode(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the JSON value")
	}
	return value, nil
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

// readBody validates the complete body before it sends a success header or dispatches a line.
func (r *envelopeReader) readBody() envelopePhase {
	exchange := r.exchange
	text := string(r.buffer[:exchange.Unread])
	call := exchange.Call
	bodyParams := map[string]any{}
	if _, bodyless := wire.BODYLESS_VERBS[call.Verb]; !bodyless && strings.TrimSpace(text) != "" {
		parsed, err := envelopeDecode(text)
		if err != nil {
			return r.refuse("400 Bad Request")
		}
		record, isRecord := parsed.(map[string]any)
		if !isRecord {
			return r.refuse("400 Bad Request")
		}
		bodyParams = record
	}
	var caller any
	callerPresent := call.Caller != nil
	if callerPresent {
		parsed, err := envelopeDecode(*call.Caller)
		if err != nil {
			return r.refuse("400 Bad Request")
		}
		caller = parsed
	}
	method := call.Match.Method
	_, fields := envelopeRoutes()
	params := wire.RouteParams(fields[method], call.Query, bodyParams, call.Match.PathParams, caller, callerPresent)
	exchange.Unread = 0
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

func (r *envelopeReader) read(chunk []byte) {
	if r.phase == phaseClosed {
		return
	}
	r.buffer = append(r.buffer, chunk...)
	for {
		if r.phase == phaseBody {
			if len(r.buffer) < r.exchange.Unread {
				return
			}
			r.phase = r.readBody()
		}
		if r.phase == phaseClosed {
			r.buffer = nil
			return
		}
		newline := bytes.IndexByte(r.buffer, '\n')
		if newline < 0 {
			return
		}
		raw := string(r.buffer[:newline])
		r.buffer = r.buffer[newline+1:]
		r.phase = r.readLine(raw)
	}
}

// EnvelopeReader consumes chunks, not lines: Content-Length also terminates a final line without a
// newline. An incomplete body is retained without dispatch; the end of the connection discards it.
func EnvelopeReader(w ExchangeSocket, options EnvelopeOptions) func([]byte) {
	reader := &envelopeReader{socket: w, options: options, phase: phaseStart}
	return reader.read
}
