package app

import (
	"context"
	"github.com/google/uuid"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
)

type HomeService struct{ r *Registry }

func NewHomeService(r *Registry) *HomeService { return &HomeService{r: r} }
func (s *HomeService) Create(ctx context.Context, ownerID, name, tz string) (account.Home, error) {
	if name == "" {
		return account.Home{}, platform.E(platform.CodeInvalid, "name required", nil)
	}
	h := account.Home{ID: randomID(), OwnerID: ownerID, Name: name, TimeZone: tz, Version: 1, CreatedAt: s.r.Clock.Now()}
	err := s.r.Store.CreateHome(ctx, h)
	return h, err
}
func randomID() string { return uuid.NewString() }
