package main

import (
	"github.com/moizusmancs/social/internal/config"
	"github.com/moizusmancs/social/internal/platform/cache"
	"github.com/moizusmancs/social/internal/platform/db"
	"go.uber.org/zap"
)

const version = "1.0.0"

func main(){
	cfg := config.Load()

	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	if err := cfg.RequireSecureDefaults(); err != nil {
		logger.Fatal(err)
	}

	sqlDB, err := db.New(cfg.DB.Addr, cfg.DB.MaxOpenConns, cfg.DB.MaxIdleConns, cfg.DB.MaxIdleTime)
	if err != nil {
		logger.Fatal(err)
	}

	defer sqlDB.Close()
	logger.Info("database connection pool established")

	var userCache cache.Store[string] = cache.NoopStore[string]{}



}