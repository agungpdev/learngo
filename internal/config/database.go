// Package config
package config

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/agungpdev/learngo/internal/database"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(cfg DBConfig) (*database.PgAdapter, error) {

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	dbpool, err := pgxpool.New(context.Background(), dbURL)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create pool connection database: %v\n", err)
	}

	if err := dbpool.Ping(context.Background()); err != nil {
		log.Fatal("Unable to connect database \n", err)
	}

	return database.NewPgx(dbpool), nil

}
