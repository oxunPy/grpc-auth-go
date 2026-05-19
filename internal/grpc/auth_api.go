package grpc

import (
	"context"
	"errors"
	"fmt"
	"grpc-auth-go/internal/common"
	"grpc-auth-go/internal/services"
	v1 "grpc-auth-go/protos/gen/sso/protobuf"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServerApi struct {
	v1.UnimplementedAuthServer
	auth *services.AuthService
}

func Register(s *GrpcServer, auth *services.AuthService) {
	v1.RegisterAuthServer(s.server, &AuthServerApi{
		auth: auth,
	})
}

func (s *AuthServerApi) Login(ctx context.Context, req *v1.LoginRequest) (*v1.LoginResponse, error) {
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	if req.AppId == 0 {
		return nil, status.Error(codes.InvalidArgument, "appid is required")
	}

	token, err := s.auth.Login(ctx, req.Email, req.Password, int(req.AppId))
	if err != nil {
		if errors.Is(err, common.ErrInvalidCredentials) {
			return nil, status.Error(codes.InvalidArgument, "invalid email or password")
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &v1.LoginResponse{
		Token: token,
	}, nil
}

func (s *AuthServerApi) Register(ctx context.Context, req *v1.RegisterRequest) (*v1.RegisterResponse, error) {
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	uid, err := s.auth.RegisterNewUser(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, common.ErrUserExists) {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &v1.RegisterResponse{
		UserId: uid,
	}, nil
}

func (s *AuthServerApi) IsAdmin(ctx context.Context, req *v1.IsAdminRequest) (*v1.IsAdminResponse, error) {
	if req.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "userid is required")
	}

	isadmin, err := s.auth.IsAdmin(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("db.err.isadmin: %s", err.Error()))
	}

	return &v1.IsAdminResponse{
		IsAdmin: isadmin,
	}, nil
}

func (s *AuthServerApi) Logout(ctx context.Context, req *v1.LogoutRequest) (*v1.LogoutResponse, error) {
	if req.Token == "" {
		return nil, status.Error(codes.InvalidArgument, "token is required")
	}

	succ, err := s.auth.Logout(ctx, req.Token)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("db.err.logout: %s", err.Error()))
	}

	return &v1.LogoutResponse{
		Success: succ,
	}, nil
}
