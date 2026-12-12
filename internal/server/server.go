package server

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
)

// Config carries everything the server needs from outside, so tests can swap it.
type Config struct {
	Logger  *slog.Logger
	Assets  fs.FS
	Version string
	Tools   []Tool // exactly the tools mounted; nil mounts none, see DefaultTools
}

// New builds the application handler and a cleanup function.
func New(ctx context.Context, cfg Config) (http.Handler, func(), error) {
	mux := http.NewServeMux()
	registerHealth(mux, cfg.Version)
	registerToolList(mux, cfg.Tools)
	mountTools(mux, cfg.Tools)
	mux.Handle("/", staticHandler(cfg.Assets))
	return mux, func() {}, nil
}
