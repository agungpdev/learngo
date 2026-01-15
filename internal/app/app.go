// Package app
package app

import (
	"context"
	"log"
	"net/http"

	"github.com/agungpdev/learngo/internal/config"
	"github.com/agungpdev/learngo/internal/database"
	"github.com/agungpdev/learngo/internal/middleware"
)

type App struct {
	DB      *database.PgAdapter
	AppPort string
	Server  *http.Server
}

func (a *App) Start() error {
	log.Println("Server running on port: ", a.AppPort)
	return a.Server.ListenAndServe()
}

func (a *App) Shutdown(ctx context.Context) error {
	log.Println("Shutting down apps...")

	if err := a.Server.Shutdown(ctx); err != nil {
		return err
	}

	a.DB.Close()
	return nil

}

func New(cfg *config.Config) (*App, error) {
	db, err := config.ConnectDB(cfg.DB)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()

	RegisterHandler(db, mux)
	handler := middleware.Logging(mux)

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: handler,
	}

	return &App{DB: db, AppPort: cfg.AppPort, Server: server}, nil
}
