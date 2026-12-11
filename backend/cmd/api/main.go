package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/email"
	"github.com/tylosolution/platform/internal/logger"
	"github.com/tylosolution/platform/internal/server"
	"github.com/tylosolution/platform/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	log := logger.New(cfg.AppEnv)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var store database.Store
	if cfg.DatabaseURL != "" {
		pool, err := database.ConnectPool(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Error("database_connection_failed", "error", err.Error())
			os.Exit(1)
		}
		defer pool.Close()

		if err := database.RunMigrations(ctx, pool); err != nil {
			log.Error("database_migration_failed", "error", err.Error())
			os.Exit(1)
		}
		store = database.NewPgStore(pool)
		log.Info("database_connected_and_migrated")
	} else if cfg.AllowInMemoryDev && cfg.AppEnv == "development" {
		log.Warn("using_in_memory_dev_store_no_database_url")
		store = database.NewMemStore()
	} else {
		log.Error("DATABASE_URL is required (set ALLOW_IN_MEMORY_DEV=true only for local UI preview)")
		os.Exit(1)
	}

	stor, err := storage.NewAdapter(cfg)
	if err != nil {
		log.Error("storage_init_failed", "error", err.Error())
		os.Exit(1)
	}
	mailSender := email.NewAdapter(cfg, log)
	app := server.NewApp(cfg, log, store, stor, mailSender)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("tylosolution_api_listening", "port", cfg.Port, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http_server_error", "error", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	_ = srv.Shutdown(shutCtx)
	log.Info("tylosolution_api_shutdown_complete")
}
