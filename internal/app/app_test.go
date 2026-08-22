package app

import (
	"context"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
	"log/slog"
	"testing"
	"time"
)

func testRegistry() *Registry { return NewRegistry(slog.Default()) }
func TestRegisterLoginLogout(t *testing.T) {
	r := testRegistry()
	ctx := context.Background()
	u, err := r.Auth.Register(ctx, "owner@example.com", "secret123")
	if err != nil {
		t.Fatal(err)
	}
	tok, _, err := r.Auth.Login(ctx, u.Email, "secret123")
	if err != nil || tok == "" {
		t.Fatal(err)
	}
	if _, err := r.Auth.Authenticate(ctx, tok); err != nil {
		t.Fatal(err)
	}
	_ = r.Auth.Logout(ctx, tok)
	if _, err := r.Auth.Authenticate(ctx, tok); err == nil {
		t.Fatal("revoked")
	}
}
func TestPairAndCommand(t *testing.T) {
	r := testRegistry()
	ctx := context.Background()
	u := account.User{ID: "u", Email: "u@example.com"}
	if r.Store.CreateUser(ctx, u) != nil {
		t.Fatal("user")
	}
	h := account.Home{ID: "h", OwnerID: u.ID, Name: "Flat", Version: 1}
	if r.Store.CreateHome(ctx, h) != nil {
		t.Fatal("home")
	}
	if r.Store.AddMembership(ctx, account.Membership{HomeID: "h", UserID: "u", Role: account.RoleOwner}) != nil {
		t.Fatal("membership")
	}
	d := device.Device{ID: "d", HomeID: "h", Kind: device.KindLight, Name: "lamp"}
	if err := r.Devices.Pair(ctx, d, "u", "req"); err != nil {
		t.Fatal(err)
	}
	got, _ := r.Store.Device(ctx, "d")
	if got.Status != device.StatusPaired {
		t.Fatal("pair")
	}
	if err := r.Devices.SetStatus(ctx, "d", device.StatusEnabled, 1, "u", "req"); err != nil {
		t.Fatal(err)
	}
	result, err := r.Devices.Command(ctx, "d", "on", "k", "u", "req")
	if err != nil || !result.Accepted {
		t.Fatalf("%v %#v", err, result)
	}
}
func TestEnergyAndTelemetry(t *testing.T) {
	r := testRegistry()
	ctx := context.Background()
	p := energy.Policy{ID: "p", HomeID: "h", Mode: energy.ModeBalanced, MaxPowerW: 100}
	if err := r.Energy.PutPolicy(ctx, p, 0, "u", "r"); err != nil {
		t.Fatal(err)
	}
	if err := r.Devices.Ingest(ctx, device.Reading{DeviceID: "d", Sequence: 1, PowerW: 40, RecordedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	avg, err := r.Devices.PowerSummary(ctx, "d", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil || avg != 40 {
		t.Fatalf("%v %v", err, avg)
	}
	_ = platform.RequestID(ctx)
}
