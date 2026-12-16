package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"math"
	"testing"
)

func TestRetryDelay(t *testing.T) {
	cases := []struct {
		attempts float64
		want     float64
	}{
		{attempts: -1, want: 500},
		{attempts: 0, want: 500},
		{attempts: 1, want: 1000},
		{attempts: 2, want: 2000},
		{attempts: 6, want: 30000},
		{attempts: 99, want: 30000},
		{attempts: math.NaN(), want: 500},
		{attempts: math.Inf(1), want: 500},
	}
	for _, test := range cases {
		if got := server.RetryDelay(test.attempts); got != test.want {
			t.Errorf("retryDelay(%v) = %v, want %v", test.attempts, got, test.want)
		}
	}
}

func TestRetryAt(t *testing.T) {
	cases := []struct {
		now      float64
		attempts float64
		want     float64
	}{
		{now: 100, attempts: 0, want: 600},
		{now: -1, attempts: 1, want: 1000},
		{now: math.NaN(), attempts: 1, want: 1000},
		{now: 9007199254740991, attempts: 6, want: 9007199254740991},
	}
	for _, test := range cases {
		if got := server.RetryAt(test.now, test.attempts); got != test.want {
			t.Errorf("retryAt(%v, %v) = %v, want %v", test.now, test.attempts, got, test.want)
		}
	}
}
