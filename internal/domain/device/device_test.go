package device

import (
	"context"
	"testing"
	"time"
)

func TestTransitions(t *testing.T) {
	d := Device{Status: StatusPaired, Version: 1}
	if err := d.ApplyTransition(StatusEnabled, time.Now()); err != nil {
		t.Fatal(err)
	}
	if d.Version != 2 {
		t.Fatal("version")
	}
	if d.Transition(StatusPaired) == nil {
		t.Fatal("illegal")
	}
	if d.ApplyTransition(StatusDisabled, time.Now()) != nil {
		t.Fatal("disable")
	}
}
func TestTelemetryWindow(t *testing.T) {
	w := TelemetryWindow{Since: time.Now(), Until: time.Now().Add(time.Hour)}
	if w.Validate() != nil {
		t.Fatal("window")
	}
	w.Until = w.Since.Add(25 * time.Hour)
	if w.Validate() == nil {
		t.Fatal("limit")
	}
	if (TelemetryWindow{}).AveragePower() != 0 {
		t.Fatal("empty")
	}
}
func TestCommandSimulator(t *testing.T) {
	r, err := Simulator{}.Send(context.Background(), Command{Action: "on"})
	if err != nil || !r.Accepted {
		t.Fatalf("%v %#v", err, r)
	}
}
