// FILE: ui/src/components/Map.tsx
import { useJsApiLoader, GoogleMap, Polygon } from '@react-google-maps/api';
import { h3ToGeoBoundary } from 'h3-js';
import { SurgeCell } from '../services/api';

const containerStyle = { width: '100%', height: '100%' };
const center = { lat: 40.7589, lng: -73.9851 }; // Manhattan

interface MapProps {
  topCells: SurgeCell[];
}

// BUG-45 fix: simple error boundary for map rendering
function SafePolygon({ cell }: { cell: SurgeCell }) {
  try {
    const boundary = h3ToGeoBoundary(cell.cell_id);
    const path = boundary.map(coord => ({ lat: coord[0], lng: coord[1] }));
    const color = getSurgeColor(cell.surge_multiplier ?? 1.0);
    return (
      <Polygon
        paths={path}
        options={{
          fillColor: color,
          fillOpacity: 0.5,
          strokeColor: color,
          strokeOpacity: 0.8,
          strokeWeight: 2,
        }}
      />
    );
  } catch {
    // Skip cells with invalid H3 IDs
    return null;
  }
}

function getSurgeColor(multiplier: number): string {
  if (multiplier >= 3.0) return '#FF0000';
  if (multiplier >= 2.0) return '#FF8C00';
  if (multiplier > 1.0) return '#FFD700';
  return '#00FF00';
}

export default function Map({ topCells }: MapProps) {
  const { isLoaded } = useJsApiLoader({
    id: 'google-map-script',
    googleMapsApiKey: import.meta.env.VITE_GOOGLE_MAPS_API_KEY || ''
  });

  return isLoaded ? (
    <GoogleMap mapContainerStyle={containerStyle} center={center} zoom={13} options={{ styles: [{ featureType: 'all', elementType: 'labels', stylers: [{ visibility: 'off' }] }] }}>
      {topCells.map(cell => (
        <SafePolygon key={cell.cell_id} cell={cell} />
      ))}
    </GoogleMap>
  ) : <div className="map-loading">Loading Map...</div>;
}
