// Command gha-workflows-e2e serves two endpoints. It exists to give the
// shared workflows a real Go service to test, lint, build, scan and sign.
package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/duynhlab/gha-workflows-e2e/internal/greet"
)

var version = "dev"

func main() {
	addr := ":8080"
	if v := os.Getenv("ADDR"); v != "" {
		addr = v
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           greet.NewMux(version),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("listening", "addr", addr, "version", version)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
