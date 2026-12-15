package app

import (
	"context"
	"fmt"
	"time"

	"github.com/Nurlan270/task-tracker-go/common/closer"
	"github.com/Nurlan270/task-tracker-go/common/hasher"
	"github.com/Nurlan270/task-tracker-go/common/logger"
	"github.com/Nurlan270/task-tracker-go/common/validator"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"
	"gorm.io/gorm"

	"github.com/Nurlan270/task-tracker-go/user-service/internal/config"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/grpc/interceptors"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/jwt"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/kafka"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/repository"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/repository/postgres"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/service"
	cr "github.com/Nurlan270/task-tracker-go/user-service/internal/validator"

	database "github.com/Nurlan270/task-tracker-go/common/database/postgres"
	gpv "github.com/go-playground/validator/v10"
)

type diContainer struct {
	//	Configuration
	cfg *config.Config

	//	Database
	db *gorm.DB

	//	Hasher
	hasher hasher.Hasher

	//	Token manager
	tokenManager *jwt.TokenManager

	//	Validator
	validator *validator.Validate

	//	gRPC Server
	grpcSrv *grpc.Server

	//	Kafka
	kfkClient *kgo.Client

	//	Event emitter
	eventEmitter *kafka.EventEmitter

	//	Services
	authSvc *service.AuthService
	userSvc *service.UserService

	//	Repositories
	userRepo  repository.UserRepository
	tokenRepo repository.TokenRepository
	eventRepo repository.EventRepository
}

func newDIContainer(cfg *config.Config) diContainer {
	return diContainer{cfg: cfg}
}

func (c *diContainer) DB() *gorm.DB {
	if c.db == nil {
		db, sqlDB := database.MustNew(c.cfg.Database)

		c.db = db

		closer.Add("Database", func() error {
			return sqlDB.Close()
		})
	}

	return c.db
}

func (c *diContainer) Validator() *validator.Validate {
	if c.validator == nil {
		valid := validator.New(gpv.WithRequiredStructEnabled())

		valid.RegisterCustomRules(cr.NameCustomRule())
		valid.RegisterCustomMessages(cr.Messages)

		c.validator = valid
	}

	return c.validator
}

func (c *diContainer) GRPCServer() *grpc.Server {
	if c.grpcSrv == nil {
		c.grpcSrv = grpc.NewServer(
			grpc.ConnectionTimeout(c.cfg.GRPC.Timeout),
			//	Interceptors
			grpc.ChainUnaryInterceptor(
				//	Logger
				logging.UnaryServerInterceptor(
					interceptors.LoggerInterceptor(logger.Get()),
				),
				//	Recovery
				recovery.UnaryServerInterceptor(
					recovery.WithRecoveryHandler(interceptors.PanicRecoveryHandler),
				),
			),
		)
	}

	return c.grpcSrv
}

func (c *diContainer) UserRepo() repository.UserRepository {
	if c.userRepo == nil {
		c.userRepo = postgres.NewUserRepository(c.DB())
	}

	return c.userRepo
}

func (c *diContainer) TokenRepo() repository.TokenRepository {
	if c.tokenRepo == nil {
		c.tokenRepo = postgres.NewTokenRepository(c.DB())
	}

	return c.tokenRepo
}

func (c *diContainer) EventRepo() repository.EventRepository {
	if c.eventRepo == nil {
		c.eventRepo = postgres.NewEventRepository(c.DB())
	}

	return c.eventRepo
}

func (c *diContainer) AuthService() *service.AuthService {
	if c.authSvc == nil {
		c.authSvc = service.NewAuthService(
			c.Validator(),
			c.TokenManager(),
			c.Hasher(),
			c.DB(),
			c.UserRepo(),
			c.TokenRepo(),
			c.EventRepo(),
		)
	}

	return c.authSvc
}

func (c *diContainer) UserService() *service.UserService {
	if c.userSvc == nil {
		c.userSvc = service.NewUserService(
			c.Validator(),
			c.TokenManager(),
			c.UserRepo(),
		)
	}

	return c.userSvc
}

func (c *diContainer) Hasher() hasher.Hasher {
	if c.hasher == nil {
		c.hasher = hasher.NewArgonHasher(nil)
	}

	return c.hasher
}

func (c *diContainer) TokenManager() *jwt.TokenManager {
	if c.tokenManager == nil {
		c.tokenManager = jwt.NewTokenManager(c.cfg.JWT)
	}

	return c.tokenManager
}

func (c *diContainer) KafkaClient() *kgo.Client {
	if c.kfkClient == nil {
		client, err := kgo.NewClient(
			kgo.SeedBrokers(c.cfg.Kafka.Brokers...),
		)
		if err != nil {
			panic(fmt.Sprintf("failed to initialize kafka client: %v", err))
		}

		//	Check whether Kafka is reachable before proceeding
		if err = client.Ping(context.Background()); err != nil {
			panic(fmt.Sprintf("failed to ping kafka client: %v", err))
		}

		c.kfkClient = client

		closer.Add("Kafka client", func() error {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel() // todo: this should be replaced with ctx from Add methods fn

			if err = client.Flush(ctx); err != nil {
				return fmt.Errorf("failed to flush kafka client: %w", err)
			}

			client.Close()

			return nil
		})
	}

	return c.kfkClient
}

func (c *diContainer) EventEmitter() *kafka.EventEmitter {
	if c.eventEmitter == nil {
		c.eventEmitter = kafka.NewEventEmitter(c.KafkaClient(), c.EventRepo())
	}

	return c.eventEmitter
}
