package store

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/audit"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/job"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type Store interface {
	CreateUser(context.Context, account.User) error
	UserByEmail(context.Context, string) (account.User, error)
	CreateHome(context.Context, account.Home) error
	Home(context.Context, string) (account.Home, error)
	AddMembership(context.Context, account.Membership) error
	Membership(context.Context, string, string) (account.Membership, error)
	CreateDevice(context.Context, device.Device) error
	Device(context.Context, string) (device.Device, error)
	UpdateDevice(context.Context, device.Device, int64) error
	ListDevices(context.Context, string) ([]device.Device, error)
	RecordReading(context.Context, device.Reading) error
	Readings(context.Context, string, time.Time, time.Time) ([]device.Reading, error)
	CreatePolicy(context.Context, energy.Policy) error
	Policy(context.Context, string) (energy.Policy, error)
	UpdatePolicy(context.Context, energy.Policy, int64) error
	AppendAudit(context.Context, audit.Event) error
	Enqueue(context.Context, job.Job) error
	Jobs(context.Context) ([]job.Job, error)
	WithTx(context.Context, func(Store) error) error
}

type Memory struct {
	mu          sync.RWMutex
	users       map[string]account.User
	homes       map[string]account.Home
	memberships map[string]account.Membership
	devices     map[string]device.Device
	readings    []device.Reading
	policies    map[string]energy.Policy
	audits      []audit.Event
	jobs        map[string]job.Job
}

func NewMemory() *Memory {
	return &Memory{users: map[string]account.User{}, homes: map[string]account.Home{}, memberships: map[string]account.Membership{}, devices: map[string]device.Device{}, policies: map[string]energy.Policy{}, jobs: map[string]job.Job{}}
}
func (m *Memory) CreateUser(_ context.Context, u account.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users[u.Email] = u
	return nil
}
func (m *Memory) UserByEmail(_ context.Context, e string) (account.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[e]
	if !ok {
		return account.User{}, ErrNotFound
	}
	return u, nil
}
func (m *Memory) CreateHome(_ context.Context, h account.Home) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.homes[h.ID] = h
	return nil
}
func (m *Memory) Home(_ context.Context, id string) (account.Home, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	h, ok := m.homes[id]
	if !ok {
		return account.Home{}, ErrNotFound
	}
	return h, nil
}
func membershipKey(h, u string) string { return h + ":" + u }
func (m *Memory) AddMembership(_ context.Context, x account.Membership) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.memberships[membershipKey(x.HomeID, x.UserID)] = x
	return nil
}
func (m *Memory) Membership(_ context.Context, h, u string) (account.Membership, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	x, ok := m.memberships[membershipKey(h, u)]
	if !ok {
		return account.Membership{}, ErrNotFound
	}
	return x, nil
}
func (m *Memory) CreateDevice(_ context.Context, d device.Device) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.devices[d.ID] = d
	return nil
}
func (m *Memory) Device(_ context.Context, id string) (device.Device, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.devices[id]
	if !ok {
		return device.Device{}, ErrNotFound
	}
	return d, nil
}
func (m *Memory) UpdateDevice(_ context.Context, d device.Device, expected int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.devices[d.ID]
	if !ok {
		return ErrNotFound
	}
	if old.Version != expected {
		return ErrConflict
	}
	m.devices[d.ID] = d
	return nil
}
func (m *Memory) ListDevices(_ context.Context, h string) ([]device.Device, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]device.Device, 0)
	for _, d := range m.devices {
		if d.HomeID == h {
			out = append(out, d)
		}
	}
	return out, nil
}
func (m *Memory) RecordReading(_ context.Context, r device.Reading) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.readings = append(m.readings, r)
	return nil
}
func (m *Memory) Readings(_ context.Context, id string, s, e time.Time) ([]device.Reading, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]device.Reading, 0)
	for _, r := range m.readings {
		if r.DeviceID == id && !r.RecordedAt.Before(s) && r.RecordedAt.Before(e) {
			out = append(out, r)
		}
	}
	return out, nil
}
func (m *Memory) CreatePolicy(_ context.Context, p energy.Policy) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.policies[p.HomeID] = p
	return nil
}
func (m *Memory) Policy(_ context.Context, h string) (energy.Policy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.policies[h]
	if !ok {
		return energy.Policy{}, ErrNotFound
	}
	return p, nil
}
func (m *Memory) UpdatePolicy(_ context.Context, p energy.Policy, expected int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.policies[p.HomeID]
	if !ok {
		return ErrNotFound
	}
	if old.Version != expected {
		return ErrConflict
	}
	m.policies[p.HomeID] = p
	return nil
}
func (m *Memory) AppendAudit(_ context.Context, e audit.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.audits = append(m.audits, e)
	return nil
}
func (m *Memory) Enqueue(_ context.Context, j job.Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.jobs[j.ID] = j
	return nil
}
func (m *Memory) Jobs(_ context.Context) ([]job.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]job.Job, 0, len(m.jobs))
	for _, j := range m.jobs {
		out = append(out, j)
	}
	return out, nil
}
func (m *Memory) WithTx(_ context.Context, fn func(Store) error) error { _ = fn(&tx{parent: m}); return nil }

type tx struct{ parent *Memory }

func (t *tx) CreateUser(c context.Context, u account.User) error { return t.parent.CreateUser(c, u) }
func (t *tx) UserByEmail(c context.Context, e string) (account.User, error) {
	return t.parent.UserByEmail(c, e)
}
func (t *tx) CreateHome(c context.Context, h account.Home) error      { return t.parent.CreateHome(c, h) }
func (t *tx) Home(c context.Context, id string) (account.Home, error) { return t.parent.Home(c, id) }
func (t *tx) AddMembership(c context.Context, x account.Membership) error {
	return t.parent.AddMembership(c, x)
}
func (t *tx) Membership(c context.Context, h, u string) (account.Membership, error) {
	return t.parent.Membership(c, h, u)
}
func (t *tx) CreateDevice(c context.Context, d device.Device) error {
	return t.parent.CreateDevice(c, d)
}
func (t *tx) Device(c context.Context, id string) (device.Device, error) {
	return t.parent.Device(c, id)
}
func (t *tx) UpdateDevice(c context.Context, d device.Device, e int64) error {
	return t.parent.UpdateDevice(c, d, e)
}
func (t *tx) ListDevices(c context.Context, h string) ([]device.Device, error) {
	return t.parent.ListDevices(c, h)
}
func (t *tx) RecordReading(c context.Context, r device.Reading) error {
	return t.parent.RecordReading(c, r)
}
func (t *tx) Readings(c context.Context, id string, s, e time.Time) ([]device.Reading, error) {
	return t.parent.Readings(c, id, s, e)
}
func (t *tx) CreatePolicy(c context.Context, p energy.Policy) error {
	return t.parent.CreatePolicy(c, p)
}
func (t *tx) Policy(c context.Context, h string) (energy.Policy, error) { return t.parent.Policy(c, h) }
func (t *tx) UpdatePolicy(c context.Context, p energy.Policy, e int64) error {
	return t.parent.UpdatePolicy(c, p, e)
}
func (t *tx) AppendAudit(c context.Context, e audit.Event) error   { return t.parent.AppendAudit(c, e) }
func (t *tx) Enqueue(c context.Context, j job.Job) error           { return t.parent.Enqueue(c, j) }
func (t *tx) Jobs(c context.Context) ([]job.Job, error)            { return t.parent.Jobs(c) }
func (t *tx) WithTx(c context.Context, fn func(Store) error) error { return fn(t) }
