// FILE: simulator/internal/engine/event_engine.go
package engine

import (
	"context"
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

type CityEvent struct {
	Name               string
	Category           string
	VenueName          string
	Lat, Lng           float64
	StartOffset        time.Duration
	Duration           time.Duration
	ExpectedAttendance int
	AffectedRadiusKm   float64
	DemandMultiplier   float64
}

type EventEngine struct {
	cfg      *config.Config
	producer *kafka.Producer
	city     *geo.City
	events   []CityEvent
	wg       sync.WaitGroup
}

func NewEventEngine(cfg *config.Config, producer *kafka.Producer, city *geo.City) *EventEngine {
	return &EventEngine{
		cfg: cfg, producer: producer, city: city,
		events: []CityEvent{
			{"Knicks vs Lakers", "sports", "Madison Square Garden", 40.7505, -73.9934, 20 * time.Minute, 150 * time.Minute, 20000, 1.5, 3.5},
			{"Taylor Swift Concert", "concert", "MetLife Stadium", 40.8128, -74.0742, 40 * time.Minute, 180 * time.Minute, 82000, 3.0, 5.0},
			{"Broadway Show Rush", "theater", "Theater District", 40.7590, -73.9845, 60 * time.Minute, 120 * time.Minute, 15000, 0.8, 2.5},
			{"Yankees Game", "sports", "Yankee Stadium", 40.8296, -73.9262, 30 * time.Minute, 180 * time.Minute, 47000, 2.0, 4.0},
			{"Tech Conference", "conference", "Javits Center", 40.7575, -74.0023, 5 * time.Minute, 480 * time.Minute, 30000, 1.0, 2.0},
		},
	}
}

func (e *EventEngine) Start(ctx context.Context) {
	log.Printf("🎪 Starting Event Engine with %d events...", len(e.events))
	startTime := time.Now()

	for _, ev := range e.events {
		ev := ev
		e.wg.Add(1)
		go func() {
			defer e.wg.Done()
			e.runEvent(ctx, startTime, ev)
		}()
	}

	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		e.randomSpawner(ctx)
	}()
}

// Wait blocks until all event engine goroutines exit.
// BUG-08 fix: exposes WaitGroup for clean shutdown.
func (e *EventEngine) Wait() {
	e.wg.Wait()
}

func (e *EventEngine) runEvent(ctx context.Context, startTime time.Time, event CityEvent) {
	wait := time.Until(startTime.Add(event.StartOffset))
	if wait > 0 {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}

	log.Printf("🎪 EVENT START: %s (%d expected)", event.Name, event.ExpectedAttendance)
	h3Cell := geo.LatLngToH3(event.Lat, event.Lng, e.cfg.H3Resolution)
	affected := geo.GetH3Neighbors(h3Cell, int(event.AffectedRadiusKm/0.5))

	e.emit(ctx, event, "pre_event", h3Cell, affected, event.DemandMultiplier*0.5)

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	endTime := time.Now().Add(event.Duration)

	for {
		select {
		case <-ctx.Done():
			return
		case t := <-ticker.C:
			if t.After(endTime) {
				log.Printf("🎪 EVENT END: %s", event.Name)
				e.emit(ctx, event, "post_event", h3Cell, affected, event.DemandMultiplier*1.5)
				select {
				case <-ctx.Done():
					return
				case <-time.After(45 * time.Minute):
				}
				e.emit(ctx, event, "ended", h3Cell, affected, 1.0)
				return
			}
			e.emit(ctx, event, "during", h3Cell, affected, event.DemandMultiplier*0.3)
		}
	}
}

func (e *EventEngine) emit(ctx context.Context, event CityEvent, phase string, h3Cell string, affected []string, dm float64) {
	update := models.CityEventUpdate{
		EventID:            uuid.New().String(),
		EventType:          "event_update",
		Timestamp:          models.NowMillis(),
		CityEventID:        uuid.New().String(),
		Name:               event.Name,
		Category:           event.Category,
		Venue:              event.VenueName,
		VenueLat:           event.Lat,
		VenueLng:           event.Lng,
		H3CellID:           h3Cell,
		StartTime:          models.NowMillis(),
		EndTime:            models.NowMillis() + int64(event.Duration.Milliseconds()),
		Phase:              phase,
		ExpectedAttendance: event.ExpectedAttendance,
		AffectedRadiusKm:   event.AffectedRadiusKm,
		AffectedCells:      affected,
		DemandMultiplier:   dm,
		ParkingAvailable:   rand.Float64() < 0.3,
		TransitAccessible:  rand.Float64() < 0.7,
	}
	_ = e.producer.SendEvent(ctx, "event-updates", h3Cell, update)
}

func (e *EventEngine) randomSpawner(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(15+rand.Intn(30)) * time.Minute):
			lat, lng := geo.RandomPointInRadius(e.cfg.CityLat, e.cfg.CityLng, 5)
			names := []string{"Bar Crawl", "Rooftop Party", "Art Gallery Opening", "Club Event", "Street Fair"}
			ev := CityEvent{
				Name: names[rand.Intn(len(names))], Category: "nightlife", VenueName: "Local Venue",
				Lat: lat, Lng: lng, Duration: time.Duration(60+rand.Intn(120)) * time.Minute,
				ExpectedAttendance: 100 + rand.Intn(2000), AffectedRadiusKm: 0.3 + rand.Float64()*0.5,
				DemandMultiplier: 1.5 + rand.Float64()*1.5,
			}
			log.Printf("🎪 Random event: %s (×%.1f)", ev.Name, ev.DemandMultiplier)
			e.runEvent(ctx, time.Now(), ev)
		}
	}
}
