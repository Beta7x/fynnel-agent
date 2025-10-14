package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Beta7x/fynnel-agent/internal/delivery/router"
	infraRuntime "github.com/Beta7x/fynnel-agent/internal/infrastructure/runtimeinfo"
	infraSystem "github.com/Beta7x/fynnel-agent/internal/infrastructure/system"
)

func main() {
	// Build-time/runtime metadata
	info := infraRuntime.Get()
	log.Printf("Starting Stream daemon agent - %s/%s version=%s", info.OS, info.Arch, info.Version)

	// Wire dependencies (Clean Architecture composition root)
	// Create platform executor (auto-resolves by build tag)
	exec := infraSystem.NewExecutor()

	// Create router (delivery) with executor injected
	r := router.New(exec)

	server := &http.Server{Addr: ":8000", Handler: r}

	// === Graceful shutdown setup ===
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	wg := &sync.WaitGroup{}

	wg.Go(func() {
		log.Printf("HTTP/WebSocket server started on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Unexpected server error: %v", err)
		}
	})

	// === Wait for shutdown signal ===
	<-ctx.Done()
	log.Println("Shutdown signal received...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error during server shutdown: %v", err)
	}

	wg.Wait()
	log.Println("Stream daemon stopped gracefully.")
}
