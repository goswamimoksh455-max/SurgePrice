## AtlasRide

A real-time ride-sharing surge pricing engine built with Go, Apache Kafka, Apache Spark, Redis, and PostgreSQL.

### Architecture Overview
- **Simulator** — Generates realistic driver telemetry and ride requests, publishes to Kafka
- **Spark Processor** — Consumes Kafka streams, computes H3-indexed surge via `1 + α·ln(1 + D/S)`, writes to Redis + PostgreSQL
- **API Server** — Serves sub-5ms surge queries from Redis, heatmap rendering, historical analytics
- **H3 Indexing** — Uber H3 resolution 8 (~0.74 km²) for spatial aggregation

### Quick Start

```bash
# Prerequisites: Docker, Go 1.22+, make
make docker-up   # Start all services
make demo        # Run demo scenario
curl localhost:8080/health
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for full documentation.
