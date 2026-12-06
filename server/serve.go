package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/rtfpessoa/roodle/server/logger"
)

// serve runs srv until ctx is cancelled, then shuts it down gracefully within shutdownTimeout.
// It returns early with an error if the server cannot listen.
func serve(ctx context.Context, srv *http.Server, shutdownTimeout time.Duration) error {
	listenErr := make(chan error, 1)
	go func() { listenErr <- srv.ListenAndServe() }()

	select {
	case err := <-listenErr:
		return fmt.Errorf("failed to listen on %s: %w", srv.Addr, err)
	case <-ctx.Done():
	}

	logger.Info("shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to shut down server: %w", err)
	}
	logger.Info("server shutdown successfully")
	return nil
}
