package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/zeithrold/magnifier/internal/diagnostics"
	"github.com/zeithrold/magnifier/internal/indices"
	"github.com/zeithrold/magnifier/internal/logging"
	"github.com/zeithrold/magnifier/internal/rest"
)

const defaultAddress = "127.0.0.1:9200"

func main() {
	pprof := flag.Bool("pprof", false, "serve pprof on 127.0.0.1:6060")
	flag.Parse()
	logging.Init()
	if err := run(*pprof); err != nil {
		logging.Module("main").Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run(enablePprof bool) error {
	if enablePprof {
		server := diagnostics.NewPprofServer()
		// Bind synchronously so a failed diagnostics listener prevents REST startup.
		listener, err := net.Listen("tcp", server.Addr)
		if err != nil {
			return fmt.Errorf("pprof: %w", err)
		}
		defer server.Close()
		logger := logging.Module("diagnostics")
		logger.Info("pprof listening", "address", server.Addr)
		go func() {
			if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Error("pprof server failed", "error", err)
			}
		}()
	}

	if err := rest.NewServer(indices.New()).Start(defaultAddress); err != nil {
		return fmt.Errorf("REST on %s: %w", defaultAddress, err)
	}
	return nil
}
