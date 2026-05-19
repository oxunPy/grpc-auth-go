package storage

import (
	"database/sql"
	"fmt"
)

type SqliteStorage struct {
	Pool *sql.DB
}

func NewStorage(path string) (*SqliteStorage, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("storage.sqlite.new: %w", err)
	}

	return &SqliteStorage{db}, nil
}

func (s *SqliteStorage) Close() error {
	return s.Pool.Close()
}
