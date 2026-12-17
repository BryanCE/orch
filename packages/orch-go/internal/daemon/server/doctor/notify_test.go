package doctor_test

import (
	"context"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckNotifiersWithNothingConfigured(t *testing.T) {
	got, err := doctor.CheckNotifiers(context.Background(), doctor.DoctorContext{OrchDir: types.OrchDir(t.TempDir()), Getenv: func(string) string { return "" }}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Id != "notifiers" || got.Status != types.CheckStatusOk || got.Detail != "no notifiers configured" {
		t.Fatalf("unconfigured notifiers = %+v", got)
	}
	got, err = doctor.CheckNotifiers(context.Background(), doctor.DoctorContext{OrchDir: types.OrchDir(t.TempDir()), Getenv: func(string) string { return "" }}, &types.OrchSettings{}, nil)
	if err != nil || got.Detail != "no notifiers configured" {
		t.Fatalf("empty notify list = %+v, %v", got, err)
	}
}

func TestCheckNotifiersFailsAnEntryMissingItsField(t *testing.T) {
	current := &types.OrchSettings{Notify: []types.NotifyEntry{{ID: "webhook"}}}
	got, err := doctor.CheckNotifiers(context.Background(), doctor.DoctorContext{OrchDir: types.OrchDir(t.TempDir()), Getenv: func(string) string { return "" }}, current, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != types.CheckStatusFail {
		t.Fatalf("a webhook with no url = %+v", got)
	}
	if !strings.Contains(got.Detail, `webhook: webhook requires url; fix: add url = "..." to [[notify]]`) {
		t.Fatalf("detail = %q", got.Detail)
	}
}

func TestCheckNotifySinks(t *testing.T) {
	if got := doctor.CheckNotifySinks(t.Context(), doctor.DoctorContext{Backends: registry.NewRegistryOf(), Getenv: func(string) string { return "" }}, nil, types.BinaryStatus{}); got.Status != types.CheckStatusOk || got.Detail != "no notify sinks configured" {
		t.Fatalf("no sinks = %+v", got)
	}
	bad := "not a url"
	insecure := "ftp://host/path"
	current := &types.OrchSettings{Notify: []types.NotifyEntry{
		{ID: "webhook", URL: orchd.Some(bad)},
		{ID: "webhook", URL: orchd.Some(insecure)},
		{ID: "webhook"},
		{ID: "command"},
	}}
	got := doctor.CheckNotifySinks(t.Context(), doctor.DoctorContext{Backends: registry.NewRegistryOf(), Getenv: func(string) string { return "" }}, current, types.BinaryStatus{})
	if got.Status != types.CheckStatusWarn || got.Id != "notify-sinks" {
		t.Fatalf("undeliverable sinks = %+v", got)
	}
	for _, want := range []string{
		"undeliverable: webhook sink #1 URL is not well-formed",
		"webhook sink #2 URL is not http/https",
		"webhook sink #3 URL is not well-formed",
		"command sink #4 binary \"\" is not on PATH",
	} {
		if !strings.Contains(got.Detail, want) {
			t.Fatalf("detail %q lacks %q", got.Detail, want)
		}
	}
	good := "https://example.com/hook"
	ok := doctor.CheckNotifySinks(t.Context(), doctor.DoctorContext{Backends: registry.NewRegistryOf(), Getenv: func(string) string { return "" }}, &types.OrchSettings{Notify: []types.NotifyEntry{{ID: "webhook", URL: orchd.Some(good)}}}, types.BinaryStatus{})
	if ok.Status != types.CheckStatusOk || ok.Detail != "1 configured sink, all deliverable" {
		t.Fatalf("one good sink = %+v", ok)
	}
}

func TestCheckNotificationsNamesItsCheck(t *testing.T) {
	got := doctor.CheckNotifications(t.Context(), doctor.DoctorContext{Backends: registry.NewRegistryOf(), Getenv: func(string) string { return "" }}, types.BinaryStatus{})
	if got.Id != "notifications" || got.Label != "Desktop notifications" {
		t.Fatalf("notifications = %+v", got)
	}
	if got.Status != types.CheckStatusOk && got.Status != types.CheckStatusWarn {
		t.Fatalf("notifications status = %q", got.Status)
	}
}
