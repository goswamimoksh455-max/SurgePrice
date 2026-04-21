// FILE: simulator/cmd/simulator/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/atlasride/simulator/internal/config"
	"github.com/atlasride/simulator/internal/engine"
	"github.com/atlasride/simulator/internal/geo"
	"github.com/atlasride/simulator/internal/kafka"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	fmt.Println(`
  ╔═══════════════════════════════════════════════╗
  ║     ATLASRIDE — FULL SURGE SIMULATOR          ║
  ║  🚗 Drivers 🌧️ Weather 🎪 Events 📱 Context  ║
  ╚═══════════════════════════════════════════════╝`)

	cfg := config.LoadConfig()
	log.Printf("📋 City: %s | Drivers: %d | Speed: %.1fx", cfg.CityName, cfg.NumDrivers, cfg.SimulationSpeed)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	topics := []string{
		cfg.RideRequestsTopic, cfg.DriverLocationTopic, cfg.DriverStatusTopic,
		"ride-completions", "rider-context", "rider-sessions",
		"weather-updates", "weather-alerts", "event-updates",
	}
	producer := kafka.NewProducer(cfg.KafkaBrokers, topics)
	defer producer.Close()

	city := geo.ManhattanCity()
	log.Printf("🏙️  City loaded with %d hotspots", len(city.Hotspots))

	driverEngine := engine.NewDriverEngine(cfg, producer, city)
	driverEngine.Initialize()

	riderEngine := engine.NewRiderEngine(cfg, producer, city, driverEngine)
	weatherEngine := engine.NewWeatherEngine(cfg, producer, city)
	eventEngine := engine.NewEventEngine(cfg, producer, city)

	// Metrics server
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		log.Printf("📊 Metrics on %s", cfg.MetricsPort)
		_ = http.ListenAndServe(cfg.MetricsPort, mux)
	}()

	log.Println("═══════════════════════════════════════")
	log.Println("🚀 STARTING ALL ENGINES")
	log.Println("═══════════════════════════════════════")

	driverEngine.Start(ctx)
	riderEngine.Start(ctx)
	go weatherEngine.Start(ctx)
	eventEngine.Start(ctx)

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				sent, bytes, errors := producer.Stats()
				dm := geo.GetTimeDemandMultiplier(time.Now())
				log.Printf("📊 Msgs: %d | Data: %s | Errors: %d | Demand×: %.2f",
					sent, formatBytes(bytes), errors, dm)
			}
		}
	}()

	sig := <-sigCh
	log.Printf("\n🛑 Signal: %v — shutting down...", sig)
	cancel()

	// BUG-07/08 fix: wait for all engines to shut down cleanly
	driverEngine.Wait()
	riderEngine.Wait()
	eventEngine.Wait()

	sent, bytes, _ := producer.Stats()
	log.Printf("📊 Final: %d msgs, %s", sent, formatBytes(bytes))
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
