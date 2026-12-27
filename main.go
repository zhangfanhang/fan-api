package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhangfanhang/fan-api/internal/billing"
	"github.com/zhangfanhang/fan-api/internal/config"
	"github.com/zhangfanhang/fan-api/internal/gateway"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	log, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer log.Sync()
	admin, dsn := os.Getenv("ADMIN_KEY"), os.Getenv("DATABASE_URL")
	if len(admin) < 16 || dsn == "" {
		log.Fatal("set ADMIN_KEY (at least 16 bytes) and DATABASE_URL")
	}
	path := os.Getenv("CONFIG_FILE")
	if path == "" {
		path = "config.yaml"
	}
	models, err := config.Load(path)
	if err != nil {
		log.Fatal("check model configuration", zap.Error(err))
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Fatal("cannot connect to PostgreSQL, check DATABASE_URL")
	}
	pool, err := db.DB()
	if err != nil {
		log.Fatal("cannot open pool")
	}
	defer pool.Close()
	pool.SetMaxOpenConns(16)
	pool.SetMaxIdleConns(4)
	if db.AutoMigrate(&billing.Key{}, &billing.Call{}) != nil {
		log.Fatal("cannot migrate keys and calls tables")
	}
	gin.SetMode(gin.ReleaseMode)
	api := gateway.Server{DB: db, Admin: admin, Models: models, Log: log}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := http.Server{Addr: addr, Handler: api.Router(), ReadTimeout: 10 * time.Second, WriteTimeout: 75 * time.Second, IdleTimeout: 90 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Info("fan-api ready", zap.String("address", addr), zap.Int("models", len(models)))
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("listen failed", zap.Error(err))
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		log.Error("shutdown failed", zap.Error(err))
	}
}
