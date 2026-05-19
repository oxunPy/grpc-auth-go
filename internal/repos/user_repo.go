package repos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"grpc-auth-go/internal/common"
	"grpc-auth-go/internal/models"

	"github.com/mattn/go-sqlite3"
)

type UserRepo struct {
	*common.SqliteRepo
}

func NewUserRepo(repo *common.SqliteRepo) *UserRepo {
	return &UserRepo{repo}
}

func (repo *UserRepo) SaveUser(ctx context.Context, email string, passHash []byte) (int64, error) {
	var query = `
		INSERT INTO users(email, pass_hash)
		VALUES(?, ?)
	`
	resp, err := repo.Exec(ctx, query, email, passHash)
	if err != nil {
		if sqliteErr, ok := errors.AsType[sqlite3.Error](err); ok && errors.Is(sqliteErr.ExtendedCode, sqlite3.ErrConstraintUnique) {
			return 0, fmt.Errorf("%s: %w", query, common.ErrUserExists)
		}
		return 0, fmt.Errorf("%s: %w", query, err)
	}

	id, err := resp.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", query, err)
	}

	return id, nil
}

func (repo *UserRepo) GetUser(ctx context.Context, email string) (*models.User, error) {
	var query = `
		SELECT id, email, pass_hash
		FROM users 
		WHERE email = ?
	`

	row, err := repo.QueryRow(ctx, query, email)
	if err != nil {
		return nil, fmt.Errorf("err.get.user: %w", err)
	}

	var user models.User
	if err := row.Scan(&user.ID, &user.Email, &user.PassHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, common.ErrUserNotFound
		}
		return nil, fmt.Errorf("err.get.user: %w", err)
	}

	return &user, nil
}

func (repo *UserRepo) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	var query = `
		SELECT is_admin
		FROM users
		WHERE id = ?
	`
	row, err := repo.QueryRow(ctx, query, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, common.ErrUserNotFound
		}
		return false, fmt.Errorf("err.isadmin.user: %w", err)
	}
	var isAdmin bool
	if err := row.Scan(&isAdmin); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, common.ErrUserNotFound
		}
		return false, fmt.Errorf("err.isadmin.user: %w", err)
	}

	return isAdmin, nil
}
