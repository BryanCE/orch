package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"
)

type testHandler struct {
	onRequest      func(context.Context, string, json.RawMessage) (any, error)
	onNotification func(context.Context, string, json.RawMessage)
}

func (h testHandler) HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error) {
	if h.onRequest != nil {
		return h.onRequest(ctx, method, params)
	}
	return nil, ErrMethodNotFound(method)
}

func (h testHandler) HandleNotification(ctx context.Context, method string, params json.RawMessage) {
	if h.onNotification != nil {
		h.onNotification(ctx, method, params)
	}
}

func TestConnOutOfOrderAndConcurrentCalls(t *testing.T) {
	client, agent := net.Pipe()
	conn := NewConn(client, client, nil)
	defer conn.Close()
	go func() {
		r := bufio.NewReader(agent)
		var requests []map[string]json.RawMessage
		for range 100 {
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			var request map[string]json.RawMessage
			if json.Unmarshal(line, &request) != nil {
				return
			}
			requests = append(requests, request)
		}
		for i := len(requests) - 1; i >= 0; i-- {
			var id json.RawMessage
			_ = json.Unmarshal(requests[i]["id"], &id)
			var params map[string]int
			_ = json.Unmarshal(requests[i]["params"], &params)
			response, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": params["value"]})
			_, _ = agent.Write(append(response, '\n'))
		}
	}()
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func(value int) {
			defer wg.Done()
			var answer int
			if err := conn.Call(context.Background(), "echo", map[string]int{"value": value}, &answer); err != nil {
				t.Errorf("call %d: %v", value, err)
			} else if answer != value {
				t.Errorf("call %d answered %d", value, answer)
			}
		}(i)
	}
	wg.Wait()
}

func TestConnCancellationWritesCancelRequest(t *testing.T) {
	client, agent := net.Pipe()
	conn := NewConn(client, client, nil)
	defer conn.Close()
	seenCancel := make(chan struct{})
	requestReceived := make(chan struct{})
	go func() {
		r := bufio.NewReader(agent)
		_, _ = r.ReadBytes('\n')
		close(requestReceived)
		line, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var notification struct {
			Method string `json:"method"`
		}
		if json.Unmarshal(line, &notification) == nil && notification.Method == MethodCancelRequest {
			close(seenCancel)
		}
	}()
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { result <- conn.Call(ctx, "slow", map[string]string{}, nil) }()
	<-requestReceived
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("Call error = %v", err)
	}
	select {
	case <-seenCancel:
	case <-time.After(time.Second):
		t.Fatal("$/cancel_request not sent")
	}
}

func TestConnCloseFailsPendingCalls(t *testing.T) {
	client, agent := net.Pipe()
	conn := NewConn(client, client, nil)
	defer agent.Close()
	result := make(chan error, 1)
	go func() { result <- conn.Call(context.Background(), "wait", nil, nil) }()
	_, _ = bufio.NewReader(agent).ReadBytes('\n')
	_ = conn.Close()
	if err := <-result; !errors.Is(err, ErrClosed) {
		t.Fatalf("pending call error = %v", err)
	}
}

func TestConnOversizedLineCloses(t *testing.T) {
	client, agent := net.Pipe()
	conn := NewConn(client, client, nil, WithMaxMessageBytes(4))
	defer agent.Close()
	_, _ = io.WriteString(agent, "12345\n")
	select {
	case <-conn.Done():
	case <-time.After(time.Second):
		t.Fatal("connection did not close")
	}
	var tooLarge *MessageTooLargeError
	if !errors.As(conn.Err(), &tooLarge) {
		t.Fatalf("close error = %v", conn.Err())
	}
}

func TestConnUnknownRequestMethod(t *testing.T) {
	client, agent := net.Pipe()
	conn := NewConn(client, client, nil)
	defer conn.Close()
	_, _ = io.WriteString(agent, "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"unknown\",\"params\":{}}\n")
	line, err := bufio.NewReader(agent).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		Error Error `json:"error"`
	}
	if err := json.Unmarshal(line, &response); err != nil {
		t.Fatal(err)
	}
	if response.Error.Code != CodeMethodNotFound {
		t.Fatalf("error code = %d", response.Error.Code)
	}
}

func TestResponseWaitsForEarlierNotification(t *testing.T) {
	client, agent := net.Pipe()
	notificationHandled := make(chan struct{})
	conn := NewConn(client, client, testHandler{onNotification: func(context.Context, string, json.RawMessage) {
		close(notificationHandled)
	}})
	defer conn.Close()
	callDone := make(chan error, 1)
	go func() {
		var value int
		callDone <- conn.Call(context.Background(), "call", nil, &value)
	}()
	line, err := bufio.NewReader(agent).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var request map[string]json.RawMessage
	_ = json.Unmarshal(line, &request)
	_, _ = io.WriteString(agent, "{\"jsonrpc\":\"2.0\",\"method\":\"update\",\"params\":{}}\n")
	response := fmt.Sprintf("{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":1}\n", requestIDText(request["id"]))
	_, _ = io.WriteString(agent, response)
	if err := <-callDone; err != nil {
		t.Fatal(err)
	}
	select {
	case <-notificationHandled:
	default:
		t.Fatal("response returned before earlier notification was handled")
	}
}

func requestIDText(id json.RawMessage) string {
	var number int64
	_ = json.Unmarshal(id, &number)
	return strconv.FormatInt(number, 10)
}
