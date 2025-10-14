package main

import (
	"log"
	"net/http"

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

	srv := &http.Server{Addr: ":8000", Handler: r}
	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
