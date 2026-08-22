package app

import (
	"context"
	"github.com/google/uuid"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/alert"
	"time"
)

type AlertService struct{ r *Registry }

func NewAlertService(r *Registry) *AlertService { return &AlertService{r: r} }
func (s *AlertService) Raise(_ context.Context, home, device, msg string, sev alert.Severity) alert.Alert {
	return alert.Alert{ID: uuid.NewString(), HomeID: home, DeviceID: device, Message: msg, Severity: sev, CreatedAt: s.r.Clock.Now()}
}
func (s *AlertService) Expired(a alert.Alert, now time.Time) bool {
	return now.Sub(a.CreatedAt) > 30*24*time.Hour
}
