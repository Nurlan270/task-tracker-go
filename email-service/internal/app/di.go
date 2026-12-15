package app

import (
	"context"
	"fmt"
	"time"

	"github.com/Nurlan270/task-tracker-go/common/closer"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gorm.io/gorm"

	"github.com/Nurlan270/task-tracker-go/email-service/internal/config"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/kafka"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/kafka/handlers"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/repository"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/repository/postgres"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/service"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/templates/renderer"

	database "github.com/Nurlan270/task-tracker-go/common/database/postgres"
	taskV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/task/v1"
	userV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/user/v1"
	mj "github.com/mailjet/mailjet-apiv3-go/v4"
)

type diContainer struct {
	//	Configuration
	cfg *config.Config

	//	gRPC Connections
	grpcConnTaskService *grpc.ClientConn
	grpcConnUserService *grpc.ClientConn

	//	gRPC Clients
	grpcClientTaskService taskV1.TaskServiceClient
	grpcClientUserService userV1.UserServiceClient

	//	Kafka
	kfkClient *kgo.Client

	//	Kafka event dispatcher
	kfkDispatcher *kafka.Dispatcher

	//	Kafka event handlers
	kfkUserRegisteredHandler *handlers.UserRegisteredHandler

	//	Mailjet
	mjClient *mj.Client

	//	Services
	mailerSvc *service.MailerService

	//	Email renderer
	emailRenderer *renderer.EmailRenderer

	//	Database
	db *gorm.DB

	//	Repositories
	processedEventRepo repository.ProcessedEventRepository
}

func newDIContainer(cfg *config.Config) diContainer {
	return diContainer{cfg: cfg}
}

func (c *diContainer) KafkaClient() *kgo.Client {
	if c.kfkClient == nil {
		client, err := kgo.NewClient(
			kgo.SeedBrokers(c.cfg.Kafka.Brokers...),
			kgo.ConsumeTopics(c.cfg.Kafka.Topics...),
			kgo.ConsumerGroup("email-service"),
			kgo.DisableAutoCommit(),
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

func (c *diContainer) MailjetClient() *mj.Client {
	if c.mjClient == nil {
		c.mjClient = mj.NewMailjetClient(c.cfg.Mailjet.Public, c.cfg.Mailjet.Private)
	}

	return c.mjClient
}

func (c *diContainer) MailerService() *service.MailerService {
	if c.mailerSvc == nil {
		c.mailerSvc = service.NewMailerService(
			c.MailjetClient(),
			c.KafkaClient(),
			c.KafkaDispatcher(),
			c.GRPCClientTaskService(),
			c.GRPCClientUserService(),
			c.EmailRenderer(),
			c.DB(),
			c.ProcessedEventRepository(),
			c.cfg.Mailjet.Sender,
		)
	}

	return c.mailerSvc
}

func (c *diContainer) EmailRenderer() *renderer.EmailRenderer {
	if c.emailRenderer == nil {
		rend, err := renderer.NewEmailRenderer()
		if err != nil {
			panic(fmt.Sprintf("failed to initialize email renderer: %v", err))
		}

		c.emailRenderer = rend
	}

	return c.emailRenderer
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

func (c *diContainer) ProcessedEventRepository() repository.ProcessedEventRepository {
	if c.processedEventRepo == nil {
		c.processedEventRepo = postgres.NewProcessedEventRepository(c.DB())
	}

	return c.processedEventRepo
}

func (c *diContainer) KafkaDispatcher() *kafka.Dispatcher {
	if c.kfkDispatcher == nil {
		c.kfkDispatcher = kafka.NewDispatcher()
	}

	return c.kfkDispatcher
}

func (c *diContainer) KafkaUserRegisteredHandler() *handlers.UserRegisteredHandler {
	if c.kfkUserRegisteredHandler == nil {
		c.kfkUserRegisteredHandler = handlers.NewUserRegisteredHandler(
			c.MailjetClient(),
			c.EmailRenderer(),
			c.cfg.Mailjet.Sender,
		)
	}

	return c.kfkUserRegisteredHandler
}

func (c *diContainer) GRPCConnTaskService() *grpc.ClientConn {
	if c.grpcConnTaskService == nil {
		conn, err := grpc.NewClient(
			c.cfg.TaskService.GetAddr(),
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			panic(fmt.Sprintf("failed to connect to task service: %s", err))
		}

		closer.Add("gRPC / Task Service Connection", func() error {
			return conn.Close()
		})

		c.grpcConnTaskService = conn
	}

	return c.grpcConnTaskService
}

func (c *diContainer) GRPCClientTaskService() taskV1.TaskServiceClient {
	if c.grpcClientTaskService == nil {
		c.grpcClientTaskService = taskV1.NewTaskServiceClient(c.GRPCConnTaskService())
	}

	return c.grpcClientTaskService
}

func (c *diContainer) GRPCConnUserService() *grpc.ClientConn {
	if c.grpcConnUserService == nil {
		conn, err := grpc.NewClient(
			c.cfg.UserService.GetAddr(),
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			panic(fmt.Sprintf("failed to connect to user service: %s", err))
		}

		closer.Add("gRPC / User Service Connection", func() error {
			return conn.Close()
		})

		c.grpcConnUserService = conn
	}

	return c.grpcConnUserService
}

func (c *diContainer) GRPCClientUserService() userV1.UserServiceClient {
	if c.grpcClientUserService == nil {
		c.grpcClientUserService = userV1.NewUserServiceClient(c.GRPCConnUserService())
	}

	return c.grpcClientUserService
}
