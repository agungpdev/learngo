// Package repositories
package repositories

import (
	"context"
	"fmt"

	"github.com/agungpdev/learngo/internal/database"
	"github.com/agungpdev/learngo/internal/entity"

	"github.com/jackc/pgx/v5"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) GetAll(ctx context.Context, db *database.PgAdapter) ([]entity.Users, error) {
	query := `SELECT id,email,name FROM users`
	rows, err := db.Query(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("unable to query users: %w", err)
	}

	defer rows.Close()

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[entity.Users])

	if err != nil {
		return nil, fmt.Errorf("unable to collect user: %w", err)
	}

	return users, nil
}

func (r *UserRepository) Create(
	ctx context.Context,
	db database.DB,
	user entity.Users,
) error {
	query := `
	INSERT INTO users (name, email)
	VALUES ($1,$2)
	`

	_, err := db.Exec(ctx, query, user.Name, user.Email)

	return err
}

func (r *UserRepository) FindByID(
	ctx context.Context,
	db database.DB,
	id int,
) (entity.Users, error) {
	var user entity.Users

	query := `
	SELECT id,name,email
	FROM users
	WHERE id=$1
	`
	err := db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Name, &user.Email)

	return user, err
}
