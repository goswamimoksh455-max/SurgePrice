// FILE: api/internal/cache/redis.go
package cache

import (
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
}

type SurgeData struct {
	CellID          string  `json:"cell_id"`
	SurgeMultiplier float64 `json:"surge_multiplier"`
	Demand          int     `json:"demand"`
	Supply          int     `json:"supply"`
	Ratio           float64 `json:"ratio"`
	UpdatedAt       int64   `json:"updated_at"`
}

// NewRedisClient creates a Redis client. BUG-40 fix: accepts optional password.
func NewRedisClient(addr, password string) *RedisClient {
	return &RedisClient{
		client: redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       0,
			PoolSize: 50,
		}),
	}
}

func (r *RedisClient) GetSurge(ctx context.Context, cellID string) (*SurgeData, error) {
	data, err := r.client.HGetAll(ctx, fmt.Sprintf("surge:%s", cellID)).Result()
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	surge, _ := strconv.ParseFloat(data["surge_multiplier"], 64)
	demand, _ := strconv.Atoi(data["demand"])
	supply, _ := strconv.Atoi(data["supply"])
	ratio, _ := strconv.ParseFloat(data["ratio"], 64)
	updatedAt, _ := strconv.ParseInt(data["updated_at"], 10, 64)
	return &SurgeData{CellID: cellID, SurgeMultiplier: surge, Demand: demand, Supply: supply, Ratio: ratio, UpdatedAt: updatedAt}, nil
}

func (r *RedisClient) GetTopSurgeCells(ctx context.Context, limit int) ([]SurgeData, error) {
	results, err := r.client.ZRevRangeWithScores(ctx, "surge:active_cells", 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}
	surges := make([]SurgeData, 0, len(results))
	for _, z := range results {
		cellID := z.Member.(string)
		data, err := r.GetSurge(ctx, cellID)
		if err == nil && data != nil {
			surges = append(surges, *data)
		}
		// BUG-17 fix: remove stale entries from sorted set if surge key expired
		if data == nil {
			r.client.ZRem(ctx, "surge:active_cells", cellID)
		}
	}
	return surges, nil
}

func (r *RedisClient) GetStats(ctx context.Context) (map[string]interface{}, error) {
	// Scan all surge:* keys
	var cursor uint64
	var allCells []SurgeData
	totalDemand := 0
	totalSupply := 0
	maxSurge := 0.0
	minSurge := 999.0
	sumSurge := 0.0

	// Distribution buckets
	buckets := map[string]int{
		"1.0":     0, // baseline
		"1.1-1.5": 0,
		"1.6-2.0": 0,
		"2.1-2.5": 0,
		"2.6-3.0": 0,
		"3.0+":    0,
	}

	for {
		keys, next, err := r.client.Scan(ctx, cursor, "surge:*", 100).Result()
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			if key == "surge:active_cells" {
				continue
			}
			cellID := key[6:] // strip "surge:" prefix
			data, err := r.GetSurge(ctx, cellID)
			if err != nil || data == nil {
				continue
			}
			allCells = append(allCells, *data)
			totalDemand += data.Demand
			totalSupply += data.Supply
			sumSurge += data.SurgeMultiplier
			if data.SurgeMultiplier > maxSurge {
				maxSurge = data.SurgeMultiplier
			}
			if data.SurgeMultiplier < minSurge {
				minSurge = data.SurgeMultiplier
			}

			s := data.SurgeMultiplier
			switch {
			case s <= 1.0:
				buckets["1.0"]++
			case s <= 1.5:
				buckets["1.1-1.5"]++
			case s <= 2.0:
				buckets["1.6-2.0"]++
			case s <= 2.5:
				buckets["2.1-2.5"]++
			case s <= 3.0:
				buckets["2.6-3.0"]++
			default:
				buckets["3.0+"]++
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}

	count := len(allCells)
	avgSurge := 0.0
	if count > 0 {
		avgSurge = sumSurge / float64(count)
	}
	if minSurge == 999.0 {
		minSurge = 0
	}

	return map[string]interface{}{
		"total_cells":   count,
		"total_demand":  totalDemand,
		"total_supply":  totalSupply,
		"avg_surge":     avgSurge,
		"max_surge":     maxSurge,
		"min_surge":     minSurge,
		"distribution":  buckets,
		"cells":         allCells,
	}, nil
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}
