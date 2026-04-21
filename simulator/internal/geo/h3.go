// FILE: simulator/internal/geo/h3.go
package geo

import (
	"math"
	"math/rand"

	h3 "github.com/uber/h3-go/v3"
)

func LatLngToH3(lat, lng float64, resolution int) string {
	geo := h3.GeoCoord{Latitude: lat, Longitude: lng}
	return h3.ToString(h3.FromGeo(geo, resolution))
}

func H3ToLatLng(cellID string) (float64, float64) {
	idx := h3.FromString(cellID)
	geo := h3.ToGeo(idx)
	return geo.Latitude, geo.Longitude
}

func GetH3Neighbors(cellID string, k int) []string {
	idx := h3.FromString(cellID)
	neighbors := h3.KRing(idx, k)
	result := make([]string, len(neighbors))
	for i, n := range neighbors {
		result[i] = h3.ToString(n)
	}
	return result
}

func RandomPointInRadius(centerLat, centerLng, radiusKm float64) (float64, float64) {
	r := radiusKm * math.Sqrt(rand.Float64())
	theta := rand.Float64() * 2 * math.Pi
	dLat := (r * math.Cos(theta)) / 111.0
	cosLat := math.Cos(centerLat * math.Pi / 180.0)
	if cosLat < 0.0001 {
		cosLat = 0.0001
	}
	dLng := (r * math.Sin(theta)) / (111.0 * cosLat)
	return centerLat + dLat, centerLng + dLng
}

func HaversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
