package store

import (
	"context"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"testing"
	"time"
)

func TestMemoryPersistence(t *testing.T) {
	s := NewMemory()
	ctx := context.Background()
	u := account.User{ID: "u", Email: "u@example.com"}
	if s.CreateUser(ctx, u) != nil {
		t.Fatal("user")
	}
	if _, err := s.UserByEmail(ctx, u.Email); err != nil {
		t.Fatal(err)
	}
	d := device.Device{ID: "d", HomeID: "h", Status: device.StatusEnabled, Version: 1}
	if s.CreateDevice(ctx, d) != nil {
		t.Fatal("device")
	}
	got, _ := s.Device(ctx, "d")
	got.Version = 2
	if s.UpdateDevice(ctx, got, 1) != nil {
		t.Fatal("update")
	}
	if s.UpdateDevice(ctx, got, 1) != ErrConflict {
		t.Fatal("conflict")
	}
	if s.RecordReading(ctx, device.Reading{DeviceID: "d", Sequence: 1, RecordedAt: time.Now()}) != nil {
		t.Fatal("reading")
	}
	x, _ := s.Readings(ctx, "d", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if len(x) != 1 {
		t.Fatal("readings")
	}
}
func TestPagingAndFilter(t *testing.T) {
	if (Page{Limit: 0}).Normalize().Limit != 50 {
		t.Fatal("default")
	}
	if !(DeviceFilter{Query: "lamp"}).Match("enabled", "light", "Ceiling Lamp") {
		t.Fatal("match")
	}
}
