package grpc

import (
	"context"
	"fmt"
	"net"

	"github.com/Nurlan270/task-tracker-go/common/logger"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/Nurlan270/task-tracker-go/user-service/internal/grpc/interceptors"
)

type Server struct {
	*grpc.Server
	cfg Config
}

func NewServer(cfg Config) *Server {
	srv := grpc.NewServer(
		grpc.ConnectionTimeout(cfg.Timeout),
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

	return &Server{
		Server: srv,
		cfg:    cfg,
	}
}

func (s *Server) Start(ctx context.Context) {
	log := logger.Get().SetOp("grpc.server.Start")

	lis, err := net.Listen("tcp", s.cfg.GetAddr())
	if err != nil {
		panic(fmt.Errorf("failed to listen on tcp addr=%q: %w", s.cfg.GetAddr(), err))
	}

	srvErr := make(chan error, 1)

	go func() {
		log.Info("Starting gRPC server", zap.String("address", s.cfg.GetAddr()))

		if err = s.Serve(lis); err != nil {
			srvErr <- err
			return
		}

		srvErr <- nil
	}()

	select {
	case <-ctx.Done():
		log.Info("Stopping gRPC server")

		//	Stop gRPC server
		s.GracefulStop()
	case err = <-srvErr:
		log.Error("failed to serve gRPC", zap.Error(err))
	}
}
