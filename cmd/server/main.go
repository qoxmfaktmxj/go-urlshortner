package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"shortlink/internal/app"
	"shortlink/internal/config"
	"shortlink/internal/store"
)

func main() {
	cfg := config.Load()
	var seedOnly bool

	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP listen address")
	flag.StringVar(&cfg.BaseURL, "base-url", cfg.BaseURL, "public base URL")
	flag.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite database path")
	flag.BoolVar(&seedOnly, "seed-only", false, "seed sample data and exit")
	flag.Parse()

	logger := log.New(os.Stdout, "", log.LstdFlags)
	ctx := context.Background()

	if err := ensureParentDir(cfg.DBPath); err != nil {
		logger.Fatalf("database directory init failed: %v", err)
	}

	db, err := store.Open(cfg.DBPath)
	if err != nil {
		logger.Fatalf("database open failed: %v", err)
	}
	defer db.Close()

	repo := store.NewSQLiteStore(db)
	if err := repo.Migrate(ctx); err != nil {
		logger.Fatalf("migration failed: %v", err)
	}

	linkCount, err := repo.CountLinks(ctx)
	if err != nil {
		logger.Fatalf("count links failed: %v", err)
	}

	if linkCount == 0 || seedOnly {
		seeded, err := repo.SeedSampleData(ctx)
		if err != nil {
			logger.Fatalf("seed failed: %v", err)
		}
		logger.Printf("seed complete: %d sample link(s) added", seeded)
	}

	if seedOnly {
		return
	}

	application, err := app.New(cfg, repo, logger)
	if err != nil {
		logger.Fatalf("app init failed: %v", err)
	}

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           application,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	logger.Printf("ShortLink listening on %s", cfg.Addr)
	logger.Printf("Base URL: %s", cfg.BaseURL)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatalf("server failed: %v", err)
	}
}

func ensureParentDir(path string) error {
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
