package app

import (
	"context"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy"
	"log/slog"
	"testing"
	"time"
)

func wfRegistry() *Registry { return NewRegistry(slog.Default()) }
func TestPairValidated(t *testing.T) {
	r := wfRegistry()
	ctx := context.Background()
	u := account.User{ID: "u", Email: "u@x"}
	_ = r.Store.CreateUser(ctx, u)
	_ = r.Store.CreateHome(ctx, account.Home{ID: "h", OwnerID: "u", Name: "Home", Version: 1})
	d, err := r.Devices.PairValidated(ctx, PairRequest{HomeID: "h", ExternalID: "x", Kind: device.KindLight}, "u", "r")
	if err != nil || d.ID == "" {
		t.Fatalf("%v %#v", err, d)
	}
	if _, err := r.Devices.PairValidated(ctx, PairRequest{HomeID: "h", ExternalID: "x"}, "u", "r"); err == nil {
		t.Fatal("duplicate")
	}
}
func TestPageAndSnapshot(t *testing.T) {
	r := wfRegistry()
	ctx := context.Background()
	_ = r.Store.CreateHome(ctx, account.Home{ID: "h", Name: "H", Version: 1})
	for i := 0; i < 5; i++ {
		_ = r.Store.CreateDevice(ctx, device.Device{ID: string(rune('a' + i)), HomeID: "h", Name: "d", Status: device.StatusEnabled})
	}
	p, err := r.Devices.Page(ctx, "h", 0, 2)
	if err != nil || len(p.Items) != 2 || !p.HasMore {
		t.Fatalf("%v %#v", err, p)
	}
	snap, err := r.Snapshot(ctx, "h", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil || len(snap.Devices) != 5 {
		t.Fatalf("%v %#v", err, snap)
	}
}
func TestWindowValidation(t *testing.T) {
	r := wfRegistry()
	if r.ValidateAuditQuery(AuditQuery{HomeID: "h", Since: time.Now(), Until: time.Now().Add(-time.Hour)}) == nil {
		t.Fatal("range")
	}
	w := PolicyWindow{Policy: energy.Policy{HomeID: "h", Mode: energy.ModeBalanced, MaxPowerW: 10}, Items: []energy.ScheduleItem{{DeviceID: "d", StartMinute: 1, Duration: 2, PowerW: 4}}}
	if err := r.Energy.ValidateWindow(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Energy.OptimizeWindow(context.Background(), w); err != nil {
		t.Fatal(err)
	}
}
func TestUtilityContracts(t *testing.T) {
	if ValidateRequestID("bad") == nil {
		t.Fatal("request id")
	}
	if NormalizeAction("  ON ") != "on" {
		t.Fatal("action")
	}
	if !IsTerminalJob("succeeded") {
		t.Fatal("terminal")
	}
	if err := EnsureSameHome([]device.Device{{HomeID: "a"}, {HomeID: "b"}}); err == nil {
		t.Fatal("home")
	}
}
