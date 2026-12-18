package worker

import (
	"context"
	"time"

	"github.com/Nurlan270/task-tracker-go/common/logger"
	"go.uber.org/zap"
)

type TokenRepository interface {
	DeleteExpiredOrRevokedTokens(ctx context.Context) (int, error)
}

type TokenCleaner struct {
	repo TokenRepository
	cfg  TokenCleanerConfig
}

func NewTokenCleaner(cfg TokenCleanerConfig, repo TokenRepository) *TokenCleaner {
	return &TokenCleaner{
		repo: repo,
		cfg:  cfg,
	}
}

func (w *TokenCleaner) Start(ctx context.Context) {
	log := logger.Get().SetOp("worker.token_cleaner.Start")

	log.Info("Starting token cleaner worker")

	ticker := time.NewTicker(w.cfg.Interval)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Info("Stopping token cleaner worker")
				return

			case <-ticker.C:
				log.Info("Cleaning up expired or revoked tokens...")

				deleted, err := w.repo.DeleteExpiredOrRevokedTokens(ctx)
				if err != nil {
					log.Error("failed to delete tokens", zap.Error(err))
					continue
				}

				if deleted > 0 {
					log.Info("Deleted expired tokens", zap.Int("count", deleted))
				} else {
					log.Info("No expired or revoked tokens to delete")
				}
			}
		}
	}()
}
