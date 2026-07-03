package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"user-api/internal/config"
	"user-api/internal/database"
	"user-api/internal/product"
	"user-api/internal/routes"
	"user-api/internal/user"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	// database.Connect now returns *pgxpool.Pool instead of *mongo.Database.
	// Everything below this line is identical in shape to the Mongo version.
	pool, closePool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	defer closePool()

	// Wire the User module: repository → service → handler.
	// No EnsureIndexes call needed — indexes are declared in schema.sql
	// and created once when you run that file against your database.
	userRepo := user.NewRepository(pool)
	userService := user.NewService(userRepo, cfg.JWTSecret, cfg.AccessTokenTTL)
	userHandler := user.NewHandler(userService)

	// Future modules plug in here exactly like this:
	productRepo := product.NewRepository(pool)
	productService := product.NewService(productRepo, cfg.JWTSecret, cfg.AccessTokenTTL)
	productHandler := product.NewHandler(productService)

	router := routes.New(routes.Dependencies{
		JWTSecret:      cfg.JWTSecret,
		UserHandler:    userHandler,
		ProductHandler: productHandler,
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server starting on :%s (env=%s)", cfg.Port, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server stopped")
}
