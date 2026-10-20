package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/GhandyP/43-negotiation-preparation/internal/agent"
	"github.com/GhandyP/43-negotiation-preparation/internal/config"
	httpapi "github.com/GhandyP/43-negotiation-preparation/internal/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	service := newNegotiationService(os.Getenv("GOOGLE_API_KEY"), os.Getenv("GEMINI_MODEL"))
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewHandlerWithService(service),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server failed: %v", err)
	}
}

func newNegotiationService(apiKey, modelName string) *agent.Service {
	if strings.TrimSpace(apiKey) == "" || strings.TrimSpace(modelName) == "" {
		return nil
	}
	generator, err := agent.NewGeminiGenerator(context.Background(), apiKey, modelName)
	if err != nil {
		log.Print("negotiation provider initialization failed; API generation remains unavailable")
		return nil
	}
	return agent.NewService(generator)
}
