// FILE: ui/src/components/AnalyticsDashboard.tsx
import { useMemo } from 'react';
import Plot from 'react-plotly.js';
import * as h3 from 'h3-js';
import { SurgeCell, StatsResponse } from '../services/api';
import { HistoryPoint } from '../App';

interface Props {
  topCells: SurgeCell[];
  stats: StatsResponse | null;
  history: HistoryPoint[];
  loading: boolean;
  error: string | null;
}

// ── Uber-inspired chart theme ───────────────────────────
const PLOTLY_LAYOUT: Partial<Plotly.Layout> = {
  paper_bgcolor: '#000000',
  plot_bgcolor: '#000000',
  font: { color: '#A6A6A6', family: 'Inter, sans-serif', size: 11 },
  margin: { t: 8, b: 40, l: 50, r: 16 },
  autosize: true,
};

const AXIS: Partial<Plotly.LayoutAxis> = {
  gridcolor: '#1A1A1A',
  zerolinecolor: '#333333',
  tickfont: { color: '#5E5E5E', size: 10, family: 'Inter' },
  linecolor: '#333333',
};

// Uber brand + traffic-light semantic
const C = {
  blue: '#276EF1',
  green: '#05A357',
  red: '#E11900',
  amber: '#FFC043',
  white: '#FFFFFF',
  gray: '#A6A6A6',
  darkGray: '#5E5E5E',
  surface: '#121212',
  black: '#000000',
};

const PIE_COLORS = [C.green, C.blue, '#545454', C.amber, '#FF6937', C.red];

// ── KPI Card ─────────────────────────────────────────────
function KpiCard({
  label,
  value,
  sub,
  accent,
  icon,
}: {
  label: string;
  value: string;
  sub?: string;
  accent?: string;
  icon?: string;
}) {
  return (
    <div className="kpi-card">
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
        <span className="kpi-label">{label}</span>
        {icon && <span style={{ fontSize: '1.1rem' }}>{icon}</span>}
      </div>
      <span className="kpi-value" style={{ color: accent || C.white }}>
        {value}
      </span>
      {sub && <span className="kpi-sub">{sub}</span>}
    </div>
  );
}

// ── Main Component ───────────────────────────────────────
export default function AnalyticsDashboard({
  topCells,
  stats,
  history,
  loading,
  error,
}: Props) {
  const top20 = useMemo(() => topCells.slice(0, 20), [topCells]);
  const allCells = stats?.cells ?? topCells;

  // ── Bar data ──
  const barX = top20.map((c) => c.cell_id.substring(0, 8));
  const barSurge = top20.map((c) => c.surge_multiplier ?? 1.0);
  const barDemand = top20.map((c) => c.demand ?? 0);
  const barSupply = top20.map((c) => c.supply ?? 0);

  // ── Scatter correlation ──
  const scatterDemand = allCells.map((c) => c.demand ?? 0);
  const scatterSupply = allCells.map((c) => c.supply ?? 0);
  const scatterSurge = allCells.map((c) => c.surge_multiplier ?? 1.0);
  const scatterText = allCells.map(
    (c) => `${c.cell_id.substring(0, 8)}<br>Surge: ${(c.surge_multiplier ?? 1).toFixed(1)}×`
  );

  // ── 3D spatial ──
  const geo3d = useMemo(() => {
    const xs: number[] = [], ys: number[] = [], zs: number[] = [], ts: string[] = [];
    allCells.forEach((c) => {
      if (h3.h3IsValid(c.cell_id)) {
        const [lat, lng] = h3.h3ToGeo(c.cell_id);
        xs.push(lat);
        ys.push(lng);
        zs.push(c.surge_multiplier ?? 1.0);
        ts.push(`Cell: ${c.cell_id.substring(0, 8)}<br>Surge: ${(c.surge_multiplier ?? 1).toFixed(1)}×<br>D:${c.demand} S:${c.supply}`);
      }
    });
    return { xs, ys, zs, ts };
  }, [allCells]);

  // ── Pie distribution ──
  const distKeys = ['1.0', '1.1-1.5', '1.6-2.0', '2.1-2.5', '2.6-3.0', '3.0+'];
  const distVals = distKeys.map((k) => stats?.distribution?.[k] ?? 0);

  // ── Time series ──
  const histTimes = history.map((h) => h.time);
  const histAvgSurge = history.map((h) => h.avgSurge);
  const histDemand = history.map((h) => h.totalDemand);
  const histSupply = history.map((h) => h.totalSupply);
  const histCells = history.map((h) => h.activeCells);

  // ── Heatmap ──
  const heatCells = top20.slice(0, 12);
  const heatZ = [heatCells.map((c) => c.ratio ?? 0)];
  const heatX = heatCells.map((c) => c.cell_id.substring(0, 8));

  // ── Loading / Error ──
  if (loading && !stats) {
    return (
      <div className="analytics-loading">
        <div className="spinner" />
        <p>Connecting to Surge Pipeline…</p>
      </div>
    );
  }
  if (error && !stats) {
    return (
      <div className="analytics-loading">
        <p style={{ color: C.red, fontWeight: 600 }}>Connection Failed</p>
        <p style={{ color: C.darkGray, fontSize: '0.85rem', marginTop: 8 }}>
          Ensure the API is running on port 8085
        </p>
      </div>
    );
  }

  const dsRatio = stats && stats.total_supply > 0
    ? stats.total_demand / stats.total_supply
    : 0;

  return (
    <div className="analytics-grid">
      {/* ══════ KPI CARDS ═══════════════════════════════════ */}
      <div className="kpi-row">
        <KpiCard
          icon="⬡"
          label="Active Cells"
          value={String(stats?.total_cells ?? 0)}
          sub="H3 hexagonal zones"
          accent={C.white}
        />
        <KpiCard
          icon="⚡"
          label="Avg Surge"
          value={`${(stats?.avg_surge ?? 1).toFixed(2)}×`}
          sub="mean multiplier"
          accent={C.blue}
        />
        <KpiCard
          icon="🔺"
          label="Peak Surge"
          value={`${(stats?.max_surge ?? 1).toFixed(1)}×`}
          sub="maximum right now"
          accent={C.red}
        />
        <KpiCard
          icon="📈"
          label="Total Demand"
          value={(stats?.total_demand ?? 0).toLocaleString()}
          sub="ride requests"
          accent={C.amber}
        />
        <KpiCard
          icon="🚗"
          label="Total Supply"
          value={(stats?.total_supply ?? 0).toLocaleString()}
          sub="available drivers"
          accent={C.green}
        />
        <KpiCard
          icon="⚖️"
          label="D/S Ratio"
          value={dsRatio > 0 ? dsRatio.toFixed(2) : '—'}
          sub="demand ÷ supply"
          accent={dsRatio > 2 ? C.red : dsRatio > 1.3 ? C.amber : C.green}
        />
      </div>

      {/* ══════ ROW 1: Surge Trend + Distribution ══════════ */}
      <div className="chart-row">
        <div className="chart-card wide">
          <h3 className="chart-title">Real-Time Surge Trend</h3>
          <Plot
            data={[
              {
                x: histTimes, y: histAvgSurge,
                type: 'scatter', mode: 'lines+markers',
                name: 'Avg Surge ×',
                line: { color: C.blue, width: 2.5, shape: 'spline' },
                marker: { color: C.blue, size: 5 },
                fill: 'tozeroy',
                fillcolor: 'rgba(39,110,241,0.06)',
              },
              {
                x: histTimes, y: histCells,
                type: 'scatter', mode: 'lines',
                name: 'Active Cells',
                yaxis: 'y2',
                line: { color: C.gray, width: 1.5, dash: 'dot' },
              },
            ]}
            layout={{
              ...PLOTLY_LAYOUT,
              height: 240,
              legend: { x: 0, y: 1.15, orientation: 'h', font: { size: 10, color: C.gray } },
              xaxis: { ...AXIS, showgrid: false },
              yaxis: { ...AXIS, title: { text: 'Surge ×', font: { size: 10, color: C.darkGray } } },
              yaxis2: {
                ...AXIS, title: { text: 'Cells', font: { size: 10, color: C.darkGray } },
                overlaying: 'y', side: 'right', showgrid: false,
              },
            } as any}
            style={{ width: '100%' }}
            useResizeHandler
            config={{ displayModeBar: false }}
          />
        </div>

        <div className="chart-card">
          <h3 className="chart-title">Surge Distribution</h3>
          <Plot
            data={[{
              values: distVals, labels: distKeys,
              type: 'pie', hole: 0.55,
              marker: { colors: PIE_COLORS, line: { color: C.black, width: 2 } },
              textinfo: 'label+percent',
              textfont: { size: 10, color: C.gray },
              hovertemplate: '%{label}: %{value} cells<extra></extra>',
            }]}
            layout={{
              ...PLOTLY_LAYOUT,
              height: 240,
              showlegend: false,
              margin: { t: 10, b: 10, l: 10, r: 10 },
            }}
            style={{ width: '100%' }}
            useResizeHandler
            config={{ displayModeBar: false }}
          />
        </div>
      </div>

      {/* ══════ ROW 2: Grouped Bar + D/S Time Series ═══════ */}
      <div className="chart-row">
        <div className="chart-card wide">
          <h3 className="chart-title">Top 20 Cells — Surge × Demand × Supply</h3>
          <Plot
            data={[
              {
                x: barX, y: barSurge, type: 'bar', name: 'Surge ×',
                marker: {
                  color: barSurge,
                  colorscale: [[0, C.green], [0.5, C.amber], [1, C.red]],
                  showscale: false,
                },
              },
              {
                x: barX, y: barDemand, type: 'bar', name: 'Demand',
                yaxis: 'y2',
                marker: { color: 'rgba(39,110,241,0.55)' },
              },
              {
                x: barX, y: barSupply, type: 'bar', name: 'Supply',
                yaxis: 'y2',
                marker: { color: 'rgba(5,163,87,0.45)' },
              },
            ]}
            layout={{
              ...PLOTLY_LAYOUT,
              height: 270,
              barmode: 'group',
              legend: { x: 0, y: 1.15, orientation: 'h', font: { size: 10, color: C.gray } },
              xaxis: { ...AXIS, tickangle: -40, tickfont: { size: 9, color: C.darkGray } },
              yaxis: { ...AXIS, title: { text: 'Surge ×', font: { size: 10, color: C.darkGray } } },
              yaxis2: {
                ...AXIS, title: { text: 'Count', font: { size: 10, color: C.darkGray } },
                overlaying: 'y', side: 'right',
              },
            } as any}
            style={{ width: '100%' }}
            useResizeHandler
            config={{ displayModeBar: false }}
          />
        </div>

        <div className="chart-card">
          <h3 className="chart-title">Demand vs Supply Over Time</h3>
          <Plot
            data={[
              {
                x: histTimes, y: histDemand,
                type: 'scatter', mode: 'lines', name: 'Demand',
                line: { color: C.amber, width: 2 },
                fill: 'tozeroy', fillcolor: 'rgba(255,192,67,0.05)',
              },
              {
                x: histTimes, y: histSupply,
                type: 'scatter', mode: 'lines', name: 'Supply',
                line: { color: C.green, width: 2 },
                fill: 'tozeroy', fillcolor: 'rgba(5,163,87,0.05)',
              },
            ]}
            layout={{
              ...PLOTLY_LAYOUT,
              height: 270,
              legend: { x: 0, y: 1.15, orientation: 'h', font: { size: 10, color: C.gray } },
              xaxis: { ...AXIS, showgrid: false },
              yaxis: { ...AXIS },
            } as any}
            style={{ width: '100%' }}
            useResizeHandler
            config={{ displayModeBar: false }}
          />
        </div>
      </div>

      {/* ══════ ROW 3: 3D + Correlation ════════════════════ */}
      <div className="chart-row">
        <div className="chart-card wide">
          <h3 className="chart-title">3D Spatial Surge — H3 Hexagonal Grid</h3>
          <Plot
            data={[{
              x: geo3d.xs, y: geo3d.ys, z: geo3d.zs,
              text: geo3d.ts,
              mode: 'markers', type: 'scatter3d',
              marker: {
                color: geo3d.zs,
                colorscale: [[0, C.green], [0.35, C.blue], [0.65, C.amber], [1, C.red]],
                size: 5, opacity: 0.9,
                colorbar: {
                  title: { text: 'Surge', font: { size: 10, color: C.gray } },
                  thickness: 14, tickfont: { size: 9, color: C.darkGray },
                  bgcolor: C.black, bordercolor: '#333333',
                },
              },
              hovertemplate: '%{text}<extra></extra>',
            }]}
            layout={{
              ...PLOTLY_LAYOUT,
              height: 400,
              margin: { t: 0, b: 0, l: 0, r: 0 },
              scene: {
                xaxis: { title: { text: 'Latitude', font: { size: 9, color: C.gray } }, ...AXIS, gridcolor: '#1A1A1A' },
                yaxis: { title: { text: 'Longitude', font: { size: 9, color: C.gray } }, ...AXIS, gridcolor: '#1A1A1A' },
                zaxis: { title: { text: 'Surge ×', font: { size: 9, color: C.gray } }, ...AXIS, gridcolor: '#1A1A1A' },
                bgcolor: C.black,
              },
            } as any}
            style={{ width: '100%' }}
            useResizeHandler
            config={{ displayModeBar: false }}
          />
        </div>

        <div className="chart-card">
          <h3 className="chart-title">Demand–Supply Correlation</h3>
          <Plot
            data={[{
              x: scatterDemand, y: scatterSupply,
              mode: 'markers', type: 'scatter',
              text: scatterText,
              marker: {
                color: scatterSurge,
                colorscale: [[0, C.green], [0.5, C.amber], [1, C.red]],
                size: 9, opacity: 0.85,
                line: { color: C.black, width: 1 },
                colorbar: {
                  title: { text: 'Surge', font: { size: 9, color: C.gray } },
                  thickness: 12, tickfont: { size: 9, color: C.darkGray },
                },
              },
              hovertemplate: '%{text}<extra></extra>',
            }]}
            layout={{
              ...PLOTLY_LAYOUT,
              height: 400,
              xaxis: { ...AXIS, title: { text: 'Demand', font: { size: 10, color: C.darkGray } } },
              yaxis: { ...AXIS, title: { text: 'Supply', font: { size: 10, color: C.darkGray } } },
            } as any}
            style={{ width: '100%' }}
            useResizeHandler
            config={{ displayModeBar: false }}
          />
        </div>
      </div>

      {/* ══════ ROW 4: Heatmap + Horizontal Rank ═══════════ */}
      <div className="chart-row">
        <div className="chart-card">
          <h3 className="chart-title">D/S Ratio Heatmap — Top 12 Cells</h3>
          <Plot
            data={[{
              z: heatZ, x: heatX, y: ['D/S Ratio'],
              type: 'heatmap',
              colorscale: [[0, '#0A0A0A'], [0.2, C.green], [0.5, C.amber], [1, C.red]],
              showscale: true,
              colorbar: { thickness: 14, tickfont: { size: 9, color: C.darkGray } },
              hovertemplate: 'Cell: %{x}<br>Ratio: %{z:.2f}<extra></extra>',
            }]}
            layout={{
              ...PLOTLY_LAYOUT,
              height: 180,
              xaxis: { ...AXIS, tickangle: -40, tickfont: { size: 9, color: C.darkGray } },
              yaxis: { ...AXIS },
              margin: { t: 8, b: 60, l: 70, r: 80 },
            } as any}
            style={{ width: '100%' }}
            useResizeHandler
            config={{ displayModeBar: false }}
          />
        </div>

        <div className="chart-card wide">
          <h3 className="chart-title">Top 10 Surge Zones — Ranked</h3>
          <Plot
            data={[{
              y: top20.slice(0, 10).map((c) => c.cell_id.substring(0, 10)).reverse(),
              x: top20.slice(0, 10).map((c) => c.surge_multiplier ?? 1).reverse(),
              type: 'bar', orientation: 'h',
              marker: {
                color: top20.slice(0, 10).map((c) => c.surge_multiplier ?? 1).reverse(),
                colorscale: [[0, C.green], [0.5, C.amber], [1, C.red]],
              },
              text: top20.slice(0, 10).map((c) => `${(c.surge_multiplier ?? 1).toFixed(1)}×`).reverse(),
              textposition: 'outside',
              textfont: { color: C.gray, size: 10 },
              hovertemplate: '%{y}<br>Surge: %{x:.2f}×<extra></extra>',
            }]}
            layout={{
              ...PLOTLY_LAYOUT,
              height: 180,
              xaxis: {
                ...AXIS,
                title: { text: 'Surge Multiplier', font: { size: 10, color: C.darkGray } },
                range: [0, Math.max(...top20.map((c) => c.surge_multiplier ?? 1), 1) * 1.25],
              },
              yaxis: { ...AXIS, tickfont: { size: 9, color: C.darkGray } },
              margin: { t: 8, b: 40, l: 95, r: 50 },
            } as any}
            style={{ width: '100%' }}
            useResizeHandler
            config={{ displayModeBar: false }}
          />
        </div>
      </div>

      {/* ══════ ROW 5: Live Data Table ══════════════════════ */}
      <div className="chart-row">
        <div className="chart-card full">
          <h3 className="chart-title">Live Cell Data</h3>
          <div className="table-wrapper">
            <table className="data-table">
              <thead>
                <tr>
                  <th>#</th>
                  <th>H3 Cell ID</th>
                  <th>Surge ×</th>
                  <th>Demand</th>
                  <th>Supply</th>
                  <th>D/S Ratio</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {top20.length === 0 ? (
                  <tr>
                    <td colSpan={7} style={{ textAlign: 'center', color: C.darkGray, padding: '2rem' }}>
                      No active surge cells — run the simulator to generate data
                    </td>
                  </tr>
                ) : (
                  top20.map((cell, i) => {
                    const s = cell.surge_multiplier ?? 1;
                    const sColor = s >= 3 ? C.red : s >= 2 ? C.amber : s > 1 ? C.blue : C.green;
                    const sLabel = s >= 3 ? 'CRITICAL' : s >= 2 ? 'HIGH' : s > 1 ? 'ACTIVE' : 'NORMAL';
                    return (
                      <tr key={cell.cell_id} className="table-row">
                        <td className="td-rank">{i + 1}</td>
                        <td className="td-mono">{cell.cell_id}</td>
                        <td>
                          <span className="surge-badge" style={{ color: sColor }}>
                            {s.toFixed(2)}×
                          </span>
                        </td>
                        <td>{cell.demand ?? 0}</td>
                        <td>{cell.supply ?? 0}</td>
                        <td>{(cell.ratio ?? 0).toFixed(3)}</td>
                        <td>
                          <span className="status-pill" style={{ color: sColor, borderColor: sColor }}>
                            {sLabel}
                          </span>
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  );
}
