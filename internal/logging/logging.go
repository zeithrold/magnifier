package logging

import (
	"log/slog"
	"os"
)

// Init configures the default logger before modules are constructed.
func Init() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
}

// Module derives a logger from the current default logger.
func Module(name string) *slog.Logger {
	return slog.Default().With("module", name)
}
