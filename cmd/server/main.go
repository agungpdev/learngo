package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/agungpdev/learngo/internal/app"
	"github.com/agungpdev/learngo/internal/config"
)

func main() {
	cfg := config.Load()
	app, err := app.New(cfg)

	if err != nil {
		log.Fatal(err)
	}

	go func() {
		if err := app.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}

}
