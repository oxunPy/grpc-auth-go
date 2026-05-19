package services

import (
	"context"
	"errors"
	"fmt"
	"grpc-auth-go/internal/common"
	"grpc-auth-go/internal/lib/jwt"
	"grpc-auth-go/internal/repos"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repos.UserRepo
	appRepo  *repos.AppRepo
}

func NewAuthService(
	userRepo *repos.UserRepo,
	appRepo *repos.AppRepo,
) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		appRepo:  appRepo,
	}
}

func (s *AuthService) Login(ctx context.Context, email string, password string, appID int) (string, error) {
	user, err := s.userRepo.GetUser(ctx, email)
	if err != nil {
		if errors.Is(err, common.ErrUserNotFound) {
			slog.Error("user not found")
			return "", fmt.Errorf("auth.login: %w", err)
		}
		slog.Error("failed to get user")
		return "", fmt.Errorf("auth.login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(user.PassHash, []byte(password)); err != nil {
		slog.Error("invalid crendentials")
		return "", fmt.Errorf("auth.login: %w", common.ErrInvalidCredentials)
	}

	app, err := s.appRepo.GetApp(ctx, appID)
	if err != nil {
		slog.Error("failed to get app")
		return "", fmt.Errorf("auth.login: %w", err)
	}

	slog.Info("user logged successfully")
	token, err := jwt.NewToken(*user, *app)
	if err != nil {
		slog.Error("failed to generate token")
		return "", fmt.Errorf("auth.login: %w", err)
	}
	return token, nil
}

func (s *AuthService) RegisterNewUser(ctx context.Context, email string, password string) (int64, error) {
	slog.Info("register user")
	passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("failed to generate password hash")
		return 0, fmt.Errorf("register.user: %w", err)
	}

	id, err := s.userRepo.SaveUser(ctx, email, passHash)
	if err != nil {
		slog.Error("failed to save user")
		return 0, fmt.Errorf("register.user: %w", err)
	}

	return id, nil
}

func (s *AuthService) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	slog.Info("checking user is admin")
	isadmin, err := s.userRepo.IsAdmin(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("err.user.isadmin: %w", err)
	}

	return isadmin, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) (bool, error) {
	return true, nil
}
