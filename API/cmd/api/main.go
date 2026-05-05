package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	docs "wex-challenge/API/docs"
	"wex-challenge/API/internal/config"
	"wex-challenge/API/internal/domain"
	"wex-challenge/API/internal/httpapi"
	"wex-challenge/API/internal/repository"
	"wex-challenge/API/internal/service"
	"wex-challenge/API/internal/treasury"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(cfg.SQLitePath), 0o755); err != nil {
		log.Fatalf("create sqlite folder: %v", err)
	}

	db, err := gorm.Open(sqlite.Open(cfg.SQLitePath), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("db handle: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	if err := db.AutoMigrate(&domain.Purchase{}); err != nil {
		log.Fatalf("migrate schema: %v", err)
	}

	repo := repository.NewPurchaseRepository(db)
	treasuryClient := treasury.NewClient(&http.Client{Timeout: cfg.HTTPClientTimeout}, cfg.TreasuryRatesURL)
	purchaseService := service.NewPurchaseService(repo, treasuryClient)
	handler := httpapi.NewHandler(purchaseService)
	docs.SwaggerInfo.Host = fmt.Sprintf("localhost:%s", cfg.AppPort)

	router := middleware.RequestID(
		httpapi.BasicAuth(cfg.AuthUser, cfg.AuthPassword)(
			httpapi.SecurityHeaders(handler.Routes()),
		),
	)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		log.Printf("API listening on :%s", cfg.AppPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("server gracefully stopped")
}
