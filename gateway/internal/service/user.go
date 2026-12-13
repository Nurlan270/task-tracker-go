package service

import (
	"context"

	"github.com/Nurlan270/task-tracker-go/gateway/internal/dto/request"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/dto/response"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/entity"
	grpcadapter "github.com/Nurlan270/task-tracker-go/gateway/internal/transport/grpc/adapter"

	userV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/user/v1"
)

type UserService struct {
	client userV1.UserServiceClient
}

func NewUserService(client userV1.UserServiceClient) *UserService {
	return &UserService{
		client: client,
	}
}

func (s *UserService) GetUser(ctx context.Context, req *request.GetUser) (response.GetUser, error) {
	resp, err := s.client.GetUser(ctx, &userV1.GetUserRequest{
		AccessToken: req.AccessToken,
	})
	if err != nil {
		return response.GetUser{}, grpcadapter.FromGRPC(err)
	}

	return response.GetUser{
		User: &entity.User{
			ID:    resp.User.Id,
			Name:  resp.User.Name,
			Email: resp.User.Email,
		},
	}, nil
}
