// FILE: simulator/internal/engine/driver_engine.go
package engine

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/atlasride/simulator/internal/config"
	"github.com/atlasride/simulator/internal/geo"
	"github.com/atlasride/simulator/internal/kafka"
	"github.com/atlasride/simulator/internal/models"
	"github.com/google/uuid"
)

type DriverEngine struct {
	cfg         *config.Config
	producer    *kafka.Producer
	city        *geo.City
	drivers     []*models.Driver
	wg          sync.WaitGroup
	cellIndex   map[string][]*models.Driver
	cellIndexMu sync.RWMutex
}

func NewDriverEngine(cfg *config.Config, producer *kafka.Producer, city *geo.City) *DriverEngine {
	return &DriverEngine{
		cfg:       cfg,
		producer:  producer,
		city:      city,
		drivers:   make([]*models.Driver, 0, cfg.NumDrivers),
		cellIndex: make(map[string][]*models.Driver),
	}
}

func (e *DriverEngine) Initialize() {
	log.Printf("🚗 Initializing %d drivers...", e.cfg.NumDrivers)

	for i := 0; i < e.cfg.NumDrivers; i++ {
		lat, lng := geo.RandomPointInRadius(e.cfg.CityLat, e.cfg.CityLng, e.cfg.CityRadiusKm)
		driver := models.NewDriver(fmt.Sprintf("driver_%06d", i), lat, lng)
		h3Cell := geo.LatLngToH3(lat, lng, e.cfg.H3Resolution)
		driver.SetH3Cell(h3Cell)

		if rand.Float64() < 0.10 {
			driver.SetStatus(models.StatusOffline)
		}

		e.drivers = append(e.drivers, driver)
		e.cellIndex[h3Cell] = append(e.cellIndex[h3Cell], driver)
	}

	log.Printf("✅ %d drivers initialized across %d cells", len(e.drivers), len(e.cellIndex))
}

func (e *DriverEngine) Start(ctx context.Context) {
	log.Printf("🚀 Starting driver engine with %d goroutines...", len(e.drivers))
	for _, driver := range e.drivers {
		e.wg.Add(1)
		go e.runDriver(ctx, driver)
	}
}

func (e *DriverEngine) runDriver(ctx context.Context, driver *models.Driver) {
	defer e.wg.Done()

	ticker := time.NewTicker(e.cfg.DriverUpdateInterval)
	defer ticker.Stop()

	jitter := time.Duration(rand.Intn(int(e.cfg.DriverUpdateInterval)))
	select {
	case <-ctx.Done():
		return
	case <-time.After(jitter):
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.tickDriver(ctx, driver)
		}
	}
}

func (e *DriverEngine) tickDriver(ctx context.Context, driver *models.Driver) {
	status := driver.GetStatus()
	now := models.NowMillis()

	switch status {
	case models.StatusOffline:
		if rand.Float64() < 0.01 {
			e.transitionStatus(ctx, driver, models.StatusAvailable)
		}
		return
	case models.StatusAvailable:
		if rand.Float64() < 0.001 {
			e.transitionStatus(ctx, driver, models.StatusOffline)
			return
		}
		driver.Move(e.cfg.DriverUpdateInterval.Seconds())
	case models.StatusOnTrip:
		if now >= driver.GetTripEndAt() {
			e.transitionStatus(ctx, driver, models.StatusAvailable)
		}
		driver.Move(e.cfg.DriverUpdateInterval.Seconds())
	case models.StatusEnRoute:
		driver.Move(e.cfg.DriverUpdateInterval.Seconds())
	}

	lat, lng := driver.GetLocation()
	dist := geo.HaversineDistance(lat, lng, e.cfg.CityLat, e.cfg.CityLng)
	if dist > e.cfg.CityRadiusKm {
		driver.BounceHeading()
		driver.Move(e.cfg.DriverUpdateInterval.Seconds())
		lat, lng = driver.GetLocation()
	}

	newCell := geo.LatLngToH3(lat, lng, e.cfg.H3Resolution)
	oldCell := driver.GetH3Cell()
	if newCell != oldCell {
		e.updateCellIndex(driver, oldCell, newCell)
		driver.SetH3Cell(newCell)
	}

	snap := driver.Snapshot()

	// BUG-18 fix: populate all fields with realistic simulated values
	vehicleTypes := []string{"sedan", "suv", "compact", "premium"}
	event := models.DriverLocationEvent{
		EventID:      uuid.New().String(),
		EventType:    "driver_location",
		Timestamp:    now,
		DriverID:     driver.ID,
		Lat:          snap.Lat,
		Lng:          snap.Lng,
		H3CellID:     snap.H3Cell,
		Speed:        snap.Speed,
		Heading:      snap.Heading,
		Status:       string(snap.Status),
		VehicleType:  vehicleTypes[rand.Intn(len(vehicleTypes))],
		FuelPct:      40 + rand.Intn(60),
		DriverRating: 4.0 + rand.Float64()*1.0,
		AcceptRate:   0.70 + rand.Float64()*0.30,
		TripCountDay: rand.Intn(15),
	}

	_ = e.producer.SendEvent(ctx, e.cfg.DriverLocationTopic, snap.H3Cell, event)
}

func (e *DriverEngine) updateCellIndex(driver *models.Driver, oldCell, newCell string) {
	e.cellIndexMu.Lock()
	defer e.cellIndexMu.Unlock()

	if drivers, ok := e.cellIndex[oldCell]; ok {
		for i, d := range drivers {
			if d.ID == driver.ID {
				e.cellIndex[oldCell] = append(drivers[:i], drivers[i+1:]...)
				break
			}
		}
		if len(e.cellIndex[oldCell]) == 0 {
			delete(e.cellIndex, oldCell)
		}
	}

	e.cellIndex[newCell] = append(e.cellIndex[newCell], driver)
}

// AssignTrip finds the nearest available driver and atomically assigns a trip.
// BUG-05 fix: hold write lock for entire search+assign to prevent double-assignment.
func (e *DriverEngine) AssignTrip(lat, lng float64, durationSec int64) *models.Driver {
	h3Cell := geo.LatLngToH3(lat, lng, 8)
	searchCells := geo.GetH3Neighbors(h3Cell, 1)

	e.cellIndexMu.Lock()
	defer e.cellIndexMu.Unlock()

	var bestDriver *models.Driver
	bestDist := 999999.0

	for _, cell := range searchCells {
		drivers, ok := e.cellIndex[cell]
		if !ok {
			continue
		}
		for _, d := range drivers {
			if d.GetStatus() != models.StatusAvailable {
				continue
			}
			dLat, dLng := d.GetLocation()
			dist := geo.HaversineDistance(lat, lng, dLat, dLng)
			if dist < bestDist && dist < 5.0 {
				bestDist = dist
				bestDriver = d
			}
		}
	}

	if bestDriver != nil {
		bestDriver.SetStatus(models.StatusOnTrip)
		bestDriver.SetTripEndAt(models.NowMillis() + durationSec*1000)
	}

	return bestDriver
}

// GetSupplyInCell returns the count of available drivers in the given H3 cell.
// Used for local surge estimation.
func (e *DriverEngine) GetSupplyInCell(h3Cell string) int {
	e.cellIndexMu.RLock()
	defer e.cellIndexMu.RUnlock()

	count := 0
	for _, d := range e.cellIndex[h3Cell] {
		if d.GetStatus() == models.StatusAvailable {
			count++
		}
	}
	return count
}

func (e *DriverEngine) transitionStatus(ctx context.Context, driver *models.Driver, newStatus models.DriverStatus) {
	oldStatus := driver.GetStatus()
	driver.SetStatus(newStatus)
	snap := driver.Snapshot()

	event := models.DriverStatusEvent{
		EventID:    uuid.New().String(),
		EventType:  "driver_status",
		Timestamp:  models.NowMillis(),
		DriverID:   driver.ID,
		PrevStatus: string(oldStatus),
		NewStatus:  string(newStatus),
		H3CellID:   snap.H3Cell,
		Lat:        snap.Lat,
		Lng:        snap.Lng,
	}

	_ = e.producer.SendEvent(ctx, e.cfg.DriverStatusTopic, snap.H3Cell, event)
}

func (e *DriverEngine) GetDrivers() []*models.Driver {
	return e.drivers
}

func (e *DriverEngine) Wait() {
	e.wg.Wait()
}
