## AtlasRide — Dynamic Surge Pricing Engine

A real-time ride-sharing surge pricing engine built with Go, Apache Kafka, Apache Spark, and Redis.

### Architecture Overview
- **Simulator** — Generates realistic driver telemetry and ride requests, publishes to Kafka
- **Spark Processor** — Consumes Kafka streams, computes H3-indexed surge pricing, writes to Redis
- **API Server** — Serves sub-5ms surge queries from Redis, heatmap rendering, price estimation
- **H3 Indexing** — Uber H3 resolution 8 (~0.74 km²) for spatial aggregation
- **UI Dashboard** — React + Google Maps live surge visualization

### Surge Formula

The surge multiplier uses a **piecewise function** based on demand/supply ratio:

```
ratio = demand / supply

if ratio ≤ 0.8       → surge = 1.0  (no surge)
if 0.8 < ratio ≤ 1.5 → surge = 1.0 + (ratio − 0.8) × 0.43
if 1.5 < ratio ≤ 3.0 → surge = 1.3 + (ratio − 1.5) × 0.8
if ratio > 3.0       → surge = 2.5 + log₂(ratio − 2.0) × 1.2

Clamped to [1.0, 5.0], quantized to 0.1 steps, with temporal smoothing (α=0.3).
```

### Quick Start

```bash
# Prerequisites: Docker, Go 1.22+, make

# 1. Start infrastructure (Kafka, Redis, Spark, monitoring)
make infra-up

# 2. Create Kafka topics
make topics

# 3. Start the simulator (in one terminal)
make sim-run

# 4. Start Spark surge processor
make spark-submit

# 5. Start the API server (in another terminal)
make api-run

# 6. Test the API
curl http://localhost:8085/api/v1/health
curl "http://localhost:8085/api/v1/surge?lat=40.7580&lng=-73.9855"
curl http://localhost:8085/api/v1/surge/top?limit=5
```

### Project Structure

```
├── api/              # Go API server (Redis → HTTP)
├── simulator/        # Go ride/driver/weather/event simulator
├── spark/            # PySpark surge computation pipeline
│   └── src/algorithms/   # Pricing algorithms (surge, weather, context)
├── ui/               # React + TypeScript dashboard
├── monitoring/       # Prometheus + Grafana configs
├── scripts/          # Kafka topic creation, DB init
└── docker-compose.yml
```

### Services

| Service | Port | Description |
|---------|------|-------------|
| API | 8085 | Surge query API |
| Kafka UI | 8080 | Kafka cluster dashboard |
| Spark Master | 8090 | Spark web UI |
| Prometheus | 9090 | Metrics collection |
| Grafana | 3000 | Monitoring dashboards |
| Simulator Metrics | 2112 | Prometheus endpoint |

### Environment Variables

Copy `.env.example` to `.env` and adjust values. See the file for all configurable options.

> **Note:** All services communicate over plaintext. For production, configure TLS on all connections.

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for detailed architecture documentation.
