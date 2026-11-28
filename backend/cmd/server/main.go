// Command server runs the Kartago API server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/dulizhan/gocart/internal/api"
	"github.com/dulizhan/gocart/internal/config"
	"github.com/dulizhan/gocart/internal/database"
	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	// Vercel runs this binary as the long-running Go server and injects
	// PORT; local dev keeps SERVER_PORT (8080).
	port := os.Getenv("PORT")
	if port == "" {
		port = fmt.Sprintf("%d", cfg.ServerPort)
	}

	// Serverless boots must stay under Vercel's 30s startup probe, so
	// serverless deploys set SKIP_MIGRATE=1 (schema is provisioned
	// out-of-band); local dev keeps boot-time AutoMigrate.
	skipMigrate := os.Getenv("SKIP_MIGRATE") == "1"
	var db *gorm.DB
	var err error
	if skipMigrate {
		db, err = database.Open(cfg)
	} else {
		db, err = database.Connect(cfg)
	}
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if err := database.Seed(db); err != nil {
		log.Fatalf("seed: %v", err)
	}

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	// product/category images and admin-uploaded media
	r.Static("/uploads", cfg.UploadDir)
	// studio seed stores case covers as /covers/<cat>.svg
	r.Static("/covers", filepath.Join(cfg.UploadDir, "covers"))

	api.Register(r, db, cfg)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	go func() {
		log.Printf("Kartago server listening on :%d", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("bye")
}
