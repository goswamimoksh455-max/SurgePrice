// FILE: ui/src/services/api.ts
import axios from 'axios';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8085/api/v1';

// BUG-43 fix: proper TypeScript interface instead of any
export interface SurgeCell {
    cell_id: string;
    surge_multiplier: number;
    demand: number;
    supply: number;
    ratio: number;
    updated_at: number;
}

export interface TopSurgeResponse {
    top_surge_cells: SurgeCell[];
    count: number;
}

export const getTopSurgeCells = async (): Promise<TopSurgeResponse> => {
    const response = await axios.get<TopSurgeResponse>(`${API_URL}/surge/top?limit=20`);
    return response.data;
};

export const getSurgeForLocation = async (lat: number, lng: number) => {
    const response = await axios.get(`${API_URL}/surge?lat=${lat}&lng=${lng}`);
    return response.data;
};
