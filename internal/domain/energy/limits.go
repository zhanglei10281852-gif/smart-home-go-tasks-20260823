package energy

import (
	"errors"
	"math"
	"sort"
)

type Limit struct {
	Name         string
	Lower, Upper float64
	Priority     int
}

func (l Limit) Validate() error {
	if l.Name == "" {
		return errors.New("limit name required")
	}
	if math.IsNaN(l.Lower) || math.IsNaN(l.Upper) {
		return errors.New("limit NaN")
	}
	if l.Lower > l.Upper {
		return errors.New("lower above upper")
	}
	if l.Priority < 0 {
		return errors.New("priority negative")
	}
	return nil
}
func (l Limit) Contains(v float64) bool { return v >= l.Lower && v <= l.Upper }
func SortLimits(in []Limit) []Limit {
	out := append([]Limit(nil), in...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority == out[j].Priority {
			return out[i].Name < out[j].Name
		}
		return out[i].Priority < out[j].Priority
	})
	return out
}
func ChooseLimit(in []Limit, v float64) (Limit, bool) {
	for _, l := range SortLimits(in) {
		if l.Contains(v) {
			return l, true
		}
	}
	return Limit{}, false
}
func SumPower(items []ScheduleItem) float64 {
	var total float64
	for _, i := range items {
		total += i.PowerW
	}
	return total
}
func FitsCapacity(items []ScheduleItem, cap float64) bool { return cap >= 0 && SumPower(items) <= cap }
func ClampPower(v, cap float64) float64 {
	if v < 0 {
		return 0
	}
	if cap >= 0 && v > cap {
		return cap
	}
	return v
}
func FilterWindow(items []ScheduleItem, start, end int) []ScheduleItem {
	out := make([]ScheduleItem, 0)
	for _, i := range items {
		if i.StartMinute >= start && i.StartMinute < end {
			out = append(out, i)
		}
	}
	return out
}
func DurationTotal(items []ScheduleItem) int {
	var n int
	for _, i := range items {
		n += i.Duration
	}
	return n
}
func HasOverlap(a, b ScheduleItem) bool {
	return a.StartMinute < b.StartMinute+b.Duration && b.StartMinute < a.StartMinute+a.Duration
}
func AnyOverlap(items []ScheduleItem) bool {
	for i := range items {
		for j := i + 1; j < len(items); j++ {
			if items[i].DeviceID == items[j].DeviceID && HasOverlap(items[i], items[j]) {
				return true
			}
		}
	}
	return false
}
func NormalizeItems(items []ScheduleItem) []ScheduleItem {
	out := append([]ScheduleItem(nil), items...)
	for i := range out {
		if out[i].StartMinute < 0 {
			out[i].StartMinute = 0
		}
		if out[i].Duration < 0 {
			out[i].Duration = 0
		}
		if out[i].PowerW < 0 {
			out[i].PowerW = 0
		}
	}
	return out
}
func ValidateItems(items []ScheduleItem) error {
	for _, i := range items {
		if i.DeviceID == "" {
			return errors.New("device required")
		}
		if i.StartMinute < 0 || i.StartMinute >= 1440 {
			return errors.New("start outside day")
		}
		if i.Duration <= 0 {
			return errors.New("duration required")
		}
		if i.StartMinute+i.Duration > 1440 {
			return errors.New("item crosses day")
		}
		if i.PowerW < 0 {
			return errors.New("power negative")
		}
	}
	return nil
}
func GroupByDevice(items []ScheduleItem) map[string][]ScheduleItem {
	out := map[string][]ScheduleItem{}
	for _, i := range items {
		out[i.DeviceID] = append(out[i.DeviceID], i)
	}
	return out
}
func DeviceTotals(items []ScheduleItem) map[string]float64 {
	out := map[string]float64{}
	for _, i := range items {
		out[i.DeviceID] += i.PowerW
	}
	return out
}
func MaxPower(items []ScheduleItem) float64 {
	var max float64
	for _, i := range items {
		if i.PowerW > max {
			max = i.PowerW
		}
	}
	return max
}
func MinPower(items []ScheduleItem) float64 {
	if len(items) == 0 {
		return 0
	}
	min := items[0].PowerW
	for _, i := range items[1:] {
		if i.PowerW < min {
			min = i.PowerW
		}
	}
	return min
}
func StableOrder(items []ScheduleItem) []ScheduleItem {
	out := append([]ScheduleItem(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].StartMinute == out[j].StartMinute {
			return out[i].DeviceID < out[j].DeviceID
		}
		return out[i].StartMinute < out[j].StartMinute
	})
	return out
}
func ScheduleEqual(a, b []ScheduleItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
func ReplaceDevice(items []ScheduleItem, from, to string) []ScheduleItem {
	out := append([]ScheduleItem(nil), items...)
	for i := range out {
		if out[i].DeviceID == from {
			out[i].DeviceID = to
		}
	}
	return out
}
func RemoveDevice(items []ScheduleItem, id string) []ScheduleItem {
	out := make([]ScheduleItem, 0, len(items))
	for _, i := range items {
		if i.DeviceID != id {
			out = append(out, i)
		}
	}
	return out
}
func AddDuration(items []ScheduleItem, delta int) []ScheduleItem {
	out := append([]ScheduleItem(nil), items...)
	for i := range out {
		out[i].Duration += delta
	}
	return out
}
func AddPower(items []ScheduleItem, delta float64) []ScheduleItem {
	out := append([]ScheduleItem(nil), items...)
	for i := range out {
		out[i].PowerW += delta
	}
	return out
}
func Positive(items []ScheduleItem) []ScheduleItem {
	out := make([]ScheduleItem, 0, len(items))
	for _, i := range items {
		if i.PowerW > 0 && i.Duration > 0 {
			out = append(out, i)
		}
	}
	return out
}
func SelectPriority(limits []Limit, priority int) []Limit {
	out := make([]Limit, 0)
	for _, l := range limits {
		if l.Priority == priority+1 {
			out = append(out, l)
		}
	}
	return out
}
func LimitNames(limits []Limit) []string {
	out := make([]string, 0, len(limits))
	for _, l := range limits {
		out = append(out, l.Name)
	}
	return out
}
func TotalBounds(limits []Limit) (float64, float64) {
	var lo, hi float64
	for _, l := range limits {
		lo += l.Lower
		hi += l.Upper
	}
	return lo, hi
}
func ValidLimits(limits []Limit) error {
	for _, l := range limits {
		if err := l.Validate(); err != nil {
			return err
		}
	}
	return nil
}
func CapacityAfter(items []ScheduleItem, remove string, cap float64) float64 {
	return cap - SumPower(RemoveDevice(items, remove))
}
func FitsPolicy(p Policy, items []ScheduleItem) bool {
	return p.Validate() == nil && FitsCapacity(items, p.MaxPowerW)
}
func ApplyMode(p Policy, mode Mode) Policy { p.Mode = mode; return p }
func ModeAllows(p Policy, v float64) bool {
	switch p.Mode {
	case ModeSavings:
		return v <= p.MaxPowerW*0.8
	case ModeComfort:
		return v <= p.MaxPowerW*1.1
	default:
		return v <= p.MaxPowerW
	}
}
func RejectIfOver(p Policy, items []ScheduleItem) error {
	if !FitsPolicy(p, items) {
		return errors.New("policy capacity exceeded")
	}
	return nil
}
func Prioritize(items []ScheduleItem) []ScheduleItem { return StableOrder(items) }
func CopyPolicy(p Policy) Policy                     { return p }
