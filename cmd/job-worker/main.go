package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sudosantos27/go-job-worker/internal/httpapi"
	"github.com/sudosantos27/go-job-worker/internal/queue"
	"github.com/sudosantos27/go-job-worker/internal/storage"
)

func main() {
	// 1. Basic configuration
	port := ":8080"
	log.Printf("Starting Job Worker Service on port %s...", port)

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 2. Component initialization
	repo := storage.NewInMemoryRepository()
	dispatcher := queue.NewDispatcher(repo, 5) // 5 workers

	// Start workers
	dispatcher.Start(ctx)
	defer dispatcher.Stop()

	// 3. HTTP Server initialization
	server := httpapi.NewServer(repo, dispatcher)

	// 4. Start server
	srv := &http.Server{
		Addr:         port,
		Handler:      server.Handler(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Channel to listen for interrupt signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error starting server: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down server...")

	// Shutdown HTTP server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	// Cancel context to stop workers
	cancel()
	dispatcher.Stop()

	log.Println("Server exited properly")
}
