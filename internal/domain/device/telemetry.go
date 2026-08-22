package device

import (
	"errors"
	"time"
)

type TelemetryWindow struct {
	Since, Until time.Time
	Samples      []Reading
}

func (w TelemetryWindow) Validate() error {
	if w.Until.Before(w.Since) {
		return errors.New("invalid telemetry window")
	}
	if w.Until.Sub(w.Since) > 48*time.Hour {
		return errors.New("telemetry window too large")
	}
	return nil
}
func (w TelemetryWindow) AveragePower() float64 {
	if len(w.Samples) == 0 {
		return 0
	}
	var total float64
	for _, s := range w.Samples {
		total += s.PowerW
	}
	return total / float64(len(w.Samples))
}
