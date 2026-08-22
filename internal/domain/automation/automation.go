package automation

import "errors"

type Status string

const (
	Draft    Status = "draft"
	Enabled  Status = "enabled"
	Paused   Status = "paused"
	Archived Status = "archived"
)

type Automation struct {
	ID, HomeID, Name, TriggerType, ActionType string
	Status                                    Status
	Version                                   int64
}

func (a Automation) Transition(next Status) error {
	if a.Status == Draft && next == Enabled || a.Status == Enabled && next == Paused || a.Status == Paused && next == Enabled || next == Archived && a.Status != Archived {
		return nil
	}
	return errors.New("invalid automation transition")
}
func (a *Automation) Apply(next Status) error {
	if err := a.Transition(next); err != nil {
		return err
	}
	a.Status = next
	a.Version++
	return nil
}
