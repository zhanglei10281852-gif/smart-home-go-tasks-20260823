package alert

import "time"

type Severity string

const (
	Info     Severity = "info"
	Warning  Severity = "warning"
	Critical Severity = "critical"
)

type Alert struct {
	ID, HomeID, DeviceID, Message string
	Severity                      Severity
	Acknowledged                  bool
	CreatedAt                     time.Time
}

func (a *Alert) Acknowledge() { a.Acknowledged = true }
