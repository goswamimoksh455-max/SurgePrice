// FILE: api/internal/services/pricing_service.go
package services

type PricingService struct{}

func NewPricingService() *PricingService {
	return &PricingService{}
}

type PriceEstimate struct {
	BaseFare        float64 `json:"base_fare"`
	SurgeMultiplier float64 `json:"surge_multiplier"`
	TotalFare       float64 `json:"total_fare"`
	DistanceKm      float64 `json:"distance_km"`
}

func (ps *PricingService) CalculatePrice(distanceKm, surgeMultiplier float64) PriceEstimate {
	baseFare := 2.50 + distanceKm*1.75
	total := baseFare * surgeMultiplier
	return PriceEstimate{
		BaseFare:        baseFare,
		SurgeMultiplier: surgeMultiplier,
		TotalFare:       total,
		DistanceKm:      distanceKm,
	}
}
