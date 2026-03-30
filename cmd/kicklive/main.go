package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"kicklive/internal/api"
	"kicklive/internal/config"
)

func main() {
	cfg := config.Load()

	srv, err := api.NewServer(cfg)
	if err != nil {
		log.Fatalf("failed to start: %v", err)
	}

	go func() {
		fmt.Printf("⚽  KickLive  →  http://localhost:%s\n", cfg.Port)
		fmt.Printf("   Admin key  →  %s\n\n", cfg.Secret)
		if err := srv.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down...")
	srv.Shutdown()
}
