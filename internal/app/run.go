package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"tr-api/internal/lib/sl"

	"golang.org/x/sync/errgroup"
)

func Run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := GetConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %v", err)
	}

	app, err := NewApp(ctx, cfg)
	if err != nil {
		return fmt.Errorf("unable to create app: %v", err)
	}
	log := app.log

	handler := app.CreateHandler()
	server := NewHTTPServer(handler, cfg.HTTP)

	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		log.Info(fmt.Sprintf("listening on %s:%s", cfg.HTTP.Host, cfg.HTTP.Port))

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server down", sl.Err(err))
			return err
		}
		return nil
	})

	<-ctx.Done()
	log.Info("shutting down...")
	shutdownCtx, cancelTimeout := context.WithTimeout(ctx, 3*time.Second)
	defer cancelTimeout()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("couldn't shutdown gracefully", sl.Err(err))
		stop()
	}

	return err
}
