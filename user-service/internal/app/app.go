package app

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/Nurlan270/task-tracker-go/common/closer"
	"github.com/Nurlan270/task-tracker-go/common/config"
	"github.com/Nurlan270/task-tracker-go/common/logger"
	"go.uber.org/zap"

	appcfg "github.com/Nurlan270/task-tracker-go/user-service/internal/config"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/models"

	userV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/user/v1"
)

type App struct {
	cfg *appcfg.Config
	di  diContainer
}

func New() *App {
	app := &App{
		cfg: config.MustLoad[appcfg.Config](),
	}

	app.di = newDIContainer(app.cfg)

	app.initDeps()

	return app
}

func (a *App) initDeps() {
	deps := []func(){
		a.initLogger,
		a.migrateDB,
		a.registerGRPCServices,
	}

	for _, init := range deps {
		init()
	}
}

func (a *App) initLogger() {
	logger.Init(a.cfg)

	closer.Add("Logger", func(_ context.Context) error {
		return logger.Get().Close()
	})
}

func (a *App) migrateDB() {
	log := logger.Get().SetOp("app.migrateDB")

	err := a.di.DB().AutoMigrate(
		&models.User{}, &models.RefreshToken{}, &models.Event{},
	)
	if err != nil {
		log.Fatal("failed to migrate database", zap.Error(err))
	}
}

func (a *App) registerGRPCServices() {
	grpcSrv := a.di.GRPCServer()

	//	Register gRPC services
	userV1.RegisterAuthServiceServer(grpcSrv, a.di.AuthService())
	userV1.RegisterUserServiceServer(grpcSrv, a.di.UserService())
}

func (a *App) Run() {
	log := logger.Get().SetOp("app.Run")

	log.Info("Starting application")

	//	Register signals
	sig, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	//	Start components
	a.di.TokenCleaner().Start(sig)
	a.di.EventEmitter().Start(sig, a.cfg.Kafka.EventEmitterInterval)
	a.di.GRPCServer().Start(sig) // this blocks

	//	10 Seconds to close all opened resources
	closeCtx, closeCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer closeCancel()

	//	Close all opened resources
	closer.CloseAll(closeCtx)
}
