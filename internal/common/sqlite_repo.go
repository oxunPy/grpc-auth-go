package common

import (
	"context"
	"database/sql"
)

type SqliteRepo struct {
	Exec     func(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRow func(ctx context.Context, query string, args ...any) (*sql.Row, error)
}
