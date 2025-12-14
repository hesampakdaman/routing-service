package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hesampakdaman/routing-service/internal/adapters/osrm"
	"github.com/hesampakdaman/routing-service/internal/bootstrap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewTextHandler(log.Writer(), nil))
	logger.InfoContext(ctx, "Starting service on 8080...")

	client := osrm.NewClient(osrm.BASE_URL, &http.Client{})
	app := bootstrap.NewApp(logger, client)
	server := http.Server{
		Addr:    ":8080",
		Handler: app.Router,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil {
			if err != http.ErrServerClosed {
				logger.ErrorContext(ctx, "Failed to listen and serve HTTP.")
			}
			stop()
		}
	}()

	logger.InfoContext(ctx, "Service started.")
	<-ctx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_ = server.Shutdown(ctx)
}
