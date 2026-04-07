// FILE: ui/src/components/Dashboard.tsx
export default function Dashboard({ topCells }: { topCells: any[] }) {
  return (
    <div className="dashboard">
      <h2>Top Surge Areas</h2>
      {topCells.length === 0 ? (
        <p>No active surge.</p>
      ) : (
        <ul className="surge-list">
          {topCells.map((cell) => (
            <li key={cell.cell_id} className="surge-item">
              <span className="cell-id">{cell.cell_id.substring(0, 8)}...</span>
              <span className="multiplier">{cell.surge_multiplier.toFixed(2)}x</span>
              <span className="demand-supply">D:{cell.demand} / S:{cell.supply}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
