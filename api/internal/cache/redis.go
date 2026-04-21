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

func (r *RedisClient) Close() error {
	return r.client.Close()
}
