package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vida/api"
	"vida/config"
	"vida/workers"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()
	log.Printf("Starting %s in %s mode", cfg.AppName, cfg.AppEnv)

	// Start RabbitMQ workers in a goroutine
	go func() {
		if err := workers.StartWorkers(); err != nil {
			log.Fatalf("Failed to start workers: %v", err)
		}
	}()

	// Give workers time to initialize
	time.Sleep(2 * time.Second)

	// Setup API routes
	handler := api.NewHandler()
	router := api.SetupRoutes(handler)

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
