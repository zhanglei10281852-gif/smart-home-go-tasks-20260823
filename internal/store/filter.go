package store

import "strings"

type DeviceFilter struct{ Status, Kind, Query string }

func (f DeviceFilter) Match(status, kind, name string) bool {
	return (f.Status == "" || f.Status == status) && (f.Kind == "" || f.Kind == kind) && (f.Query == "" || strings.Contains(strings.ToLower(name), strings.ToLower(f.Query)))
}
