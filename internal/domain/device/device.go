package device

import (
	"errors"
	"time"
)

type Status string

const (
	StatusPaired   Status = "paired"
	StatusEnabled  Status = "enabled"
	StatusDisabled Status = "disabled"
	StatusRetired  Status = "retired"
)

type Kind string

const (
	KindLight      Kind = "light"
	KindThermostat Kind = "thermostat"
	KindLock       Kind = "lock"
	KindMeter      Kind = "meter"
	KindSensor     Kind = "sensor"
)

type Device struct {
	ID, HomeID, RoomID, Name, Vendor, ExternalID string
	Kind                                         Kind
	Status                                       Status
	Version                                      int64
	LastSeenAt                                   *time.Time
	CreatedAt, UpdatedAt                         time.Time
}
type Reading struct {
	DeviceID             string
	Sequence             int64
	TemperatureC, PowerW float64
	RecordedAt           time.Time
}

func (d Device) CanCommand() bool { return d.Status == StatusEnabled }
func (d Device) Transition(next Status) error {
	valid := (d.Status == StatusPaired && next == StatusEnabled) || (d.Status == StatusPaired && next == StatusDisabled) || (d.Status == StatusEnabled && next == StatusDisabled) || (d.Status == StatusDisabled && next == StatusEnabled) || (next == StatusRetired && d.Status != StatusRetired)
	if !valid {
		return errors.New("invalid device status transition")
	}
	return nil
}
func (d *Device) ApplyTransition(next Status, now time.Time) error {
	if err := d.Transition(next); err != nil {
		return err
	}
	d.Status = next
	d.Version++
	d.UpdatedAt = now
	return nil
}
