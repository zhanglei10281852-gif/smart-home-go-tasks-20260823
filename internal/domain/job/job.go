package job

import "time"

type Status string

const (
	Pending   Status = "pending"
	Running   Status = "running"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
	Dead      Status = "dead"
)

type Job struct {
	ID, Kind, Payload     string
	Attempts, MaxAttempts int
	NextAttemptAt         time.Time
	Status                Status
	LastError             string
}

func (j *Job) Retry(now time.Time, err error) {
	j.Attempts++
	j.LastError = err.Error()
	if j.Attempts >= j.MaxAttempts {
		j.Status = Dead
		return
	}
	j.Status = Pending
	j.NextAttemptAt = now.Add(time.Duration(j.Attempts) * time.Second)
}
