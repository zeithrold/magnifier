package main

import (
	"os"

	"github.com/zeithrold/magnifier/internal/indices"
	"github.com/zeithrold/magnifier/internal/logging"
	"github.com/zeithrold/magnifier/internal/rest"
)

const defaultAddress = "127.0.0.1:9200"

func main() {
	logging.Init()
	logger := logging.Module("main")
	registry := indices.New()
	server := rest.NewServer(registry)
	if err := server.Start(defaultAddress); err != nil {
		logger.Error("server failed", "address", defaultAddress, "error", err)
		os.Exit(1)
	}
}
