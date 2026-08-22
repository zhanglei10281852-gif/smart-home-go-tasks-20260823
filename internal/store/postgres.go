package store

import "context"

type SQLExecutor interface {
	ExecContext(context.Context, string, ...any) (any, error)
	QueryContext(context.Context, string, ...any) (any, error)
}
type Postgres struct{ DSN string }

func NewPostgres(dsn string) *Postgres { return &Postgres{DSN: dsn} }
func (p *Postgres) Migrations() string { return MigrationSQL }
