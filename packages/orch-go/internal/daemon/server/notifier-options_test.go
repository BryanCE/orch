package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestNotifierOptionsAreThisMachinesOwn(t *testing.T) {
	state := &DaemonState{Services: types.DaemonServices{}}
	options := NotifierOptions(state)
	if options.Getenv == nil || options.Exists == nil || options.Runner == nil || options.DingAvailable == nil || options.PlayDing == nil || options.Fetch == nil {
		t.Fatalf("a machine value is missing: %+v", options)
	}
}

func TestNotifierOptionsFetchPostsAndReadsTheStatus(t *testing.T) {
	var method, contentType string
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, contentType = r.Method, r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer hook.Close()
	delivered, err := NotifierOptions(&DaemonState{}).Fetch(context.Background(), hook.URL, "application/json", "{}", time.Second)
	if err != nil || !delivered || method != http.MethodPost || contentType != "application/json" {
		t.Fatalf("delivered %v err %v method %q type %q", delivered, err, method, contentType)
	}
	refuser := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }))
	defer refuser.Close()
	delivered, err = NotifierOptions(&DaemonState{}).Fetch(context.Background(), refuser.URL, "application/json", "{}", time.Second)
	if err != nil || delivered {
		t.Fatalf("a refusing hook delivered %v err %v", delivered, err)
	}
}
