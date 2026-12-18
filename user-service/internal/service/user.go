package service

import (
	"context"
	"errors"

	"github.com/Nurlan270/task-tracker-go/common/logger"
	"github.com/Nurlan270/task-tracker-go/common/validator"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	errs "github.com/Nurlan270/task-tracker-go/user-service/internal/errors"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/grpc/dto/request"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/grpc/dto/response"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/grpc/message"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/jwt"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/models"

	userV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/user/v1"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) (uint, error)
	FindByEmail(ctx context.Context, email string) (models.User, error)
	ListAllUsers(ctx context.Context) ([]models.User, error)
}

type UserService struct {
	userV1.UnimplementedUserServiceServer

	validator    *validator.Validate
	tokenManager *jwt.TokenManager
	userRepo     UserRepository
}

func NewUserService(
	validator *validator.Validate,
	tokenManager *jwt.TokenManager,
	userRepo UserRepository,
) *UserService {
	return &UserService{
		validator:    validator,
		tokenManager: tokenManager,
		userRepo:     userRepo,
	}
}

func (s *UserService) GetUser(
	ctx context.Context,
	req *userV1.GetUserRequest,
) (*userV1.GetUserResponse, error) {
	log := logger.Get().SetOp("service.user.GetUser")

	body := &request.GetUser{
		AccessToken: req.GetAccessToken(),
	}

	//	Validate request body
	if err := s.validator.Struct(body); err != nil {
		var validationErr *validator.ErrValidation

		if !errors.As(err, &validationErr) {
			log.Error("internal validation error", zap.Error(err))

			return nil, status.Error(codes.Internal, message.ErrInternal)
		}

		return nil, response.ToGRPCValidationErr(err)
	}

	//	Parse token
	claims, err := s.tokenManager.Parse(body.AccessToken)
	if err != nil {
		if errors.Is(err, errs.ErrInternal) {
			log.Error("failed to parse token", zap.Error(err))

			return nil, status.Error(codes.Internal, message.ErrInternal)
		}

		return nil, status.Error(codes.Unauthenticated, message.ErrTokenInvalid)
	}

	return &userV1.GetUserResponse{
		User: &userV1.User{
			Id:    uint64(claims["user_id"].(float64)),
			Name:  claims["name"].(string),
			Email: claims["email"].(string),
		},
	}, nil
}

func (s *UserService) GetAllUsers(
	ctx context.Context,
	_ *emptypb.Empty,
) (*userV1.GetAllUsersResponse, error) {
	log := logger.Get().SetOp("service.user.GetAllUsers")

	//	Get a list of users
	users, err := s.userRepo.ListAllUsers(ctx)
	if err != nil {
		log.Error("failed to get list of user ids", zap.Error(err))

		return nil, status.Error(codes.Internal, message.ErrInternal)
	}

	ptUsers := make([]*userV1.User, 0, len(users))

	//	Convert into gRPC Users slice
	for _, user := range users {
		ptUsers = append(ptUsers, &userV1.User{
			Id:    uint64(user.ID),
			Name:  user.Name,
			Email: user.Email,
		})
	}

	return &userV1.GetAllUsersResponse{
		Users: ptUsers,
	}, nil
}
