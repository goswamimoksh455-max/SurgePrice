// FILE: simulator/internal/geo/city.go
package geo

import (
	"math"
	"math/rand"
	"time"
)

type Hotspot struct {
	Name      string
	Lat       float64
	Lng       float64
	RadiusKm  float64
	Weight    float64
	PeakHours []int
}

type City struct {
	Name      string
	CenterLat float64
	CenterLng float64
	RadiusKm  float64
	Hotspots  []Hotspot
}

func ManhattanCity() *City {
	return &City{
		Name:      "Manhattan",
		CenterLat: 40.7589,
		CenterLng: -73.9851,
		RadiusKm:  8.0,
		Hotspots: []Hotspot{
			{"Times Square", 40.7580, -73.9855, 0.5, 3.0, []int{17, 18, 19, 20, 21, 22, 23}},
			{"Penn Station", 40.7506, -73.9935, 0.3, 4.0, []int{7, 8, 9, 17, 18, 19}},
			{"Grand Central", 40.7527, -73.9772, 0.3, 4.0, []int{7, 8, 9, 17, 18, 19}},
			{"JFK Airport", 40.6413, -73.7781, 1.0, 2.5, []int{6, 7, 8, 14, 15, 16, 20, 21}},
			{"Wall Street", 40.7074, -74.0113, 0.4, 3.5, []int{7, 8, 9, 17, 18}},
			{"SoHo", 40.7233, -73.9961, 0.4, 2.0, []int{11, 12, 13, 14, 19, 20, 21, 22}},
			{"East Village", 40.7265, -73.9815, 0.5, 2.5, []int{21, 22, 23, 0, 1, 2}},
			{"Upper East Side", 40.7736, -73.9566, 0.6, 1.5, []int{8, 9, 17, 18, 19}},
			{"Central Park", 40.7829, -73.9654, 0.8, 1.5, []int{10, 11, 12, 13, 14, 15, 16}},
			{"Midtown East", 40.7549, -73.9740, 0.4, 2.5, []int{8, 9, 12, 13, 17, 18}},
		},
	}
}

func GetTimeDemandMultiplier(t time.Time) float64 {
	hour := t.Hour()
	fh := float64(hour) + float64(t.Minute())/60.0

	switch {
	case fh < 4:
		return 0.3
	case fh < 6:
		return 0.5 + (fh-4)*0.25
	case fh < 9:
		return 1.0 + 2.5*math.Sin((fh-6)*math.Pi/3)
	case fh < 11:
		return 1.5 - (fh-9)*0.25
	case fh < 14:
		return 1.0 + 0.5*math.Sin((fh-11)*math.Pi/3)
	case fh < 16:
		return 1.0 + (fh-14)*0.5
	case fh < 19:
		return 2.0 + 1.5*math.Sin((fh-16)*math.Pi/3)
	case fh < 22:
		return 1.5 + math.Sin((fh-19)*math.Pi/3)
	default:
		return 0.8 - (fh-22)*0.25
	}
}

func (c *City) GenerateWeightedPickupLocation(t time.Time) (float64, float64) {
	hour := t.Hour()

	type wp struct {
		lat, lng, weight float64
	}

	points := make([]wp, 0, len(c.Hotspots)+5)

	for _, h := range c.Hotspots {
		w := h.Weight * 0.5
		for _, ph := range h.PeakHours {
			if ph == hour {
				w = h.Weight * 2.0
				break
			}
		}
		lat, lng := RandomPointInRadius(h.Lat, h.Lng, h.RadiusKm)
		points = append(points, wp{lat, lng, w})
	}

	for i := 0; i < 5; i++ {
		lat, lng := RandomPointInRadius(c.CenterLat, c.CenterLng, c.RadiusKm)
		points = append(points, wp{lat, lng, 0.5})
	}

	totalWeight := 0.0
	for _, p := range points {
		totalWeight += p.weight
	}

	r := rand.Float64() * totalWeight
	cum := 0.0
	for _, p := range points {
		cum += p.weight
		if r <= cum {
			return p.lat, p.lng
		}
	}

	return RandomPointInRadius(c.CenterLat, c.CenterLng, c.RadiusKm)
}

func (c *City) GenerateDropoffLocation(pickupLat, pickupLng float64) (float64, float64) {
	distance := 1.0 + rand.ExpFloat64()*2.5
	if distance > 15 {
		distance = 15
	}
	return RandomPointInRadius(pickupLat, pickupLng, distance)
}
