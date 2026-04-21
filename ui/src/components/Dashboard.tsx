// FILE: ui/src/components/Dashboard.tsx
import { SurgeCell } from '../services/api';
import Plot from 'react-plotly.js';
import * as h3 from 'h3-js';

interface DashboardProps {
  topCells: SurgeCell[];
  loading: boolean;
  error: string | null;
}

export default function Dashboard({ topCells, loading, error }: DashboardProps) {
  if (loading) {
    return (
      <div className="dashboard">
        <h2>Top Surge Areas</h2>
        <p className="status-msg">⏳ Loading surge data...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="dashboard">
        <h2>Top Surge Areas</h2>
        <p className="status-msg error">❌ {error}</p>
      </div>
    );
  }

  // Optional styling guard if not passing CSS globally for charts
  const cellIds = topCells.map((c) => c.cell_id.substring(0, 8));
  const surgeValues = topCells.map((c) => c.surge_multiplier ?? 1.0);

  const xLat: number[] = [];
  const yLng: number[] = [];
  const zSurge: number[] = [];
  const labels: string[] = [];

  topCells.forEach((c) => {
    if (h3.h3IsValid(c.cell_id)) {
      const [lat, lng] = h3.h3ToGeo(c.cell_id);
      xLat.push(lat);
      yLng.push(lng);
      zSurge.push(c.surge_multiplier ?? 1.0);
      labels.push(`Demand: ${c.demand} / Supply: ${c.supply}`);
    }
  });

  return (
    <div className="dashboard" style={{ overflowY: 'auto', maxHeight: '100%' }}>
      <h2>Top Surge Areas</h2>
      {topCells.length === 0 ? (
        <p className="status-msg">No active surge.</p>
      ) : (
        <div className="charts-container" style={{ display: 'flex', flexDirection: 'column', gap: '20px', paddingBottom: '20px' }}>
          
          <div className="chart-box">
            <h3>Mandatory Graph: Surge by Area</h3>
            <Plot
              data={[
                {
                  x: cellIds,
                  y: surgeValues,
                  type: 'bar',
                  marker: { color: 'rgba(255, 99, 132, 0.6)' },
                },
              ]}
              layout={{
                autosize: true,
                height: 300,
                title: { text: 'Top Surge Multipliers' },
                margin: { t: 30, b: 40, l: 40, r: 40 },
                paper_bgcolor: 'transparent',
                plot_bgcolor: 'transparent',
                font: { color: '#fff' }
              }}
              style={{ width: '100%' }}
              useResizeHandler={true}
            />
          </div>

          <div className="chart-box">
            <h3>3D Graph: Spatial Surge Distribution</h3>
            <Plot
              data={[
                {
                  x: xLat,
                  y: yLng,
                  z: zSurge,
                  text: labels,
                  mode: 'markers',
                  type: 'scatter3d',
                  marker: {
                    color: zSurge,
                    colorscale: 'Viridis',
                    size: 8,
                    opacity: 0.8,
                  },
                },
              ]}
              layout={{
                autosize: true,
                height: 400,
                title: { text: '3D Surge Map' },
                scene: {
                  xaxis: { title: { text: 'Lat' } },
                  yaxis: { title: { text: 'Lng' } },
                  zaxis: { title: { text: 'Surge' } },
                },
                margin: { t: 30, b: 0, l: 0, r: 0 },
                paper_bgcolor: 'transparent',
                font: { color: '#fff' }
              }}
              style={{ width: '100%' }}
              useResizeHandler={true}
            />
          </div>

          <ul className="surge-list" style={{ marginTop: '10px' }}>
            {topCells.map((cell) => (
              <li key={cell.cell_id} className="surge-item">
                <span className="cell-id">{cell.cell_id.substring(0, 8)}...</span>
                <span className="multiplier">{(cell.surge_multiplier ?? 1.0).toFixed(2)}x</span>
                <span className="demand-supply">D:{cell.demand ?? 0} / S:{cell.supply ?? 0}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
