// FILE: ui/src/App.tsx
import { useState, useEffect } from 'react';
import Map from './components/Map';
import Dashboard from './components/Dashboard';
import { SurgeCell, getTopSurgeCells } from './services/api';
import './styles/index.css';

function App() {
  const [topCells, setTopCells] = useState<SurgeCell[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchTopCells = async () => {
      try {
        const data = await getTopSurgeCells();
        setTopCells(data.top_surge_cells || []);
        setError(null);
      } catch (err) {
        console.error('Error fetching surge data:', err);
        setError('Failed to connect to surge API');
      } finally {
        setLoading(false);
      }
    };
    fetchTopCells();
    const interval = setInterval(fetchTopCells, 5000);
    return () => clearInterval(interval);
  }, []);

  return (
    <div className="app-container">
      <div className="header">
        <h1>AtlasRide Surge Monitor</h1>
        <span className="header-status">
          {loading ? '⏳ Loading...' : error ? `❌ ${error}` : `✅ ${topCells.length} active cells`}
        </span>
      </div>
      <div className="main-content">
        <div className="dashboard-panel">
          <Dashboard topCells={topCells} loading={loading} error={error} />
        </div>
        <div className="map-panel">
          <Map topCells={topCells} />
        </div>
      </div>
    </div>
  );
}

export default App;
