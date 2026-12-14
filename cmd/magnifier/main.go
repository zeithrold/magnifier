package main

import (
	"log/slog"
	"os"

	"github.com/zeithrold/magnifier/internal/engine"
	"github.com/zeithrold/magnifier/internal/rest"
)

const defaultAddress = "127.0.0.1:9200"

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	logger := slog.Default().With("module", "main")
	eng := engine.New()
	server := rest.NewServer(eng)
	if err := server.Start(defaultAddress); err != nil {
		logger.Error("server failed", "address", defaultAddress, "error", err)
		os.Exit(1)
	}
}
