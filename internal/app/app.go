package app

import (
	"context"
	"database/sql"
	"fmt"
	"grpc-auth-go/internal/common"
	"grpc-auth-go/internal/grpc"
	"grpc-auth-go/internal/repos"
	"grpc-auth-go/internal/services"
	"grpc-auth-go/internal/storage"
)

type App struct {
	storage   *storage.SqliteStorage
	server    *grpc.GrpcServer
	container *AppContainer
}

type AppContainer struct {
	// repos
	appRepo  *repos.AppRepo
	userRepo *repos.UserRepo
	// services
	authService *services.AuthService
}

func newCt(st *storage.SqliteStorage) *AppContainer {
	repo := &common.SqliteRepo{
		Exec: func(ctx context.Context, query string, args ...any) (sql.Result, error) {
			stmt, err := st.Pool.Prepare(query)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", query, err)
			}

			return stmt.ExecContext(ctx, args...)
		},

		QueryRow: func(ctx context.Context, query string, args ...any) (*sql.Row, error) {
			stmt, err := st.Pool.Prepare(query)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", query, err)
			}

			row := stmt.QueryRowContext(ctx, args...)
			if row.Err() != nil {
				return nil, row.Err()
			}

			return row, nil
		},
	}

	// repos
	userRepo := repos.NewUserRepo(repo)
	appRepo := repos.NewAppRepo(repo)

	// services
	authService := services.NewAuthService(userRepo, appRepo)

	return &AppContainer{
		userRepo:    userRepo,
		appRepo:     appRepo,
		authService: authService,
	}
}

func New(port int, storagePath string) *App {
	st, err := storage.NewStorage(storagePath)
	if err != nil {
		fmt.Printf("storage.new.err: %s", err.Error())
		return nil
	}

	ct := newCt(st)
	server := grpc.NewServer(port)
	grpc.Register(server, ct.authService)

	return &App{
		storage:   st,
		container: ct,
		server:    server,
	}
}

func (a *App) Run() error {
	return a.server.Run()
}

func (a *App) Stop() error {
	a.server.Stop()
	return a.storage.Close()
}
