package audit

import "time"

type Result string

const (
	ResultSuccess Result = "success"
	ResultFailure Result = "failure"
)

type Event struct {
	ID, RequestID, ActorID, HomeID, ObjectType, ObjectID, Action string
	Result                                                       Result
	Detail                                                       string
	CreatedAt                                                    time.Time
}
