package service

import (
	"context"
	"testing"
	"time"

	"github.com/Nurlan270/task-tracker-go/common/config"
	"github.com/Nurlan270/task-tracker-go/common/hasher"
	"github.com/Nurlan270/task-tracker-go/common/logger"
	"github.com/Nurlan270/task-tracker-go/common/testutils/suite"
	"github.com/Nurlan270/task-tracker-go/common/validator"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"

	appcfg "github.com/Nurlan270/task-tracker-go/user-service/internal/config"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/grpc/message"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/jwt"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/models"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/repository"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/repository/postgres"
	cr "github.com/Nurlan270/task-tracker-go/user-service/internal/validator"

	pg "github.com/Nurlan270/task-tracker-go/common/testutils/database/postgres"
	userV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/user/v1"
	gpv "github.com/go-playground/validator/v10"
	testsuite "github.com/stretchr/testify/suite"
)

type UserServiceTestSuite struct {
	suite.CommonSuite

	userRepo  repository.UserRepository
	tokenRepo repository.TokenRepository
	eventRepo repository.EventRepository

	userSvc *UserService
	authSvc *AuthService

	validator    *validator.Validate
	hasher       hasher.Hasher
	tokenManager *jwt.TokenManager
}

func (s *UserServiceTestSuite) SetupSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	//	Load config
	cfg := config.MustLoadFromPath[appcfg.Config]("../../config/test.yml")

	//	Init noop logger
	logger.InitNoop()

	//	Setup common suite
	s.SetPostgresContainerConfig(&pg.ContainerConfig{
		Name:     cfg.Database.Name,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		Img:      "postgres:18-alpine",
	})

	s.SetMigrationModels([]any{
		&models.User{}, &models.RefreshToken{}, &models.Event{},
	})

	s.SetupCommonSuite(ctx)

	//	Repositories
	s.userRepo = postgres.NewUserRepository(s.DB())
	s.tokenRepo = postgres.NewTokenRepository(s.DB())
	s.eventRepo = postgres.NewEventRepository(s.DB())

	//	Token manager
	s.tokenManager = jwt.NewTokenManager(jwt.Config{
		AccessTTL:  cfg.JWT.AccessTTL,
		RefreshTTL: cfg.JWT.RefreshTTL,
		Secret:     cfg.JWT.Secret,
	})

	//	Hasher
	s.hasher = hasher.NewArgonHasher(nil)

	//	Validator
	valid := validator.New(gpv.WithRequiredStructEnabled())

	valid.RegisterCustomRules(cr.NameCustomRule())
	valid.RegisterCustomMessages(cr.Messages)

	s.validator = valid

	//	Service
	s.userSvc = NewUserService(
		s.validator,
		s.tokenManager,
		s.userRepo,
	)
	s.authSvc = NewAuthService(
		s.validator,
		s.tokenManager,
		s.hasher,
		s.DB(),
		s.userRepo,
		s.tokenRepo,
		s.eventRepo,
	)
}

func (s *UserServiceTestSuite) SetupTest() {
	s.SetupCommonTest()
}

func (s *UserServiceTestSuite) TearDownTest() {
	s.TearDownCommonTest()
}

func (s *UserServiceTestSuite) SetupSubTest() {
	s.SetupCommonTest()
}

func (s *UserServiceTestSuite) TearDownSubTest() {
	s.TearDownCommonTest()
}

func TestUserServiceTestSuite(t *testing.T) {
	testsuite.Run(t, new(UserServiceTestSuite))
}

func (s *UserServiceTestSuite) TestGetUser() {
	s.Run("it should return user with valid access token", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		//	User
		user := &models.User{
			Name:     "John",
			Email:    "john@mail.com",
			Password: "qwerty123",
		}

		//	Register new user
		tokenPair, err := s.authSvc.Register(ctx, &userV1.RegisterRequest{
			Name:                 user.Name,
			Email:                user.Email,
			Password:             user.Password,
			PasswordConfirmation: user.Password,
		})

		s.Require().NoError(err)
		s.Require().NotNil(tokenPair)

		expected := &userV1.GetUserResponse{
			User: &userV1.User{
				Name:  user.Name,
				Email: user.Email,
			},
		}

		//	Get user
		actual, err := s.userSvc.GetUser(ctx, &userV1.GetUserRequest{
			AccessToken: tokenPair.AccessToken,
		})

		s.Require().NoError(err)
		s.Require().NotNil(actual.User)

		if diff := cmp.Diff(
			expected.User,
			actual.User,
			protocmp.Transform(),
			protocmp.IgnoreFields(&userV1.User{}, "id"),
		); diff != "" {
			s.T().Errorf("userSvc.GetUser() mismatch (-want +got):\n%s", diff)
		}
	})

	s.Run("it should not return user with invalid access token", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		//	User
		user := &models.User{
			Name:     "John",
			Email:    "john@mail.com",
			Password: "qwerty123",
		}

		//	Register new user
		tokenPair, err := s.authSvc.Register(ctx, &userV1.RegisterRequest{
			Name:                 user.Name,
			Email:                user.Email,
			Password:             user.Password,
			PasswordConfirmation: user.Password,
		})

		s.Require().NoError(err)
		s.Require().NotNil(tokenPair)

		//	Get user
		resp, err := s.userSvc.GetUser(ctx, &userV1.GetUserRequest{
			AccessToken: "invalid-access-token",
		})

		s.Require().Error(err)
		s.Require().Nil(resp)
		s.Require().Equal(codes.Unauthenticated, status.Code(err))
		s.Require().ErrorContains(err, message.ErrTokenInvalid)
	})
}
