package device

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

func ValidateID(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id required")
	}
	if len(id) > 128 {
		return errors.New("id too long")
	}
	return nil
}
func ValidateName(name string) error {
	n := strings.TrimSpace(name)
	if n == "" {
		return errors.New("name required")
	}
	if len(n) > 120 {
		return errors.New("name too long")
	}
	return nil
}
func ValidateVendor(v string) error {
	if strings.TrimSpace(v) == "" {
		return errors.New("vendor required")
	}
	return nil
}
func ValidateExternalID(v string) error {
	if strings.TrimSpace(v) == "" {
		return errors.New("external id required")
	}
	if strings.ContainsAny(v, "\r\n") {
		return errors.New("external id contains newline")
	}
	return nil
}
func ValidateKind(k Kind) error {
	switch k {
	case KindLight, KindThermostat, KindLock, KindMeter, KindSensor:
		return nil
	default:
		return fmt.Errorf("unsupported kind %q", k)
	}
}
func ValidateStatus(s Status) error {
	switch s {
	case StatusPaired, StatusEnabled, StatusDisabled, StatusRetired:
		return nil
	default:
		return fmt.Errorf("unsupported status %q", s)
	}
}
func ValidateReading(r Reading) error {
	if err := ValidateID(r.DeviceID); err != nil {
		return err
	}
	if r.Sequence <= 0 {
		return errors.New("sequence must be positive")
	}
	if math.IsNaN(r.PowerW) || math.IsInf(r.PowerW, 0) {
		return errors.New("power not finite")
	}
	if math.IsNaN(r.TemperatureC) || math.IsInf(r.TemperatureC, 0) {
		return errors.New("temperature not finite")
	}
	if r.RecordedAt.IsZero() {
		return errors.New("recorded at required")
	}
	return nil
}
func ValidateWindowBounds(s, e time.Time) error {
	if s.IsZero() || e.IsZero() {
		return errors.New("bounds required")
	}
	if e.Before(s) {
		return errors.New("end before start")
	}
	if e.Sub(s) > 24*time.Hour {
		return errors.New("window exceeds day")
	}
	return nil
}
func ValidateCommand(c Command) error {
	if err := ValidateID(c.DeviceID); err != nil {
		return err
	}
	if strings.TrimSpace(c.Action) == "" {
		return errors.New("action required")
	}
	if len(c.IdempotencyKey) < 8 {
		return errors.New("idempotency key too short")
	}
	return nil
}
func ValidateDevice(d Device) error {
	checks := []error{ValidateID(d.ID), ValidateID(d.HomeID), ValidateName(d.Name), ValidateVendor(d.Vendor), ValidateExternalID(d.ExternalID), ValidateKind(d.Kind), ValidateStatus(d.Status)}
	for _, err := range checks {
		if err != nil {
			return err
		}
	}
	if d.Version < 1 {
		return errors.New("version must be positive")
	}
	return nil
}
func SanitizeLabel(v string) string { return strings.Join(strings.Fields(v), " ") }
func IsPowerCapExceeded(samples []Reading, cap float64) bool {
	var total float64
	for _, s := range samples {
		total += s.PowerW
	}
	return total > cap
}
func SequenceGap(prev, next int64) bool { return next > prev+1 }
func NewReading(id string, seq int64, p, t float64, now time.Time) (Reading, error) {
	r := Reading{DeviceID: id, Sequence: seq, PowerW: p, TemperatureC: t, RecordedAt: now}
	return r, ValidateReading(r)
}
func CloneReadings(in []Reading) []Reading { return append([]Reading(nil), in...) }
func CloneDevice(d Device) Device {
	if d.LastSeenAt != nil {
		t := *d.LastSeenAt
		d.LastSeenAt = &t
	}
	return d
}
func DeviceAge(d Device, now time.Time) time.Duration { return now.Sub(d.UpdatedAt) }
func Stale(d Device, now time.Time, ttl time.Duration) bool {
	return d.LastSeenAt == nil || now.Sub(*d.LastSeenAt) > ttl
}
func IsActuator(k Kind) bool       { return k == KindLight || k == KindThermostat || k == KindLock }
func IsSensor(k Kind) bool         { return k == KindMeter || k == KindSensor }
func StatusTerminal(s Status) bool { return s == StatusRetired }
func CanPair(d Device) bool        { return d.Status == "" || d.Status == StatusPaired || d.Status == StatusRetired }
func MergeMetadata(base, extra map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}
func RequiredCapabilities(k Kind) []string {
	switch k {
	case KindLight:
		return []string{"power"}
	case KindThermostat:
		return []string{"power", "temperature"}
	case KindLock:
		return []string{"lock"}
	case KindMeter:
		return []string{"power", "energy"}
	default:
		return []string{"occupancy"}
	}
}
func CompatibleAction(k Kind, action string) bool {
	switch k {
	case KindLight:
		return action == "on" || action == "off"
	case KindThermostat:
		return action == "heat" || action == "cool"
	case KindLock:
		return action == "lock" || action == "unlock"
	default:
		return false
	}
}
func NormalizeSequence(seq int64) int64 {
	if seq < 0 {
		return 0
	}
	return seq
}
