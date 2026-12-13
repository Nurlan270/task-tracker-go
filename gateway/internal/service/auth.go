package service

import (
	"context"

	"github.com/Nurlan270/task-tracker-go/gateway/internal/dto/request"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/dto/response"
	grpcadapter "github.com/Nurlan270/task-tracker-go/gateway/internal/transport/grpc/adapter"

	userV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/user/v1"
)

type AuthService struct {
	client userV1.AuthServiceClient
}

func NewAuthService(client userV1.AuthServiceClient) *AuthService {
	return &AuthService{
		client: client,
	}
}

func (s *AuthService) Register(ctx context.Context, req *request.Register) (response.Register, error) {
	resp, err := s.client.Register(ctx, &userV1.RegisterRequest{
		Name:                 req.Name,
		Email:                req.Email,
		Password:             req.Password,
		PasswordConfirmation: req.PasswordConfirmation,
	})
	if err != nil {
		return response.Register{}, grpcadapter.FromGRPC(err)
	}

	return response.Register{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn.AsDuration(),
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req *request.Login) (response.Login, error) {
	resp, err := s.client.Login(ctx, &userV1.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return response.Login{}, grpcadapter.FromGRPC(err)
	}

	return response.Login{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn.AsDuration(),
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, req *request.Logout) error {
	_, err := s.client.Logout(ctx, &userV1.LogoutRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		return grpcadapter.FromGRPC(err)
	}

	return nil
}

func (s *AuthService) Refresh(ctx context.Context, req *request.Refresh) (response.Refresh, error) {
	resp, err := s.client.Refresh(ctx, &userV1.RefreshRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		return response.Refresh{}, grpcadapter.FromGRPC(err)
	}

	return response.Refresh{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn.AsDuration(),
	}, nil
}
