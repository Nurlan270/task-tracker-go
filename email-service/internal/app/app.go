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

	appcfg "github.com/Nurlan270/task-tracker-go/email-service/internal/config"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/kafka"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/models"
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
		a.initEventDispatcher,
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
		&models.ProcessedEvent{},
	)
	if err != nil {
		log.Fatal("failed to migrate database", zap.Error(err))
	}
}

func (a *App) initEventDispatcher() {
	disp := a.di.KafkaDispatcher()

	//	Register event handlers on dispatcher
	disp.Register(kafka.EventTypeUserRegistered, a.di.KafkaUserRegisteredHandler())
}

func (a *App) Run() {
	log := logger.Get().SetOp("app.Run")

	log.Info("Starting application")

	//	Listen for termination signals
	sig, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	//	Start components
	a.di.MailerService().StartEventSender(sig)
	a.di.MailerService().StartMidnightSender(sig)

	//	Wait for termination signal
	<-sig.Done()

	//	Received SIGINT/SIGTERM signal
	log.Info("Received SIGINT/SIGTERM signal. Shutting down application")

	//	10 Seconds to close all opened resources
	closeCtx, closeCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer closeCancel()

	//	Close all opened resources
	closer.CloseAll(closeCtx)
}
