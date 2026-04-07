// FILE: ui/src/App.tsx
import { useState, useEffect } from 'react';
import Map from './components/Map';
import Dashboard from './components/Dashboard';
import { getTopSurgeCells } from './services/api';
import './styles/index.css';

function App() {
  const [topCells, setTopCells] = useState([]);

  useEffect(() => {
    const fetchTopCells = async () => {
      try {
        const data = await getTopSurgeCells();
        setTopCells(data.top_surge_cells || []);
      } catch (err) {
        console.error('Error fetching surge data:', err);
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
      </div>
      <div className="main-content">
        <div className="dashboard-panel">
          <Dashboard topCells={topCells} />
        </div>
        <div className="map-panel">
          <Map topCells={topCells} />
        </div>
      </div>
    </div>
  );
}

export default App;
