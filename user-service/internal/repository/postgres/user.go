package postgres

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	errs "github.com/Nurlan270/task-tracker-go/user-service/internal/errors"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/models"

	ctxlib "github.com/Nurlan270/task-tracker-go/common/context"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) (uint, error) {
	const op = "repository.postgres.user.Create"

	db := ctxlib.GetDB(ctx, r.db)

	err := gorm.G[models.User](db).Create(ctx, user)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return 0, errs.ErrUserAlreadyExists
		}

		return 0, fmt.Errorf("%s: error creating user: %w", op, err)
	}

	return user.ID, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (models.User, error) {
	const op = "repository.postgres.user.FindByEmail"

	db := ctxlib.GetDB(ctx, r.db)

	user, err := gorm.G[models.User](db).Where("email = ?", email).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.User{}, errs.ErrUserNotFound
		}

		return models.User{}, fmt.Errorf("%s: error finding user: %w", op, err)
	}

	return user, nil
}

func (r *UserRepository) ListAllUsers(ctx context.Context) ([]models.User, error) {
	const op = "repository.postgres.user.ListAllUsers"

	db := ctxlib.GetDB(ctx, r.db)

	users, err := gorm.G[models.User](db).Select("id", "name", "email").Find(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: error selecting users: %w", op, err)
	}

	return users, nil
}
