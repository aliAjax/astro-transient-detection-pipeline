package main

import (
	"context"
	"flag"
	"fmt"
	candi "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/infrastructure"
	cata "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/application"
	jobapp "github.com/enterprise-labs/fits-transient-pipeline/internal/job/application"
	jobinfra "github.com/enterprise-labs/fits-transient-pipeline/internal/job/infrastructure"
	pipe "github.com/enterprise-labs/fits-transient-pipeline/internal/pipeline/application"
	pa "github.com/enterprise-labs/fits-transient-pipeline/internal/platform/adapter"
	pi "github.com/enterprise-labs/fits-transient-pipeline/internal/platform/infrastructure"
	store "github.com/enterprise-labs/fits-transient-pipeline/internal/storage/infrastructure"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	config := flag.String("config", "configs/local.yaml", "config path")
	flag.Parse()
	if err := run(*config); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
func run(path string) error {
	cfg, err := pi.Load(path)
	if err != nil {
		return err
	}
	objects, err := store.New(filepath.Join(cfg.DataDir, "objects"), cfg.MaxUpload)
	if err != nil {
		return err
	}
	jobsFile, err := jobinfra.Open(filepath.Join(cfg.DataDir, "jobs.json"))
	if err != nil {
		return err
	}
	catalog := cata.New()
	candidates := candi.New()
	pipeline := pipe.New(objects, candidates, catalog, cfg.MemoryBudget)
	jobs := jobapp.New(jobsFile)
	metrics := &pi.Metrics{}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	api := pa.New(cfg, pipeline, jobs, catalog, metrics, logger)
	server := &http.Server{Addr: cfg.Listen, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	errs := make(chan error, 1)
	go func() { logger.Info("listening", "address", cfg.Listen); errs <- server.ListenAndServe() }()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case sig := <-signals:
		logger.Info("shutdown", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	case err := <-errs:
		if err == http.ErrServerClosed {
			return nil
		}
		return fmt.Errorf("serve: %w", err)
	}
}
