package app

import (
	"context"
	"github.com/google/uuid"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/audit"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/store"
)

type EnergyService struct {
	r         *Registry
	optimizer energy.Optimizer
}

func NewEnergyService(r *Registry) *EnergyService {
	return &EnergyService{r: r, optimizer: energy.GreedyOptimizer{}}
}
func (s *EnergyService) PutPolicy(ctx context.Context, p energy.Policy, expected int64, actor, requestID string) error {
	if err := p.Validate(); err != nil {
		return platform.E(platform.CodeInvalid, "policy invalid", err)
	}
	_, err := s.r.Store.Policy(ctx, p.HomeID)
	if err == nil {
		err = s.r.Store.UpdatePolicy(ctx, p, expected)
	} else if err == store.ErrNotFound {
		p.Version = 1
		err = s.r.Store.CreatePolicy(ctx, p)
	}
	if err != nil {
		return err
	}
	return s.r.Store.AppendAudit(ctx, audit.Event{ID: uuid.NewString(), RequestID: requestID, ActorID: actor, HomeID: p.HomeID, ObjectType: "energy_policy", ObjectID: p.ID, Action: "update", Result: audit.ResultSuccess, CreatedAt: s.r.Clock.Now()})
}
func (s *EnergyService) Plan(ctx context.Context, p energy.Policy, items []energy.ScheduleItem) ([]energy.ScheduleItem, error) {
	return s.optimizer.Plan(ctx, p, items)
}
