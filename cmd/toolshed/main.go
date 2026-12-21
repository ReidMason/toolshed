package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	server "github.com/ReidMason/toolshed/internal/adapters/http"
	"github.com/ReidMason/toolshed/internal/adapters/http/cullinghttp"
	ingesterpg "github.com/ReidMason/toolshed/internal/adapters/postgres/cameraingester"
	cullingpg "github.com/ReidMason/toolshed/internal/adapters/postgres/culling"
	filespg "github.com/ReidMason/toolshed/internal/adapters/postgres/files"
	snippetspg "github.com/ReidMason/toolshed/internal/adapters/postgres/snippets"
	"github.com/ReidMason/toolshed/internal/adapters/s3"
	"github.com/ReidMason/toolshed/internal/config"
	"github.com/ReidMason/toolshed/internal/tools/cameraingester"
	"github.com/ReidMason/toolshed/internal/tools/culling"
	"github.com/ReidMason/toolshed/internal/tools/files"
	"github.com/ReidMason/toolshed/internal/tools/snippets"
	"github.com/ReidMason/toolshed/web"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		slog.Error("startup failed", "error", err)
		os.Exit(1)
	}
}

func newLogger(cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	if cfg.LogFormat == "json" {
		return slog.New(slog.NewJSONHandler(os.Stderr, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, opts))
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	logger := newLogger(cfg)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var repo files.Repository
	var snippetRepo snippets.Repository
	var importRepo cameraingester.Repository
	var photoRepo culling.Repository
	if cfg.DatabaseURL != "" {
		pg, err := filespg.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer pg.Close()
		repo = pg

		snippetsPG, err := snippetspg.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer snippetsPG.Close()
		snippetRepo = snippetsPG

		ingesterPG, err := ingesterpg.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer ingesterPG.Close()
		importRepo = ingesterPG

		cullingPG, err := cullingpg.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer cullingPG.Close()
		photoRepo = cullingPG
	} else {
		logger.Warn("DATABASE_URL not set, Bundles, Snippets, Imports and Photo state are kept in memory and lost on restart")
	}

	var store files.ObjectStore
	if cfg.S3 != nil {
		s3Store, err := s3.NewStore(ctx, *cfg.S3)
		if err != nil {
			return err
		}
		store = s3Store
	} else {
		logger.Warn("S3_ENDPOINT not set, Files are kept in memory and lost on restart")
	}

	var mediaDir cameraingester.MediaDirectory
	if cfg.MediaDir != "" {
		dir, err := cameraingester.NewFilesystemDirectory(cfg.MediaDir)
		if err != nil {
			return err
		}
		mediaDir = dir
	} else {
		logger.Warn("MEDIA_DIR not set, Media is kept in memory and lost on restart")
	}

	tools := server.DefaultTools(repo, store, snippetRepo, importRepo, mediaDir)
	if cfg.DataDir != "" {
		cullingOpts := []culling.Option{
			culling.WithBurstGap(cfg.BurstGap),
		}
		if photoRepo != nil {
			cullingOpts = append(cullingOpts, culling.WithRepository(photoRepo))
		}
		cullingTool, err := culling.New(cfg.DataDir, cullingOpts...)
		if err != nil {
			return err
		}
		tools = append(tools, cullinghttp.New(cullingTool))
	} else {
		logger.Warn("DATA_DIR not set, the Culling Tool is not offered")
	}

	handler, cleanup, err := server.New(ctx, server.Config{
		Logger:  logger,
		Assets:  web.Assets(),
		Version: version,
		Tools:   tools,
	})
	if err != nil {
		return err
	}
	defer cleanup()

	srv := &http.Server{Addr: cfg.ListenAddr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	logger.Info("listening", "addr", cfg.ListenAddr, "version", version)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
