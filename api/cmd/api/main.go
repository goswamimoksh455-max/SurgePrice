// FILE: api/cmd/api/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/atlasride/api/internal/cache"
	"github.com/atlasride/api/internal/handlers"
	"github.com/atlasride/api/internal/middleware"
)

func main() {
	log.Println("🚀 Starting AtlasRide API Server...")

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisClient := cache.NewRedisClient(redisAddr)
	defer redisClient.Close()

	surgeHandler := handlers.NewSurgeHandler(redisClient)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/surge", surgeHandler.GetSurge)
	mux.HandleFunc("GET /api/v1/surge/area", surgeHandler.GetSurgeArea)
	mux.HandleFunc("GET /api/v1/surge/top", surgeHandler.GetTopSurgeCells)
	mux.HandleFunc("GET /api/v1/health", surgeHandler.Health)

	limiter := middleware.NewRateLimiter(100, time.Minute)
	handler := limiter.Middleware(corsMiddleware(mux))

	server := &http.Server{
		Addr:         ":8085",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down API...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()

	log.Printf("📡 API on :8085")
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
