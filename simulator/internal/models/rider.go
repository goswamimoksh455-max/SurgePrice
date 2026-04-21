// FILE: simulator/internal/models/rider.go
// DEPRECATED: This model is not currently used.
// Riders are generated inline in rider_engine.go as event structs.
// Kept for potential future use in stateful rider simulation.
package models

type Rider struct {
	ID            string
	Lat, Lng      float64
	H3Cell        string
	SessionActive bool
}

func NewRider(id string, lat, lng float64) *Rider {
	return &Rider{ID: id, Lat: lat, Lng: lng}
}
