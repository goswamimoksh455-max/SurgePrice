// FILE: simulator/internal/engine/weather_engine.go
package engine

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/atlasride/simulator/internal/config"
	"github.com/atlasride/simulator/internal/geo"
	"github.com/atlasride/simulator/internal/kafka"
	"github.com/atlasride/simulator/internal/models"
	"github.com/google/uuid"
)

type WeatherEngine struct {
	cfg         *config.Config
	producer    *kafka.Producer
	city        *geo.City
	currentBase models.WeatherCondition
	mu          sync.RWMutex // BUG-09 fix: protect currentBase
}

func NewWeatherEngine(cfg *config.Config, producer *kafka.Producer, city *geo.City) *WeatherEngine {
	return &WeatherEngine{cfg: cfg, producer: producer, city: city, currentBase: models.WeatherClear}
}

func (e *WeatherEngine) Start(ctx context.Context) {
	log.Println("🌧️  Starting Weather Engine...")
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	go e.transitionLoop(ctx)

	for {
		select {
		case <-ctx.Done():
			log.Println("🌧️  Weather Engine stopped")
			return
		case <-ticker.C:
			e.emitWeatherUpdates(ctx)
		}
	}
}

func (e *WeatherEngine) transitionLoop(ctx context.Context) {
	for {
		wait := time.Duration(10+rand.Intn(20)) * time.Minute
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
			e.transitionWeather(ctx)
		}
	}
}

func (e *WeatherEngine) getCurrentBase() models.WeatherCondition {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.currentBase
}

func (e *WeatherEngine) setCurrentBase(c models.WeatherCondition) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.currentBase = c
}

func (e *WeatherEngine) transitionWeather(ctx context.Context) {
	type trans struct {
		cond models.WeatherCondition
		prob float64
	}

	tbl := map[models.WeatherCondition][]trans{
		models.WeatherClear:     {{models.WeatherClear, 0.65}, {models.WeatherCloudy, 0.25}, {models.WeatherFog, 0.05}, {models.WeatherHeatWave, 0.03}, {models.WeatherFreezing, 0.02}},
		models.WeatherCloudy:    {{models.WeatherClear, 0.20}, {models.WeatherCloudy, 0.35}, {models.WeatherLightRain, 0.30}, {models.WeatherFog, 0.05}, {models.WeatherSnow, 0.05}, {models.WeatherHeatWave, 0.03}, {models.WeatherFreezing, 0.02}},
		models.WeatherLightRain: {{models.WeatherCloudy, 0.25}, {models.WeatherLightRain, 0.40}, {models.WeatherHeavyRain, 0.25}, {models.WeatherStorm, 0.05}, {models.WeatherSnow, 0.05}},
		models.WeatherHeavyRain: {{models.WeatherLightRain, 0.35}, {models.WeatherHeavyRain, 0.35}, {models.WeatherStorm, 0.20}, {models.WeatherCloudy, 0.10}},
		models.WeatherStorm:     {{models.WeatherHeavyRain, 0.45}, {models.WeatherStorm, 0.30}, {models.WeatherLightRain, 0.20}, {models.WeatherCloudy, 0.05}},
		models.WeatherFog:       {{models.WeatherFog, 0.35}, {models.WeatherCloudy, 0.35}, {models.WeatherClear, 0.20}, {models.WeatherLightRain, 0.10}},
		models.WeatherSnow:      {{models.WeatherSnow, 0.40}, {models.WeatherLightRain, 0.15}, {models.WeatherCloudy, 0.25}, {models.WeatherFreezing, 0.15}, {models.WeatherClear, 0.05}},
		models.WeatherHeatWave:  {{models.WeatherHeatWave, 0.40}, {models.WeatherClear, 0.30}, {models.WeatherCloudy, 0.20}, {models.WeatherStorm, 0.10}},
		models.WeatherFreezing:  {{models.WeatherFreezing, 0.35}, {models.WeatherSnow, 0.30}, {models.WeatherCloudy, 0.20}, {models.WeatherClear, 0.15}},
	}

	current := e.getCurrentBase()
	possibles := tbl[current]
	if possibles == nil {
		e.setCurrentBase(models.WeatherClear)
		return
	}

	r := rand.Float64()
	cum := 0.0
	for _, t := range possibles {
		cum += t.prob
		if r <= cum {
			if t.cond != current {
				log.Printf("🌦️  Weather: %s → %s", current, t.cond)
				e.setCurrentBase(t.cond)
				if t.cond == models.WeatherStorm || t.cond == models.WeatherHeavyRain || t.cond == models.WeatherSnow {
					e.emitAlert(ctx, t.cond)
				}
			}
			return
		}
	}
}

func (e *WeatherEngine) emitWeatherUpdates(ctx context.Context) {
	now := models.NowMillis()
	centerCell := geo.LatLngToH3(e.cfg.CityLat, e.cfg.CityLng, 7)
	cells := geo.GetH3Neighbors(centerCell, 3)
	condition := e.getCurrentBase()

	for _, cellR7 := range cells {
		lat, lng := geo.H3ToLatLng(cellR7)
		cellR8 := geo.LatLngToH3(lat, lng, 8)
		severity := models.WeatherSeverityMap[condition]
		temp, humidity, wind, vis, rain, snow := e.genValues(condition)

		risk := "normal"
		if severity > 0.7 {
			risk = "dangerous"
		} else if severity > 0.4 {
			risk = "hazardous"
		} else if severity > 0.15 {
			risk = "caution"
		}

		ev := models.WeatherEvent{
			EventID:      uuid.New().String(),
			EventType:    "weather_update",
			Timestamp:    now,
			H3CellID:     cellR8,
			Lat:          lat,
			Lng:          lng,
			Temperature:  temp,
			FeelsLike:    temp - wind*0.3,
			Humidity:     humidity,
			WindSpeedKmh: wind,
			WindGustKmh:  wind * (1.0 + rand.Float64()*0.5),
			VisibilityKm: vis,
			Condition:    string(condition),
			RainMmH:      rain,
			SnowMmH:      snow,
			Severity:     severity,
			DrivingRisk:  risk,
		}
		e.producer.SendEventAsync(ctx, "weather-updates", cellR8, ev)
	}
}

func (e *WeatherEngine) genValues(c models.WeatherCondition) (temp float64, hum int, wind, vis, rain, snow float64) {
	hour := time.Now().Hour()
	baseT := 15.0 + 8.0*math.Sin(float64(hour-6)*math.Pi/12.0)
	switch c {
	case models.WeatherClear:
		return baseT + rand.Float64()*3, 30 + rand.Intn(20), 5 + rand.Float64()*10, 15 + rand.Float64()*5, 0, 0
	case models.WeatherCloudy:
		return baseT - 2, 50 + rand.Intn(20), 10 + rand.Float64()*15, 10 + rand.Float64()*5, 0, 0
	case models.WeatherLightRain:
		return baseT - 3, 70 + rand.Intn(20), 15 + rand.Float64()*15, 5 + rand.Float64()*5, 1 + rand.Float64()*3, 0
	case models.WeatherHeavyRain:
		return baseT - 5, 85 + rand.Intn(15), 25 + rand.Float64()*20, 2 + rand.Float64()*3, 5 + rand.Float64()*15, 0
	case models.WeatherStorm:
		return baseT - 7, 90 + rand.Intn(10), 40 + rand.Float64()*30, 0.5 + rand.Float64()*2, 15 + rand.Float64()*30, 0
	case models.WeatherSnow:
		return -5 + rand.Float64()*5, 70 + rand.Intn(20), 15 + rand.Float64()*20, 1 + rand.Float64()*3, 0, 2 + rand.Float64()*8
	case models.WeatherFog:
		return baseT - 3, 90 + rand.Intn(10), 3 + rand.Float64()*5, 0.2 + rand.Float64()*1.0, 0, 0
	case models.WeatherHeatWave:
		return 35 + rand.Float64()*5, 30 + rand.Intn(20), 5 + rand.Float64()*10, 12 + rand.Float64()*5, 0, 0
	case models.WeatherFreezing:
		return -10 + rand.Float64()*5, 60 + rand.Intn(20), 20 + rand.Float64()*15, 3 + rand.Float64()*5, 0, 0.5 + rand.Float64()*2
	default:
		return baseT, 50, 10, 10, 0, 0
	}
}

func (e *WeatherEngine) emitAlert(ctx context.Context, c models.WeatherCondition) {
	centerCell := geo.LatLngToH3(e.cfg.CityLat, e.cfg.CityLng, 8)
	cells := geo.GetH3Neighbors(centerCell, 5)
	alert := models.WeatherAlertEvent{
		EventID:       uuid.New().String(),
		EventType:     "weather_alert",
		Timestamp:     models.NowMillis(),
		AlertType:     string(c),
		Severity:      "warning",
		AffectedCells: cells,
		StartsAt:      models.NowMillis(),
		EndsAt:        models.NowMillis() + 3600000,
		Message:       fmt.Sprintf("Weather alert: %s conditions detected", c),
	}
	_ = e.producer.SendEvent(ctx, "weather-alerts", centerCell, alert)
	log.Printf("⚠️  Weather Alert: %s", c)
}
