package app

import (
	"context"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"sort"
	"strings"
	"time"
)

type UsageRow struct {
	DeviceID                string
	Samples                 int
	AveragePower, PeakPower float64
	LastSeen                time.Time
}
type UsageReport struct {
	HomeID       string
	From, To     time.Time
	Rows         []UsageRow
	TotalSamples int
	TotalAverage float64
}

func (r *Registry) BuildUsageReport(ctx context.Context, home string, from, to time.Time) (UsageReport, error) {
	out := UsageReport{HomeID: home, From: from, To: to}
	ds, err := r.Store.ListDevices(ctx, home)
	if err != nil {
		return out, err
	}
	var sums float64
	for _, d := range ds {
		samples, err := r.Store.Readings(ctx, d.ID, from, to)
		if err != nil {
			return out, err
		}
		if len(samples) == 0 { continue }
		row := UsageRow{DeviceID: d.ID, Samples: len(samples)}
		for _, s := range samples {
			row.AveragePower += s.PowerW
			if s.PowerW > row.PeakPower {
				row.PeakPower = s.PowerW
			}
			if s.RecordedAt.After(row.LastSeen) {
				row.LastSeen = s.RecordedAt
			}
		}
		if row.Samples > 0 {
			row.AveragePower /= float64(row.Samples)
		}
		sums += row.AveragePower
		out.TotalSamples += row.Samples
		out.Rows = append(out.Rows, row)
	}
	if len(out.Rows) > 0 {
		out.TotalAverage = sums / float64(len(out.Rows))
	}
	sort.Slice(out.Rows, func(i, j int) bool { return out.Rows[i].DeviceID < out.Rows[j].DeviceID })
	return out, nil
}
func (r UsageReport) Device(id string) (UsageRow, bool) {
	for _, row := range r.Rows {
		if row.DeviceID == id {
			return row, true
		}
	}
	return UsageRow{}, false
}
func (r UsageReport) Above(threshold float64) []UsageRow {
	out := make([]UsageRow, 0)
	for _, row := range r.Rows {
		if row.AveragePower > threshold {
			out = append(out, row)
		}
	}
	return out
}
func (r UsageReport) Peak() float64 {
	var max float64
	for _, row := range r.Rows {
		if row.PeakPower > max {
			max = row.PeakPower
		}
	}
	return max
}
func (r UsageReport) Empty() bool           { return len(r.Rows) == 0 }
func (r UsageReport) Window() time.Duration { return r.To.Sub(r.From) }
func (r UsageReport) Valid() bool           { return r.HomeID != "" && !r.To.Before(r.From) }
func (r UsageReport) Summary() string {
	if r.Empty() {
		return "no device samples"
	}
	return strings.Join([]string{r.HomeID, time.Duration(r.To.Sub(r.From)).String()}, " ")
}
func usageSample(id string, p float64, at time.Time) device.Reading {
	return device.Reading{DeviceID: id, PowerW: p, Sequence: 1, RecordedAt: at}
}
func normalizeReportRows(rows []UsageRow) []UsageRow {
	out := append([]UsageRow(nil), rows...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].AveragePower == out[j].AveragePower {
			return out[i].DeviceID < out[j].DeviceID
		}
		return out[i].AveragePower > out[j].AveragePower
	})
	return out
}
func ReportTotals(rows []UsageRow) (int, float64) {
	var n int
	var avg float64
	for _, r := range rows {
		n += r.Samples
		avg += r.AveragePower
	}
	if len(rows) > 0 {
		avg /= float64(len(rows))
	}
	return n, avg
}
func MergeReports(a, b UsageReport) UsageReport {
	out := a
	out.Rows = append(append([]UsageRow(nil), a.Rows...), b.Rows...)
	out.TotalSamples, out.TotalAverage = ReportTotals(out.Rows)
	return out
}
func FilterReport(r UsageReport, ids map[string]bool) UsageReport {
	out := r
	out.Rows = out.Rows[:0]
	for _, row := range r.Rows {
		if ids[row.DeviceID] {
			out.Rows = append(out.Rows, row)
		}
	}
	out.TotalSamples, out.TotalAverage = ReportTotals(out.Rows)
	return out
}
func HasFreshData(row UsageRow, now time.Time, ttl time.Duration) bool {
	return !row.LastSeen.IsZero() && now.Sub(row.LastSeen) <= ttl
}
