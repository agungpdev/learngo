// Package app
package app

import (
	"net/http"

	"github.com/agungpdev/learngo/internal/database"
	"github.com/agungpdev/learngo/internal/handler"
	"github.com/agungpdev/learngo/internal/repositories"
	"github.com/agungpdev/learngo/internal/services"
)

func RegisterHandler(db *database.PgAdapter, mux *http.ServeMux) {
	registerUser(db, mux)
}

// Register users
func registerUser(db *database.PgAdapter, mux *http.ServeMux) {
	store := repositories.NewUserRepository()
	service := services.NewUserSrvice(db, store)
	handler := handler.NewUserHandler(service)

	handler.RegisterHandler(mux)
}
