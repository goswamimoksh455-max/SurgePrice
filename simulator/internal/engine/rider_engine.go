// FILE: simulator/internal/engine/rider_engine.go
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

type RiderEngine struct {
	cfg          *config.Config
	producer     *kafka.Producer
	city         *geo.City
	driverEngine *DriverEngine
	wg           sync.WaitGroup
}

func NewRiderEngine(cfg *config.Config, producer *kafka.Producer, city *geo.City, de *DriverEngine) *RiderEngine {
	return &RiderEngine{cfg: cfg, producer: producer, city: city, driverEngine: de}
}

func (e *RiderEngine) Start(ctx context.Context) {
	log.Printf("👤 Starting rider engine...")

	numWorkers := 50
	requestCh := make(chan struct{}, numWorkers*2)

	for i := 0; i < numWorkers; i++ {
		e.wg.Add(1)
		go func(id int) {
			defer e.wg.Done()
			e.requestWorker(ctx, requestCh, id)
		}(i)
	}

	// BUG-06 fix: use sync.Once to prevent double-close of channel
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer close(requestCh)
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			now := time.Now()
			dm := geo.GetTimeDemandMultiplier(now)
			interval := time.Duration(float64(e.cfg.RideRequestRate) / (dm * e.cfg.SimulationSpeed))
			if interval < 5*time.Millisecond {
				interval = 5 * time.Millisecond
			}
			jitter := time.Duration(float64(interval) * (0.7 + rand.Float64()*0.6))

			select {
			case <-ctx.Done():
				return
			case <-time.After(jitter):
			}

			select {
			case requestCh <- struct{}{}:
			case <-ctx.Done():
				return
			default:
			}
		}
	}()

	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		e.sessionSimulator(ctx)
	}()
}

// Wait blocks until all rider engine goroutines have exited.
// BUG-07 fix: exposes WaitGroup so main can cleanly shut down.
func (e *RiderEngine) Wait() {
	e.wg.Wait()
}

func (e *RiderEngine) requestWorker(ctx context.Context, ch <-chan struct{}, workerID int) {
	counter := 0
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ch:
			if !ok {
				return
			}
			counter++
			riderID := fmt.Sprintf("rider_w%d_%06d", workerID, counter)
			e.generateRideRequest(ctx, riderID)
		}
	}
}

func (e *RiderEngine) generateRideRequest(ctx context.Context, riderID string) {
	now := time.Now()
	pickupLat, pickupLng := e.city.GenerateWeightedPickupLocation(now)
	dropoffLat, dropoffLng := e.city.GenerateDropoffLocation(pickupLat, pickupLng)
	h3Cell := geo.LatLngToH3(pickupLat, pickupLng, e.cfg.H3Resolution)
	distance := geo.HaversineDistance(pickupLat, pickupLng, dropoffLat, dropoffLng)

	rideType := "standard"
	r := rand.Float64()
	if r < 0.15 {
		rideType = "premium"
	} else if r < 0.30 {
		rideType = "pool"
	}

	pickupZone := classifyZone(pickupLat, pickupLng)
	dropoffZone := classifyZone(dropoffLat, dropoffLng)
	isAirport := pickupZone == "airport" || dropoffZone == "airport"
	requestID := uuid.New().String()

	rideRequest := models.RideRequestEvent{
		EventID:         requestID,
		EventType:       "ride_request",
		Timestamp:       now.UnixMilli(),
		RiderID:         riderID,
		PickupLat:       pickupLat,
		PickupLng:       pickupLng,
		DropoffLat:      dropoffLat,
		DropoffLng:      dropoffLng,
		H3CellID:        h3Cell,
		RideType:        rideType,
		EstDistance:      distance,
		PickupZoneType:  pickupZone,
		DropoffZoneType: dropoffZone,
		IsAirportRide:   isAirport,
	}
	_ = e.producer.SendEvent(ctx, e.cfg.RideRequestsTopic, h3Cell, rideRequest)

	riderContext := e.generateRiderContext(riderID, requestID, h3Cell, now)
	e.producer.SendEventAsync(ctx, "rider-context", h3Cell, riderContext)

	tripDurationSec := int64(distance / 30.0 * 3600)
	if tripDurationSec < 120 {
		tripDurationSec = 120
	}

	// BUG-11 fix: estimate local surge from supply count in the cell
	supply := e.driverEngine.GetSupplyInCell(h3Cell)
	dm := geo.GetTimeDemandMultiplier(now)
	estimatedSurge := estimateLocalSurge(dm, supply)

	driver := e.driverEngine.AssignTrip(pickupLat, pickupLng, tripDurationSec)
	if driver != nil {
		go e.scheduleCompletion(ctx, driver, riderID, rideRequest, h3Cell, distance, tripDurationSec, estimatedSurge)
	}
}

// estimateLocalSurge produces a rough surge multiplier from demand pressure and supply.
func estimateLocalSurge(demandMultiplier float64, supply int) float64 {
	if supply <= 0 {
		return math.Min(5.0, 1.0+demandMultiplier*0.5)
	}
	ratio := demandMultiplier / math.Max(float64(supply)*0.1, 0.1)
	if ratio <= 0.8 {
		return 1.0
	}
	surge := 1.0 + (ratio-0.8)*0.43
	return math.Max(1.0, math.Min(5.0, math.Round(surge*10)/10))
}

func (e *RiderEngine) scheduleCompletion(ctx context.Context, driver *models.Driver, riderID string, req models.RideRequestEvent, h3Cell string, distance float64, dur int64, surge float64) {
	scaled := time.Duration(float64(dur) * float64(time.Second) / e.cfg.SimulationSpeed)
	if scaled > 10*time.Minute {
		scaled = 10 * time.Minute
	}
	timer := time.NewTimer(scaled)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return
	case <-timer.C:
		baseFare := 2.50 + distance*1.75
		comp := models.RideCompletionEvent{
			EventID:      uuid.New().String(),
			EventType:    "ride_completion",
			Timestamp:    models.NowMillis(),
			RideID:       req.EventID,
			DriverID:     driver.ID,
			RiderID:      riderID,
			PickupLat:    req.PickupLat,
			PickupLng:    req.PickupLng,
			DropoffLat:   req.DropoffLat,
			DropoffLng:   req.DropoffLng,
			H3CellID:     h3Cell,
			Duration:     dur,
			Distance:     distance,
			BaseFare:     baseFare,
			SurgeApplied: surge,
			TotalFare:    baseFare * surge,
		}
		e.producer.SendEventAsync(ctx, "ride-completions", h3Cell, comp)
	}
}

func (e *RiderEngine) generateRiderContext(riderID, requestID, h3Cell string, now time.Time) models.RiderContextEvent {
	hour := now.Hour()
	batteryPct := generateBatteryPercentage(hour)
	deviceOS, deviceModel := generateDevice()
	sessionDuration := generateSessionDuration()
	lifetimeRides, avgMonthly, riderTier := generateRiderHistory()

	priceChecks := 0
	surgeViews := 0
	prevDeclines := 0
	if sessionDuration > 60 {
		priceChecks = rand.Intn(3) + 1
	}
	if sessionDuration > 120 {
		surgeViews = rand.Intn(4)
		prevDeclines = rand.Intn(2)
	}

	return models.RiderContextEvent{
		EventID:            uuid.New().String(),
		EventType:          "rider_context",
		Timestamp:          now.UnixMilli(),
		RiderID:            riderID,
		RequestID:          requestID,
		H3CellID:           h3Cell,
		BatteryPct:         batteryPct,
		IsCharging:         batteryPct < 30 && rand.Float64() < 0.15,
		DeviceOS:           deviceOS,
		DeviceModel:        deviceModel,
		AppVersion:         fmt.Sprintf("4.2.%d", rand.Intn(10)),
		NetworkType:        generateNetworkType(),
		ScreenBrightness:   30 + rand.Intn(70),
		SessionDurationSec: sessionDuration,
		PriceChecks:        priceChecks,
		SurgeViewCount:     surgeViews,
		PreviousDeclines:   prevDeclines,
		LifetimeRides:      lifetimeRides,
		AvgMonthlyRides:    avgMonthly,
		AvgAcceptedSurge:   1.0 + rand.Float64()*1.5,
		MaxAcceptedSurge:   2.0 + rand.Float64()*2.0,
		LastRideHoursAgo:   rand.Float64() * 72,
		CancellationRate:   rand.Float64() * 0.15,
		RiderTier:          riderTier,
		IsReturnTrip:       rand.Float64() < 0.15,
		IsRecurringRoute:   rand.Float64() < 0.20,
		BookingLeadTime:    sessionDuration,
		TimeToDestUrgency:  classifyUrgency(hour, batteryPct, sessionDuration),
	}
}

func (e *RiderEngine) sessionSimulator(ctx context.Context) {
	log.Println("📱 Starting session simulator...")
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			lat, lng := e.city.GenerateWeightedPickupLocation(time.Now())
			h3Cell := geo.LatLngToH3(lat, lng, e.cfg.H3Resolution)
			ev := models.RiderSessionEvent{
				EventID:     uuid.New().String(),
				EventType:   "rider_session",
				Timestamp:   models.NowMillis(),
				RiderID:     fmt.Sprintf("sess_%s", uuid.New().String()[:8]),
				SessionID:   uuid.New().String(),
				H3CellID:    h3Cell,
				Action:      "price_check",
				BatteryPct:  generateBatteryPercentage(time.Now().Hour()),
				ScreenState: "surge_screen",
			}
			e.producer.SendEventAsync(ctx, "rider-sessions", h3Cell, ev)
		}
	}
}

// ── Helper functions ──

func generateBatteryPercentage(hour int) int {
	var mean, stddev float64
	switch {
	case hour < 6:
		mean, stddev = 25, 20
	case hour < 10:
		mean, stddev = 75, 20
	case hour < 14:
		mean, stddev = 55, 20
	case hour < 18:
		mean, stddev = 45, 22
	case hour < 22:
		mean, stddev = 35, 22
	default:
		mean, stddev = 28, 20
	}
	b := int(rand.NormFloat64()*stddev + mean)
	if rand.Float64() < 0.05 {
		b = 3 + rand.Intn(7)
	}
	if b < 1 {
		b = 1
	}
	if b > 100 {
		b = 100
	}
	return b
}

func generateDevice() (string, string) {
	ios := []string{"iPhone 15 Pro Max", "iPhone 15 Pro", "iPhone 15", "iPhone 14 Pro", "iPhone 13", "iPhone SE"}
	android := []string{"Pixel 8 Pro", "Pixel 8", "Samsung Galaxy S24", "Samsung Galaxy S23", "Samsung Galaxy A54"}
	if rand.Float64() < 0.55 {
		return "ios", ios[rand.Intn(len(ios))]
	}
	return "android", android[rand.Intn(len(android))]
}

func generateNetworkType() string {
	r := rand.Float64()
	if r < 0.30 {
		return "wifi"
	} else if r < 0.60 {
		return "5g"
	} else if r < 0.90 {
		return "4g"
	}
	return "3g"
}

func generateSessionDuration() int {
	if rand.Float64() < 0.60 {
		return 10 + rand.Intn(30)
	}
	return 60 + rand.Intn(240)
}

func generateRiderHistory() (int, float64, string) {
	r := rand.Float64()
	switch {
	case r < 0.20:
		rides := rand.Intn(5)
		return rides, float64(rides) / 3.0, "new"
	case r < 0.50:
		rides := 5 + rand.Intn(25)
		return rides, float64(rides) / 12.0, "regular"
	case r < 0.85:
		rides := 30 + rand.Intn(170)
		return rides, float64(rides) / 24.0, "frequent"
	default:
		rides := 200 + rand.Intn(800)
		return rides, float64(rides) / 36.0, "vip"
	}
}

func classifyUrgency(hour, batteryPct, sessionDuration int) string {
	score := 0.0
	if batteryPct < 10 {
		score += 3.0
	} else if batteryPct < 20 {
		score += 2.0
	} else if batteryPct < 30 {
		score += 1.0
	}
	if hour >= 23 || hour < 4 {
		score += 2.0
	}
	if sessionDuration < 20 {
		score += 1.0
	}
	switch {
	case score >= 4.0:
		return "critical"
	case score >= 2.5:
		return "urgent"
	case score >= 1.0:
		return "normal"
	default:
		return "flexible"
	}
}

func classifyZone(lat, lng float64) string {
	if geo.HaversineDistance(lat, lng, 40.6413, -73.7781) < 2.0 {
		return "airport"
	}
	if geo.HaversineDistance(lat, lng, 40.7769, -73.8740) < 1.5 {
		return "airport"
	}
	if geo.HaversineDistance(lat, lng, 40.7074, -74.0113) < 0.5 {
		return "commercial"
	}
	if geo.HaversineDistance(lat, lng, 40.7580, -73.9855) < 0.5 {
		return "commercial"
	}
	if geo.HaversineDistance(lat, lng, 40.7265, -73.9815) < 0.4 {
		return "nightlife"
	}
	if lat > 40.77 {
		return "residential"
	}
	return "mixed"
}
