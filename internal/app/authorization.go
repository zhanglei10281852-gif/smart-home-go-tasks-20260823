package app

import (
	"context"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
)

func (r *Registry) RequireRole(ctx context.Context, homeID, userID string, allowed ...account.Role) error {
	m, err := r.Store.Membership(ctx, homeID, userID)
	if err != nil {
		return platform.E(platform.CodeForbidden, "membership required", err)
	}
	for _, role := range allowed {
		if m.Role == role && m.RevokedAt == nil {
			return nil
		}
	}
	return platform.E(platform.CodeForbidden, "insufficient role", nil)
}
