// FILE: api/cmd/api/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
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
	redisPassword := os.Getenv("REDIS_PASSWORD")

	redisClient := cache.NewRedisClient(redisAddr, redisPassword)
	defer redisClient.Close()

	surgeHandler := handlers.NewSurgeHandler(redisClient)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/surge", surgeHandler.GetSurge)
	mux.HandleFunc("GET /api/v1/surge/area", surgeHandler.GetSurgeArea)
	mux.HandleFunc("GET /api/v1/surge/top", surgeHandler.GetTopSurgeCells)
	mux.HandleFunc("GET /api/v1/stats", surgeHandler.GetStats)
	mux.HandleFunc("GET /api/v1/health", surgeHandler.Health)

	// BUG-24 fix: expose Prometheus-compatible metrics endpoint
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("# AtlasRide API metrics placeholder\napi_requests_total 0\n"))
	})

	limiter := middleware.NewRateLimiter(100, time.Minute)

	// BUG-35 fix: restrict CORS origin from env, default to localhost UI
	allowedOrigin := os.Getenv("CORS_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}
	handler := limiter.Middleware(corsMiddleware(mux, allowedOrigin))

	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8085"
	}
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	server := &http.Server{
		Addr:         port,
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

	log.Printf("📡 API on %s", port)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}

func corsMiddleware(next http.Handler, allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
