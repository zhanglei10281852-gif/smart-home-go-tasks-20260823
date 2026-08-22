package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/audit"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/store"
	"time"
)

type DeviceService struct {
	r         *Registry
	transport device.Transport
}

func NewDeviceService(r *Registry) *DeviceService {
	return &DeviceService{r: r, transport: device.Simulator{}}
}
func (s *DeviceService) Pair(ctx context.Context, d device.Device, actor, requestID string) error {
	if d.ID == "" {
		d.ID = uuid.NewString()
	}
	d.Status = device.StatusPaired
	d.Version = 1
	d.CreatedAt = s.r.Clock.Now()
	d.UpdatedAt = d.CreatedAt
	return s.r.Store.WithTx(ctx, func(tx store.Store) error {
		if err := tx.CreateDevice(ctx, d); err != nil {
			return err
		}
		return tx.AppendAudit(ctx, audit.Event{ID: uuid.NewString(), RequestID: requestID, ActorID: actor, HomeID: d.HomeID, ObjectType: "device", ObjectID: d.ID, Action: "pair", Result: audit.ResultSuccess, CreatedAt: s.r.Clock.Now()})
	})
}
func (s *DeviceService) SetStatus(ctx context.Context, id string, next device.Status, expected int64, actor, requestID string) error {
	d, err := s.r.Store.Device(ctx, id)
	if err != nil {
		return err
	}
	if err = d.ApplyTransition(next, s.r.Clock.Now()); err != nil {
		return platform.E(platform.CodeConflict, "device transition rejected", err)
	}
	if err := s.r.Store.UpdateDevice(ctx, d, expected); err != nil {
		return platform.E(platform.CodeConflict, "device changed concurrently", err)
	}
	return s.r.Store.AppendAudit(ctx, audit.Event{ID: uuid.NewString(), RequestID: requestID, ActorID: actor, HomeID: d.HomeID, ObjectType: "device", ObjectID: d.ID, Action: "status", Result: audit.ResultSuccess, CreatedAt: s.r.Clock.Now()})
}
func (s *DeviceService) Command(ctx context.Context, id, action, key, actor, requestID string) (device.Result, error) {
	d, err := s.r.Store.Device(ctx, id)
	if err != nil {
		return device.Result{}, err
	}
	if !d.CanCommand() {
		return device.Result{}, errors.New("device disabled")
	}
	result, err := s.transport.Send(ctx, device.Command{ID: uuid.NewString(), DeviceID: id, Action: action, IdempotencyKey: key})
	if err != nil {
		return device.Result{}, fmt.Errorf("send command: %w", err)
	}
	auditResult := audit.ResultSuccess
	if !result.Accepted {
		auditResult = audit.ResultFailure
	}
	_ = s.r.Store.AppendAudit(ctx, audit.Event{ID: uuid.NewString(), RequestID: requestID, ActorID: actor, HomeID: d.HomeID, ObjectType: "device", ObjectID: id, Action: action, Result: auditResult, CreatedAt: s.r.Clock.Now()})
	return result, nil
}
func (s *DeviceService) Ingest(ctx context.Context, r device.Reading) error {
	if r.RecordedAt.IsZero() {
		r.RecordedAt = s.r.Clock.Now()
	}
	if r.Sequence <= 0 {
		return errors.New("sequence required")
	}
	return s.r.Store.RecordReading(ctx, r)
}
func (s *DeviceService) Window(ctx context.Context, id string, since, until time.Time) (device.TelemetryWindow, error) {
	w := device.TelemetryWindow{Since: since, Until: until}
	if err := w.Validate(); err != nil {
		return w, err
	}
	x, err := s.r.Store.Readings(ctx, id, since, until)
	w.Samples = x
	return w, err
}
