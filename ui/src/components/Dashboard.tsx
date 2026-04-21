// FILE: ui/src/components/Dashboard.tsx
import { SurgeCell } from '../services/api';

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

  return (
    <div className="dashboard">
      <h2>Top Surge Areas</h2>
      {topCells.length === 0 ? (
        <p className="status-msg">No active surge.</p>
      ) : (
        <ul className="surge-list">
          {topCells.map((cell) => (
            <li key={cell.cell_id} className="surge-item">
              <span className="cell-id">{cell.cell_id.substring(0, 8)}...</span>
              {/* BUG-46 fix: null guard on surge_multiplier */}
              <span className="multiplier">{(cell.surge_multiplier ?? 1.0).toFixed(2)}x</span>
              <span className="demand-supply">D:{cell.demand ?? 0} / S:{cell.supply ?? 0}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
