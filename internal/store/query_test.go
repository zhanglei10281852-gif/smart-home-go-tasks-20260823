package store

import "testing"

func TestPageLimits(t *testing.T) {
	for _, in := range []Page{{Limit: -1}, {Limit: 1}, {Limit: 500}, {Offset: -2}} {
		out := in.Normalize()
		if out.Limit < 1 || out.Limit > 200 || out.Offset < 0 {
			t.Fatalf("%#v", out)
		}
	}
}
func TestFilters(t *testing.T) {
	f := DeviceFilter{Status: "enabled"}
	if !f.Match("enabled", "sensor", "door") {
		t.Fatal("status")
	}
	if f.Match("disabled", "sensor", "door") {
		t.Fatal("status mismatch")
	}
}
