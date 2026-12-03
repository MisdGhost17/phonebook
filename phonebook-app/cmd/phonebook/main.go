package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	server "phonebook-app/phonebook-app/internal/core/http/server"
	logger "phonebook-app/phonebook-app/internal/core/logger"
	postgres "phonebook-app/phonebook-app/internal/core/repository/postgres"
	repository "phonebook-app/phonebook-app/internal/features/phonebook/repository/postgres"
	service "phonebook-app/phonebook-app/internal/features/phonebook/service"
	transport "phonebook-app/phonebook-app/internal/features/phonebook/transport/http"
	"phonebook-app/phonebook-app/web"

	"go.uber.org/zap"
)

func run(l *logger.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}

	pool, err := postgres.NewConnectionPool(ctx, dsn, 10*time.Second)
	if err != nil {
		return err
	}
	defer pool.Close()

	router := server.NewHTTPRouter()
	handler := transport.NewPhoneBookHTTP(service.NewPhoneBookService(repository.NewPhonebookRepository(pool)))
	router.RegisterRoutes(l.ToContext(ctx), handler.Routes()...)
	router.Handle("GET /", web.Handler())

	addr := os.Getenv("HTTP_ADDR")

	if addr == "" {
		addr = ":5050"
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ErrorLog:          zap.NewStdLog(l.Logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	done := make(chan error, 1)
	go func() {
		done <- srv.ListenAndServe()
	}()

	l.Info("Phonebook listening", zap.String("address", addr))
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err

	case <-ctx.Done():
		l.Info("Phonebook shutting down")
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

func main() {
	os.Exit(mainExitCode())
}

func mainExitCode() int {
	bootstrap := zap.NewExample(zap.WithCaller(true))
	defer bootstrap.Sync()

	config, err := logger.NewConfig()
	if err != nil {
		bootstrap.Error("load logger config", zap.Error(err))
		return 1
	}
	l, err := logger.NewLogger(config)
	if err != nil {
		bootstrap.Error("initialize logger", zap.Error(err))
		return 1
	}
	defer l.Close()

	if err := run(l); err != nil {
		l.Error("Phonebook stopped with error", zap.Error(err))
		return 1
	}
	l.Info("Phonebook stopped")
	return 0
}
