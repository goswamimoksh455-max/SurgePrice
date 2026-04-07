// FILE: simulator/internal/models/rider.go
package models

type Rider struct {
	ID        string
	Lat       float64
	Lng       float64
	DestLat   float64
	DestLng   float64
	IsWaiting bool
	H3Cell    string
}

func NewRider(id string, lat, lng float64) *Rider {
	return &Rider{
		ID:  id,
		Lat: lat,
		Lng: lng,
	}
}
