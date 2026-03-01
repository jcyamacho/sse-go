package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jcyamacho/sse-go/internal/config"
	"github.com/jcyamacho/sse-go/internal/market"
	"github.com/jcyamacho/sse-go/internal/sse"
	"github.com/jcyamacho/sse-go/internal/web"
)

func main() {
	cfg := config.FromEnv()
	hub := sse.NewHub(10)
	simulator := market.NewDefaultSimulator()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go simulator.Run(ctx, func(quote market.Quote) {
		event, err := sse.QuoteToEvent(quote)
		if err != nil {
			log.Printf("failed to encode quote event: %v", err)
			return
		}
		hub.Publish(event)
	})

	mux := http.NewServeMux()
	web.RegisterRoutes(mux)
	sse.RegisterRoutes(mux, hub)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("server shutdown failed: %v", err)
		}
	}()

	log.Printf("Server is running on http://localhost:%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
