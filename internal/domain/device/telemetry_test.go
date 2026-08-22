package device

import (
	"testing"
	"time"
)

func TestAveragePower(t *testing.T) {
	w := TelemetryWindow{Samples: []Reading{{PowerW: 2}, {PowerW: 4}}}
	if w.AveragePower() != 3 {
		t.Fatal("average")
	}
}
func TestWindowBoundaries(t *testing.T) {
	now := time.Now()
	w := TelemetryWindow{Since: now, Until: now}
	if w.Validate() != nil {
		t.Fatal("equal")
	}
	w = TelemetryWindow{Since: now, Until: now.Add(-time.Nanosecond)}
	if w.Validate() == nil {
		t.Fatal("reverse")
	}
}
