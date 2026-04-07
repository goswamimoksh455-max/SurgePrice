// FILE: simulator/internal/config/config.go
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	KafkaBrokers        []string
	RideRequestsTopic   string
	DriverLocationTopic string
	DriverStatusTopic   string

	NumDrivers           int
	CityName             string
	CityLat              float64
	CityLng              float64
	CityRadiusKm         float64
	H3Resolution         int

	DriverUpdateInterval time.Duration
	RideRequestRate      time.Duration
	SimulationSpeed      float64

	EnableRushHour bool
	EnableHotspots bool
	EnableWeather  bool

	MetricsPort string
}

func LoadConfig() *Config {
	return &Config{
		KafkaBrokers:        getEnvSlice("KAFKA_BROKERS", []string{"localhost:29092"}),
		RideRequestsTopic:   getEnv("RIDE_REQUESTS_TOPIC", "ride-requests"),
		DriverLocationTopic: getEnv("DRIVER_LOCATION_TOPIC", "driver-locations"),
		DriverStatusTopic:   getEnv("DRIVER_STATUS_TOPIC", "driver-status"),

		NumDrivers:   getEnvInt("NUM_DRIVERS", 5000),
		CityName:     getEnv("CITY_NAME", "manhattan"),
		CityLat:      getEnvFloat("CITY_LAT", 40.7589),
		CityLng:      getEnvFloat("CITY_LNG", -73.9851),
		CityRadiusKm: getEnvFloat("CITY_RADIUS_KM", 8.0),
		H3Resolution: getEnvInt("H3_RESOLUTION", 8),

		DriverUpdateInterval: time.Duration(getEnvInt("DRIVER_UPDATE_MS", 3000)) * time.Millisecond,
		RideRequestRate:      time.Duration(getEnvInt("RIDE_REQUEST_MS", 50)) * time.Millisecond,
		SimulationSpeed:      getEnvFloat("SIM_SPEED", 1.0),

		EnableRushHour: getEnvBool("ENABLE_RUSH_HOUR", true),
		EnableHotspots: getEnvBool("ENABLE_HOTSPOTS", true),
		EnableWeather:  getEnvBool("ENABLE_WEATHER", true),

		MetricsPort: getEnv("METRICS_PORT", ":2112"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func getEnvSlice(key string, fallback []string) []string {
	if v := os.Getenv(key); v != "" {
		parts := strings.Split(v, ",")
		result := make([]string, 0, len(parts))
		for _, p := range parts {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return fallback
}
