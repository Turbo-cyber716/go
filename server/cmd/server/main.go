package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/Turbo-cyber716/go/server/internal/config"
	"github.com/Turbo-cyber716/go/server/internal/httpapi"
)

func main() {
	cfg := config.Load()
	logger := log.New(os.Stdout, "tcl-remote-care ", log.LstdFlags|log.LUTC)

	if cfg.JWTSecret == "" {
		logger.Fatal("JWT_SECRET is required and must contain at least 32 characters")
	}
	if len(cfg.JWTSecret) < 32 {
		logger.Fatal("JWT_SECRET must contain at least 32 characters")
	}
	if (cfg.TURNURLs == "") != (cfg.TURNSharedSecret == "") {
		logger.Fatal("TURN_URLS and TURN_SHARED_SECRET must be configured together")
	}
	if cfg.TURNSharedSecret != "" && len(cfg.TURNSharedSecret) < 32 {
		logger.Fatal("TURN_SHARED_SECRET must contain at least 32 characters")
	}
	if len(cfg.AdminAPIKey) < 32 {
		logger.Fatal("ADMIN_API_KEY must contain at least 32 characters")
	}

	var db *sql.DB
	if cfg.MySQLDSN != "" {
		var err error
		db, err = sql.Open("mysql", cfg.MySQLDSN)
		if err != nil { logger.Fatalf("open mysql: %v", err) }
		defer db.Close()
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(5 * time.Minute)
	}

	handler := httpapi.New(db, cfg.AdminAPIKey, cfg.JWTSecret, strings.Split(cfg.AllowedOrigins, ","), logger, httpapi.Options{TURNURLs: strings.Split(cfg.TURNURLs, ","), TURNSharedSecret: cfg.TURNSharedSecret, TURNCredentialTTL: cfg.TURNCredentialTTL})
	if cfg.WebStaticDir != "" {
		handler = httpapi.WithStatic(handler, cfg.WebStaticDir)
		logger.Printf("serving web assets from %s", cfg.WebStaticDir)
	}
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Printf("HTTP server listening on %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("HTTP server: %v", err)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil { logger.Printf("graceful shutdown: %v", err) }
}
