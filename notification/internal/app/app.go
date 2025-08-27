// Package app configures and runs the application.
package app

import (
	"GolandProjects/notification/config"
	"GolandProjects/notification/internal/controller/events"
	"GolandProjects/notification/internal/controller/http"
	"GolandProjects/notification/internal/usecase"
	"GolandProjects/notification/pkg/grpcserver/client"
	"GolandProjects/notification/pkg/httpserver"
	"GolandProjects/notification/pkg/logger"
	"GolandProjects/notification/pkg/postgres"
	"context"
	"fmt"
	"golang.org/x/sync/errgroup"
	"os"
	"os/signal"
	"syscall"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	// Repository
	pg, err := postgres.New(cfg.PG.URL, postgres.MaxPoolSize(cfg.PG.PoolMax))
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}
	defer pg.Close()

	// Use-Case
	useCase := usecase.New(pg, cfg, l)

	// gRPC Client
	grpcClient, err := client.New(cfg)
	if err != nil {
		l.Fatal("Error while listening: %w", err)
	}

	rmq, err := events.New(cfg, l, useCase, grpcClient)
	if err != nil {
		l.Panic("error on the event server", err)
	}

	// HTTP Server
	httpServer := httpserver.New(httpserver.Port(cfg.HTTP.Port), httpserver.Prefork(cfg.HTTP.UsePreforkMode))
	http.NewRouter(httpServer.App, cfg, useCase, l, grpcClient)

	group, ctx := errgroup.WithContext(context.Background())

	// run rmq server
	group.Go(func() error {
		rmq.Run(ctx)
		l.Info("event server has finished")
		return nil
	})
	// Start servers
	httpServer.Start()

	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		l.Info("app - Run - signal: %s", s.String())
	case err = <-httpServer.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	// Shutdown
	err = httpServer.Shutdown()
	if err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}

}
