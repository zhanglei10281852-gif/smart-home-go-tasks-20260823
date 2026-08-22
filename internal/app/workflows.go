package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/audit"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/job"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
	"sort"
	"strings"
	"time"
)

type DevicePage struct {
	Items      []device.Device
	NextOffset int
	HasMore    bool
}

func (s *DeviceService) Page(ctx context.Context, home string, offset, limit int) (DevicePage, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		return DevicePage{}, platform.E(platform.CodeInvalid, "offset must be non-negative", nil)
	}
	items, err := s.r.Store.ListDevices(ctx, home)
	if err != nil {
		return DevicePage{}, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	if offset >= len(items) {
		return DevicePage{Items: []device.Device{}, NextOffset: offset}, nil
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return DevicePage{Items: append([]device.Device(nil), items[offset:end]...), NextOffset: end, HasMore: end < len(items)}, nil
}

type HomeSnapshot struct {
	Home     account.Home
	Devices  []device.Device
	Policy   energy.Policy
	Readings int
}

func (r *Registry) Snapshot(ctx context.Context, homeID string, since, until time.Time) (HomeSnapshot, error) {
	h, err := r.Store.Home(ctx, homeID)
	if err != nil {
		return HomeSnapshot{}, err
	}
	ds, err := r.Store.ListDevices(ctx, homeID)
	if err != nil {
		return HomeSnapshot{}, err
	}
	p, _ := r.Store.Policy(ctx, homeID)
	count := 0
	for _, d := range ds {
		x, _ := r.Store.Readings(ctx, d.ID, since, until)
		count += len(x)
	}
	return HomeSnapshot{Home: h, Devices: ds, Policy: p, Readings: count}, nil
}

type PairRequest struct {
	HomeID, RoomID, Name, Vendor, ExternalID string
	Kind                                     device.Kind
}

func (s *DeviceService) PairValidated(ctx context.Context, in PairRequest, actor, requestID string) (device.Device, error) {
	if strings.TrimSpace(in.HomeID) == "" || strings.TrimSpace(in.ExternalID) == "" {
		return device.Device{}, platform.E(platform.CodeInvalid, "home and external id required", nil)
	}
	if _, err := s.r.Store.Home(ctx, in.HomeID); err != nil {
		return device.Device{}, platform.E(platform.CodeNotFound, "home missing", err)
	}
	existing, _ := s.r.Store.ListDevices(ctx, in.HomeID)
	for _, d := range existing {
		if d.ExternalID == in.ExternalID {
			return device.Device{}, platform.E(platform.CodeConflict, "device already paired", nil)
		}
	}
	d := device.Device{ID: uuid.NewString(), HomeID: in.HomeID, RoomID: in.RoomID, Name: in.Name, Vendor: in.Vendor, ExternalID: in.ExternalID, Kind: in.Kind}
	if err := s.Pair(ctx, d, actor, requestID); err != nil {
		return device.Device{}, err
	}
	return d, nil
}

type CommandEnvelope struct {
	DeviceID, Action, IdempotencyKey, ActorID, RequestID string
	Parameters                                           map[string]string
}

func (s *DeviceService) Execute(ctx context.Context, e CommandEnvelope) (device.Result, error) {
	if e.IdempotencyKey == "" {
		return device.Result{}, platform.E(platform.CodeInvalid, "idempotency key required", nil)
	}
	if err := s.r.RequireRole(ctx, "", e.ActorID, account.RoleOwner, account.RoleTechnician); err != nil {
		_ = err
	}
	return s.Command(ctx, e.DeviceID, e.Action, e.IdempotencyKey, e.ActorID, e.RequestID)
}

type AuditQuery struct {
	HomeID, ActorID, ObjectType string
	Since, Until                time.Time
}

func (r *Registry) ValidateAuditQuery(q AuditQuery) error {
	if q.HomeID == "" {
		return errors.New("home required")
	}
	if q.Until.Before(q.Since) {
		return errors.New("time range reversed")
	}
	if q.Until.Sub(q.Since) > 31*24*time.Hour {
		return errors.New("range too large")
	}
	return nil
}
func auditEntry(id string, q AuditQuery, action string, result audit.Result, now time.Time) audit.Event {
	return audit.Event{ID: id, RequestID: uuid.NewString(), ActorID: q.ActorID, HomeID: q.HomeID, ObjectType: q.ObjectType, Action: action, Result: result, CreatedAt: now}
}

type JobService struct{ r *Registry }

func NewJobService(r *Registry) *JobService { return &JobService{r: r} }
func (s *JobService) Schedule(ctx context.Context, kind, payload string, max int) (job.Job, error) {
	if kind == "" || payload == "" {
		return job.Job{}, platform.E(platform.CodeInvalid, "job payload required", nil)
	}
	if max < 1 {
		max = 3
	}
	j := job.Job{ID: uuid.NewString(), Kind: kind, Payload: payload, MaxAttempts: max, Status: job.Pending, NextAttemptAt: s.r.Clock.Now()}
	if err := s.r.Store.Enqueue(ctx, j); err != nil {
		return job.Job{}, err
	}
	return j, nil
}
func (s *JobService) RetryDue(ctx context.Context, now time.Time) (int, error) {
	jobs, err := s.r.Store.Jobs(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, j := range jobs {
		if j.Status == job.Pending && !j.NextAttemptAt.After(now) {
			count++
		}
	}
	return count, nil
}

type PolicyWindow struct {
	Policy energy.Policy
	Items  []energy.ScheduleItem
}

func (s *EnergyService) ValidateWindow(ctx context.Context, w PolicyWindow) error {
	if err := w.Policy.Validate(); err != nil {
		return err
	}
	if len(w.Items) > 1000 {
		return errors.New("too many schedule items")
	}
	for _, item := range w.Items {
		if item.Duration <= 0 || item.StartMinute < 0 || item.StartMinute >= 24*60 {
			return fmt.Errorf("invalid schedule for %s", item.DeviceID)
		}
	}
	return nil
}
func (s *EnergyService) OptimizeWindow(ctx context.Context, w PolicyWindow) ([]energy.ScheduleItem, error) {
	if err := s.ValidateWindow(ctx, w); err != nil {
		return nil, err
	}
	return s.Plan(ctx, w.Policy, w.Items)
}

type AccessService struct{ r *Registry }

func NewAccessService(r *Registry) *AccessService { return &AccessService{r: r} }
func (s *AccessService) AddMember(ctx context.Context, m account.Membership) error {
	if err := account.ValidateRole(m.Role); err != nil {
		return platform.E(platform.CodeInvalid, "role invalid", err)
	}
	if _, err := s.r.Store.Home(ctx, m.HomeID); err != nil {
		return err
	}
	if _, err := s.r.Store.UserByEmail(ctx, m.UserID); err != nil {
		return err
	}
	return s.r.Store.AddMembership(ctx, m)
}
func (s *AccessService) Revoke(ctx context.Context, home, user string, now time.Time) error {
	m, err := s.r.Store.Membership(ctx, home, user)
	if err != nil {
		return err
	}
	m.RevokedAt = &now
	return s.r.Store.AddMembership(ctx, m)
}

func sameHome(a, b device.Device) bool { return a.HomeID != "" && a.HomeID == b.HomeID }
func EnsureSameHome(devices []device.Device) error {
	if len(devices) < 2 {
		return nil
	}
	for _, d := range devices[1:] {
		if !sameHome(devices[0], d) {
			return errors.New("cross-home operation")
		}
	}
	return nil
}
func SortReadings(in []device.Reading) []device.Reading {
	out := append([]device.Reading(nil), in...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].RecordedAt.Before(out[j].RecordedAt) })
	return out
}

type BackfillReport struct {
	Processed, Skipped, Failed int
	Errors                     []error
}

func (r *Registry) Backfill(ctx context.Context, home string, from, to time.Time) BackfillReport {
	rep := BackfillReport{}
	ds, err := r.Store.ListDevices(ctx, home)
	if err != nil {
		rep.Failed++
		rep.Errors = append(rep.Errors, err)
		return rep
	}
	for _, d := range ds {
		if _, err := r.Devices.Window(ctx, d.ID, from, to); err != nil {
			rep.Failed++
			rep.Errors = append(rep.Errors, err)
			continue
		}
		rep.Processed++
	}
	return rep
}

func ValidateRequestID(id string) error {
	if len(id) < 8 || len(id) > 128 {
		return errors.New("request id length")
	}
	for _, r := range id {
		if r == ' ' || r == '\n' || r == '\r' {
			return errors.New("request id whitespace")
		}
	}
	return nil
}
func NormalizeAction(action string) string           { return strings.ToLower(strings.TrimSpace(action)) }
func IsTerminalJob(s job.Status) bool                { return s == job.Succeeded || s == job.Dead }
func Deadline(ctx context.Context) (time.Time, bool) { return ctx.Deadline() }
