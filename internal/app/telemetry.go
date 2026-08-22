package app

import (
	"context"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"time"
)

func (s *DeviceService) PowerSummary(ctx context.Context, id string, since, until time.Time) (float64, error) {
	w, err := s.Window(ctx, id, since, until)
	if err != nil {
		return 0, err
	}
	return w.AveragePower(), nil
}
func Latest(samples []device.Reading) (device.Reading, bool) {
	if len(samples) == 0 {
		return device.Reading{}, false
	}
	return samples[len(samples)-1], true
}
