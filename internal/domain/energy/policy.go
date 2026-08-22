package energy

import "errors"

type Mode string

const (
	ModeBalanced Mode = "balanced"
	ModeSavings  Mode = "savings"
	ModeComfort  Mode = "comfort"
)

type Policy struct {
	ID, HomeID string
	Mode       Mode
	MaxPowerW  float64
	Version    int64
}

func (p Policy) Validate() error {
	if p.HomeID == "" || p.MaxPowerW <= 0 {
		return errors.New("invalid energy policy")
	}
	if p.Mode != ModeBalanced && p.Mode != ModeSavings && p.Mode != ModeComfort {
		return errors.New("unknown energy mode")
	}
	return nil
}
func (p *Policy) Update(mode Mode, max float64) error {
	p.Mode = mode
	p.MaxPowerW = max
	p.Version++
	return p.Validate()
}
