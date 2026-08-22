package app

import (
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/store"
	"log/slog"
)

type Registry struct {
	Store   store.Store
	Clock   platform.Clock
	Logger  *slog.Logger
	Auth    *AuthService
	Devices *DeviceService
	Energy  *EnergyService
	Homes   *HomeService
	Alerts  *AlertService
	Scenes  *SceneService
}

func NewRegistry(logger *slog.Logger) *Registry {
	s := store.NewMemory()
	r := &Registry{Store: s, Clock: platform.RealClock{}, Logger: logger}
	r.Auth = NewAuthService(r)
	r.Devices = NewDeviceService(r)
	r.Energy = NewEnergyService(r)
	r.Homes = NewHomeService(r)
	r.Alerts = NewAlertService(r)
	r.Scenes = NewSceneService(r)
	return r
}
