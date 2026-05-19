package repos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"grpc-auth-go/internal/common"
	"grpc-auth-go/internal/models"
)

type AppRepo struct {
	*common.SqliteRepo
}

func NewAppRepo(repo *common.SqliteRepo) *AppRepo {
	return &AppRepo{repo}
}

func (repo *AppRepo) GetApp(ctx context.Context, appID int) (*models.App, error) {
	var query = `
		SELECT id, name, secret
		FROM app 
		WHERE id = ?
	`

	row, err := repo.QueryRow(ctx, query, appID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, common.ErrAppNotFound
		}

		return nil, fmt.Errorf("err.get.app: %w", err)
	}

	var app models.App
	if err := row.Scan(&app.ID, &app.Name, &app.Secret); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, common.ErrAppNotFound
		}
		return nil, fmt.Errorf("err.get.app: %w", err)
	}

	return &app, nil
}
