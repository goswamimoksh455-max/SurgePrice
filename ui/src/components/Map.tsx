// FILE: ui/src/components/Map.tsx
import { useJsApiLoader, GoogleMap, Polygon } from '@react-google-maps/api';
import { cellToBoundary } from 'h3-js';

const containerStyle = { width: '100%', height: '100%' };
const center = { lat: 40.7589, lng: -73.9851 }; // Manhattan

export default function Map({ topCells }: { topCells: any[] }) {
  const { isLoaded } = useJsApiLoader({
    id: 'google-map-script',
    googleMapsApiKey: import.meta.env.VITE_GOOGLE_MAPS_API_KEY || ''
  });

  const getSurgeColor = (multiplier: number) => {
    if (multiplier >= 3.0) return '#FF0000';
    if (multiplier >= 2.0) return '#FF8C00';
    if (multiplier > 1.0) return '#FFD700';
    return '#00FF00';
  };

  return isLoaded ? (
    <GoogleMap mapContainerStyle={containerStyle} center={center} zoom={13} options={{ styles: [{ featureType: 'all', elementType: 'labels', stylers: [{ visibility: 'off' }] }] }}>
      {topCells.map(cell => {
        const boundary = cellToBoundary(cell.cell_id);
        const path = boundary.map(coord => ({ lat: coord[0], lng: coord[1] }));
        return (
          <Polygon
            key={cell.cell_id}
            paths={path}
            options={{
              fillColor: getSurgeColor(cell.surge_multiplier),
              fillOpacity: 0.5,
              strokeColor: getSurgeColor(cell.surge_multiplier),
              strokeOpacity: 0.8,
              strokeWeight: 2,
            }}
          />
        );
      })}
    </GoogleMap>
  ) : <div>Loading Map...</div>;
}
