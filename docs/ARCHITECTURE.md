# FILE: docs/ARCHITECTURE.md
# AtlasRide Architecture

## System Overview

AtlasRide is a real-time dynamic surge pricing engine inspired by Uber's pricing architecture. It uses a streaming data pipeline to compute location-aware price multipliers based on real-time supply/demand signals.

## Component Architecture

```
┌─────────────┐     ┌─────────┐     ┌────────────────┐     ┌───────┐     ┌─────────┐
│  Simulator   │────▶│  Kafka  │────▶│ Spark Processor│────▶│ Redis │────▶│ API Svr │
│ (Go)         │     │ Cluster │     │ (Python)       │     │ Cache │     │  (Go)   │
└─────────────┘     └─────────┘     └────────────────┘     └───────┘     └─────────┘
  │ Drivers(5k)       │ 9 topics       │ Demand/Supply      │ TTL 600s     │ /surge
  │ Riders             │ 12 partitions  │ Windowed agg       │ Sorted set   │ /surge/top
  │ Weather            │ RF=2           │ Surge algorithms   │ Hash maps    │ /surge/area
  │ Events             │                │ Temporal smooth    │              │ /health
```

## Data Flow

1. **Simulator** generates ~5000 driver location updates, ride requests, weather events, and city events
2. Events are published to **Kafka** topics with H3 cell IDs as partition keys
3. **Spark Structured Streaming** consumes rides + driver streams:
   - Computes demand count per H3 cell (5-min sliding window)
   - Computes supply count per H3 cell (2-min sliding window)
   - Merges demand/supply via Redis hash reads → computes surge
4. Surge values are written to **Redis** with 600s TTL
5. **API Server** queries Redis for sub-5ms response times

## Spatial Indexing

All location data is indexed using **Uber H3** at resolution 8 (~0.74 km²):
- H3 provides hexagonal grid covering (no gaps, no overlaps)
- K-ring expansion for area queries
- Consistent cell IDs across Go, Python, and TypeScript

## Surge Algorithm

Uses a piecewise function on demand/supply ratio:
- ratio ≤ 0.8 → 1.0x (no surge)
- 0.8 < ratio ≤ 1.5 → linear ramp to 1.3x
- 1.5 < ratio ≤ 3.0 → steeper ramp to 2.5x
- ratio > 3.0 → logarithmic growth (capped at 5.0x)

Applied smoothing:
- Temporal EMA (α=0.3) prevents jarring jumps
- Quantized to 0.1 steps for display
- Decay with 5-min half-life when demand drops

## Known Limitations

- No TLS/HTTPS (all plaintext — production would need TLS on all connections)
- WebSocket live push not yet implemented (polling via REST)
- Single-region deployment (no geo-replication)
- H3 v3 used across all components (v4 migration planned)
