package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Aryog/students-api/internal/config"
)

func main() {
	// load config
	cfg := config.MustLoadConfig()

	// database setup

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Students API"))
	})

	// setup server
	server := &http.Server{
		Addr:    cfg.HttpServer.Address + ":" + fmt.Sprintf("%d", cfg.HttpServer.Port),
		Handler: router,
	}

	slog.Info("Server started on", slog.String("address", cfg.HttpServer.Address+":"+fmt.Sprintf("%d", cfg.HttpServer.Port)))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatalf("Failed to start a server %s", err.Error())
		}
	}()

	<-done

	slog.Info("Shutting down the Server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown the server", slog.String("error", err.Error()))
	}
	slog.Info("Server shutdown successfully")
}
