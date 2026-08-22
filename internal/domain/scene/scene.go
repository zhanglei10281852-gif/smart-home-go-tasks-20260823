package scene

import "errors"

type Status string

const (
	Draft     Status = "draft"
	Ready     Status = "ready"
	Running   Status = "running"
	Completed Status = "completed"
	Failed    Status = "failed"
)

type Scene struct {
	ID, HomeID, Name string
	Status           Status
	Version          int64
}

func (s Scene) Transition(n Status) error {
	if s.Status == Draft && n == Ready || s.Status == Ready && (n == Running || n == Completed) || s.Status == Running && (n == Completed || n == Failed) {
		return nil
	}
	return errors.New("invalid scene transition")
}
