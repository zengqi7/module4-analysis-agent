package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"module4-analysis-agent/internal/config"
	"module4-analysis-agent/internal/router"
	"module4-analysis-agent/internal/service"
	"module4-analysis-agent/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config-analysis.yaml"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := store.Open(ctx, store.MySQLConfig{
		Host:     cfg.MySQL.Host,
		Port:     cfg.MySQL.Port,
		User:     cfg.MySQL.User,
		Password: cfg.MySQL.Password,
		Database: cfg.MySQL.Database,
	})
	if err != nil {
		logger.Error("connect mysql", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	schemaStore := store.NewSchemaStore(db, cfg)
	if err := schemaStore.EnsureBaseSchema(ctx); err != nil {
		logger.Error("ensure schema", "error", err)
		os.Exit(1)
	}
	useView, err := schemaStore.EnsureAnalysisView(ctx)
	if err != nil {
		logger.Error("ensure analysis view", "error", err)
		os.Exit(1)
	}
	dimensionStore := store.NewDimensionStore(db)
	if err := dimensionStore.Bootstrap(ctx); err != nil {
		logger.Error("bootstrap dimensions", "error", err)
		os.Exit(1)
	}

	analysisStore := store.NewAnalysisStore(db, cfg)
	analysisStore.SetSourceMode(useView)
	if useView {
		logger.Info("analysis source ready", "mode", "view", "name", cfg.Analysis.ViewName)
	} else {
		logger.Warn("analysis source fallback enabled", "mode", "inline")
	}
	analysisService := service.NewAnalysisService(analysisStore, cfg, logger)

	h := router.BuildWithOptions(
		fmt.Sprintf(":%d", cfg.Server.Port),
		analysisService,
		router.Options{
			AdminToken:     cfg.Security.AdminToken,
			AllowAnonymous: cfg.Security.AllowAnonymous,
			RateLimit: router.RateLimitOptions{
				QueryPerMinute:  cfg.RateLimit.QueryPerMinute,
				ReportPerMinute: cfg.RateLimit.ReportPerMinute,
				ListPerMinute:   cfg.RateLimit.ListPerMinute,
			},
			Logger: logger,
		},
	)
	h.Engine.OnShutdown = append(h.Engine.OnShutdown, func(ctx context.Context) {
		if err := analysisService.Shutdown(ctx); err != nil && logger != nil {
			logger.Warn("analysis service shutdown incomplete", "error", err)
		}
	})

	h.Spin()
}
