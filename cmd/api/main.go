package main

import (
	"time"

	"github.com/moizusmancs/gosocial/internal/config"
	"github.com/moizusmancs/gosocial/internal/domain"
	"github.com/moizusmancs/gosocial/internal/platform/cache"
	"github.com/moizusmancs/gosocial/internal/platform/db"
	"github.com/moizusmancs/gosocial/internal/platform/password"
	"github.com/moizusmancs/gosocial/internal/platform/ratelimiter"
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

	var userCache cache.Store[domain.User] = cache.NoopStore[domain.User]{}
	if cfg.Redis.Enabled {
		rdb := cache.NewClient(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
		defer rdb.Close()
		userCache = cache.NewRedisStore[domain.User](rdb, "user", time.Minute)
		logger.Info("redis cache enabled")
	}

	rateLimiter := ratelimiter.NewFixedWindow(cfg.RateLimit.RequestsPerWindow, cfg.RateLimit.Window)

	hasher := password.NewBcryptHasher()
	



}