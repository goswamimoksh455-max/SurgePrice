// FILE: ui/src/App.tsx
import { useState, useEffect, useRef } from 'react';
import Map from './components/Map';
import AnalyticsDashboard from './components/AnalyticsDashboard';
import { SurgeCell, StatsResponse, getTopSurgeCells, getStats } from './services/api';
import './styles/index.css';

export interface HistoryPoint {
  time: string;
  avgSurge: number;
  totalDemand: number;
  totalSupply: number;
  activeCells: number;
}

function App() {
  const [topCells, setTopCells] = useState<SurgeCell[]>([]);
  const [stats, setStats] = useState<StatsResponse | null>(null);
  const [history, setHistory] = useState<HistoryPoint[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [lastUpdated, setLastUpdated] = useState<string>('');
  const [activeTab, setActiveTab] = useState<'analytics' | 'map'>('analytics');
  const historyRef = useRef<HistoryPoint[]>([]);

  const fetchAll = async () => {
    try {
      const [topData, statsData] = await Promise.all([
        getTopSurgeCells(),
        getStats(),
      ]);
      setTopCells(topData.top_surge_cells || []);
      setStats(statsData);
      setError(null);

      const now = new Date();
      const timeLabel = now.toLocaleTimeString('en-US', { hour12: false });
      const point: HistoryPoint = {
        time: timeLabel,
        avgSurge: statsData.avg_surge || 0,
        totalDemand: statsData.total_demand || 0,
        totalSupply: statsData.total_supply || 0,
        activeCells: statsData.total_cells || 0,
      };
      historyRef.current = [...historyRef.current.slice(-29), point];
      setHistory([...historyRef.current]);
      setLastUpdated(timeLabel);
    } catch (err) {
      console.error('Fetch error:', err);
      setError('Connection failed');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchAll();
    const interval = setInterval(fetchAll, 5000);
    return () => clearInterval(interval);
  }, []);

  return (
    <div className="app-container">
      {/* ── Header ─────────────────────────────────────── */}
      <header className="header">
        <div className="header-brand">
          <span className="header-logo">⚡</span>
          <div>
            <h1>AtlasRide</h1>
            <p className="header-sub">Surge Pricing Analytics · Kafka → Spark → Redis</p>
          </div>
        </div>

        <div className="header-center">
          <button
            className={`tab-btn ${activeTab === 'analytics' ? 'active' : ''}`}
            onClick={() => setActiveTab('analytics')}
          >
            Analytics
          </button>
          <button
            className={`tab-btn ${activeTab === 'map' ? 'active' : ''}`}
            onClick={() => setActiveTab('map')}
          >
            Live Map
          </button>
        </div>

        <div className="header-status">
          {loading ? (
            <span>⏳ Connecting…</span>
          ) : error ? (
            <span style={{ color: '#E11900' }}>● Offline</span>
          ) : (
            <span>
              <span style={{ color: '#05A357' }}>●</span>{' '}
              {topCells.length} cells · {lastUpdated}
            </span>
          )}
        </div>
      </header>

      {/* ── Content ────────────────────────────────────── */}
      <main className="main-content">
        {activeTab === 'analytics' ? (
          <AnalyticsDashboard
            topCells={topCells}
            stats={stats}
            history={history}
            loading={loading}
            error={error}
          />
        ) : (
          <div className="map-full">
            <Map topCells={topCells} />
          </div>
        )}
      </main>
    </div>
  );
}

export default App;
