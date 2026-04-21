// FILE: api/internal/handlers/surge_handler.go
package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/atlasride/api/internal/cache"
	h3 "github.com/uber/h3-go/v3"
)

type SurgeHandler struct {
	redis *cache.RedisClient
}

func NewSurgeHandler(redis *cache.RedisClient) *SurgeHandler {
	return &SurgeHandler{redis: redis}
}

func (sh *SurgeHandler) GetSurge(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lngStr := r.URL.Query().Get("lng")
	if latStr == "" || lngStr == "" {
		writeError(w, "lat and lng required", http.StatusBadRequest)
		return
	}
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		writeError(w, "invalid lat", http.StatusBadRequest)
		return
	}
	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		writeError(w, "invalid lng", http.StatusBadRequest)
		return
	}

	geo := h3.GeoCoord{Latitude: lat, Longitude: lng}
	cellID := h3.ToString(h3.FromGeo(geo, 8))

	surgeData, err := sh.redis.GetSurge(r.Context(), cellID)
	if err != nil {
		log.Printf("Redis error: %v", err)
		writeError(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{
		"location":   map[string]float64{"lat": lat, "lng": lng},
		"h3_cell_id": cellID,
	}
	if surgeData != nil {
		resp["surge_multiplier"] = surgeData.SurgeMultiplier
		resp["demand"] = surgeData.Demand
		resp["supply"] = surgeData.Supply
		resp["ratio"] = surgeData.Ratio
		resp["updated_at"] = surgeData.UpdatedAt

		// BUG-12 fix: include price estimate using PricingService logic inline
		baseFare := 2.50
		resp["price_estimate"] = map[string]interface{}{
			"base_fare":        baseFare,
			"surge_multiplier": surgeData.SurgeMultiplier,
			"estimated_fare":   baseFare * surgeData.SurgeMultiplier,
		}
	} else {
		resp["surge_multiplier"] = 1.0
		resp["demand"] = 0
		resp["supply"] = 0
		resp["price_estimate"] = map[string]interface{}{
			"base_fare":        2.50,
			"surge_multiplier": 1.0,
			"estimated_fare":   2.50,
		}
	}
	writeJSON(w, resp)
}

func (sh *SurgeHandler) GetTopSurgeCells(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 && l <= 100 {
		limit = l
	}
	surges, err := sh.redis.GetTopSurgeCells(r.Context(), limit)
	if err != nil {
		writeError(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"top_surge_cells": surges, "count": len(surges)})
}

func (sh *SurgeHandler) GetSurgeArea(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lngStr := r.URL.Query().Get("lng")
	if latStr == "" || lngStr == "" {
		writeError(w, "lat and lng required", http.StatusBadRequest)
		return
	}
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		writeError(w, "invalid lat", http.StatusBadRequest)
		return
	}
	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		writeError(w, "invalid lng", http.StatusBadRequest)
		return
	}

	kRing := 3
	if k, err := strconv.Atoi(r.URL.Query().Get("k")); err == nil && k > 0 && k <= 10 {
		kRing = k
	}

	geo := h3.GeoCoord{Latitude: lat, Longitude: lng}
	cells := h3.KRing(h3.FromGeo(geo, 8), kRing)
	results := make([]map[string]interface{}, 0, len(cells))
	for _, idx := range cells {
		cellID := h3.ToString(idx)
		center := h3.ToGeo(idx)
		entry := map[string]interface{}{"cell_id": cellID, "lat": center.Latitude, "lng": center.Longitude}
		if sd, _ := sh.redis.GetSurge(r.Context(), cellID); sd != nil {
			entry["surge"] = sd.SurgeMultiplier
			entry["demand"] = sd.Demand
			entry["supply"] = sd.Supply
		} else {
			entry["surge"] = 1.0
		}
		results = append(results, entry)
	}
	writeJSON(w, map[string]interface{}{"cells": results, "count": len(results)})
}

func (sh *SurgeHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := sh.redis.GetStats(r.Context())
	if err != nil {
		writeError(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, stats)
}

func (sh *SurgeHandler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"status": "healthy"})
}

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
