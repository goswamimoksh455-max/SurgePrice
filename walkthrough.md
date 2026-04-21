# AtlasRide Surge Analytics Dashboard — Walkthrough

## Summary

Built a complete, professional **Uber-style Big Data analytics dashboard** for the AtlasRide surge pricing system. The full pipeline is **end-to-end operational**: Simulator → Kafka → Spark → Redis → API → React UI.

## Dashboard Screenshots

### Top Section — KPIs + Real-Time Trends
![KPIs and charts with live data](C:/Users/goswa/.gemini/antigravity/brain/47b1c21a-c4bc-4f1d-8f36-d509afba8ad3/dashboard_top_1776802946677.png)

### Middle Section — 3D Spatial + Correlation Analysis
![3D scatter and demand-supply correlation](C:/Users/goswa/.gemini/antigravity/brain/47b1c21a-c4bc-4f1d-8f36-d509afba8ad3/dashboard_middle_1776802948397.png)

### Bottom Section — Heatmap + Ranked Zones
![Heatmap and ranking charts](C:/Users/goswa/.gemini/antigravity/brain/47b1c21a-c4bc-4f1d-8f36-d509afba8ad3/dashboard_ranked_zones_1776802995161.png)

---

## What Was Built

### UI Components (7 chart types + KPIs + data table)
| Component | Type | Description |
|---|---|---|
| **KPI Cards** (×6) | Metrics | Active Cells, Avg Surge, Peak Surge, Demand, Supply, D/S Ratio |
| **Real-Time Surge Trend** | Line + area | Rolling 30-poll time series with dual Y-axis (surge × & cell count) |
| **Surge Distribution** | Donut chart | Pie showing percentage of cells in each surge bracket |
| **Top 20 Cells** | Grouped bar | Surge × Demand × Supply side-by-side per cell |
| **Demand vs Supply** | Area chart | Time-series comparison showing market imbalance |
| **3D Spatial Surge** | scatter3d | H3 hexagonal grid plotted as Lat/Lng/Surge with Plasma colorscale |
| **Demand–Supply Correlation** | Scatter | XY plot revealing the surge generation pattern |
| **D/S Ratio Heatmap** | Heatmap | Top 12 cells colored by demand/supply ratio |
| **Top 10 Ranked** | Horizontal bar | Cells ranked by surge multiplier |
| **Live Data Table** | Table | Full cell data with status badges (NORMAL/ACTIVE/HIGH/CRITICAL) |

### Design System — Uber Base Web Inspired
- **Pure black** backgrounds (`#000000`)
- **White** primary text, **gray** secondary (`#A6A6A6`, `#5E5E5E`)
- **Semantic colors**: Green (`#05A357`) for supply/healthy, Amber (`#FFC043`) for demand/warning, Red (`#E11900`) for critical surge
- **Uber Blue** (`#276EF1`) for primary accents
- **Inter** font family, sharp borders, no rounded corners — matching Uber's engineering dashboard aesthetic

---

## Pipeline Fixes Applied

### Spark Streaming Fixes
1. **`countDistinct` → `approx_count_distinct`**: Spark Structured Streaming doesn't support exact `countDistinct`. Replaced with the streaming-compatible approximate version.
2. **`outputMode("update")` on raw stream**: The surge query used `rides` (no aggregation) with `update` mode, which Spark rejects. Changed to `append` mode since `compute_surge_batch` scans Redis independently.
3. **Checkpoint permissions**: Fixed `mkdir` permission errors by creating checkpoint directories as root user.
4. **Memory configuration**: Executor needed ≥450MB minimum. Increased worker memory to 1GB (1536MB container limit) and set explicit `--executor-memory 512m --driver-memory 512m`.

### Files Changed

| File | Change |
|---|---|
| `ui/src/styles/index.css` | Complete Uber-style dark theme |
| `ui/src/App.tsx` | Dual data feeds (topCells + stats), 30-point history buffer, tab nav |
| `ui/src/components/AnalyticsDashboard.tsx` | All 7 chart types + KPIs + live table |
| `ui/src/services/api.ts` | Added `StatsResponse` type and `getStats()` API call |
| `spark/src/surge_processor.py` | Fixed `countDistinct` and output mode bugs |
| `docker-compose.yml` | Increased Spark memory limits |
| `Makefile` | Added `--executor-memory` and `--driver-memory` flags |

## Verification

- **TypeScript**: `npx tsc --noEmit` passes with 0 errors
- **Spark**: All 3 streaming queries running, processing ~1000+ cells per batch
- **Live Data**: 55 active cells, peak surge 5.0×, 320+ demand, 579+ supply
- **UI**: All charts rendering with real-time 5-second polling
