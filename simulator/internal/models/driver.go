// FILE: simulator/internal/models/driver.go
package models

import (
	"math"
	"math/rand"
	"sync"
)

type DriverStatus string

const (
	StatusAvailable DriverStatus = "available"
	StatusEnRoute   DriverStatus = "en_route"
	StatusOnTrip    DriverStatus = "on_trip"
	StatusOffline   DriverStatus = "offline"
)

type DriverSnapshot struct {
	ID        string
	Lat       float64
	Lng       float64
	Status    DriverStatus
	Speed     float64
	Heading   float64
	H3Cell    string
	TripEndAt int64
}

type Driver struct {
	mu        sync.RWMutex
	ID        string
	lat       float64
	lng       float64
	status    DriverStatus
	speed     float64
	heading   float64
	h3Cell    string
	tripEndAt int64
}

func NewDriver(id string, lat, lng float64) *Driver {
	return &Driver{
		ID:      id,
		lat:     lat,
		lng:     lng,
		status:  StatusAvailable,
		speed:   0,
		heading: rand.Float64() * 360,
	}
}

func (d *Driver) Move(deltaSeconds float64) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.status == StatusOffline {
		return
	}

	var speed float64
	switch d.status {
	case StatusAvailable:
		speed = 15 + rand.Float64()*20
		d.heading += (rand.Float64() - 0.5) * 45
		if d.heading < 0 {
			d.heading += 360
		}
		if d.heading >= 360 {
			d.heading -= 360
		}
	case StatusEnRoute:
		speed = 20 + rand.Float64()*30
	case StatusOnTrip:
		speed = 25 + rand.Float64()*35
	}

	d.speed = speed

	distKm := speed * (deltaSeconds / 3600.0)
	headingRad := d.heading * math.Pi / 180.0

	dLat := (distKm / 111.0) * math.Cos(headingRad)
	cosLat := math.Cos(d.lat * math.Pi / 180.0)
	if cosLat < 0.0001 {
		cosLat = 0.0001
	}
	dLng := (distKm / (111.0 * cosLat)) * math.Sin(headingRad)

	d.lat += dLat
	d.lng += dLng
}

func (d *Driver) Snapshot() DriverSnapshot {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return DriverSnapshot{
		ID:        d.ID,
		Lat:       d.lat,
		Lng:       d.lng,
		Status:    d.status,
		Speed:     d.speed,
		Heading:   d.heading,
		H3Cell:    d.h3Cell,
		TripEndAt: d.tripEndAt,
	}
}

func (d *Driver) GetLocation() (float64, float64) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.lat, d.lng
}

func (d *Driver) GetStatus() DriverStatus {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.status
}

func (d *Driver) GetH3Cell() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.h3Cell
}

func (d *Driver) GetTripEndAt() int64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.tripEndAt
}

func (d *Driver) SetStatus(s DriverStatus) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.status = s
}

func (d *Driver) SetH3Cell(cell string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.h3Cell = cell
}

func (d *Driver) SetTripEndAt(t int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tripEndAt = t
}

func (d *Driver) BounceHeading() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.heading += 180
	if d.heading >= 360 {
		d.heading -= 360
	}
}
