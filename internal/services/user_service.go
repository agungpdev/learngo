// Package services
package services

import (
	"context"

	"github.com/agungpdev/learngo/internal/database"
	"github.com/agungpdev/learngo/internal/entity"
	"github.com/agungpdev/learngo/internal/repositories"
)

type UserService struct {
	user *repositories.UserRepository
	db   *database.PgAdapter
}

func NewUserSrvice(db *database.PgAdapter, user *repositories.UserRepository) *UserService {
	return &UserService{db: db, user: user}
}

func (s *UserService) GetAll(ctx context.Context) ([]entity.Users, error) {
	return s.user.GetAll(ctx, s.db)
}

func (s *UserService) RegisterUser(ctx context.Context, user entity.Users) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := s.user.Create(ctx, tx, user); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *UserService) FindUserByID(ctx context.Context, id int) (entity.Users, error) {
	return s.user.FindByID(ctx, s.db, id)
}
