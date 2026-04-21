// FILE: ui/src/services/api.ts
import axios from 'axios';

const API_URL = import.meta.env.VITE_API_URL || '/api/v1';

// ---------- Types ----------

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

export interface StatsResponse {
    total_cells: number;
    total_demand: number;
    total_supply: number;
    avg_surge: number;
    max_surge: number;
    min_surge: number;
    distribution: Record<string, number>;
    cells: SurgeCell[];
}

// ---------- API calls ----------

export const getTopSurgeCells = async (): Promise<TopSurgeResponse> => {
    const response = await axios.get<TopSurgeResponse>(`${API_URL}/surge/top?limit=50`);
    return response.data;
};

export const getSurgeForLocation = async (lat: number, lng: number) => {
    const response = await axios.get(`${API_URL}/surge?lat=${lat}&lng=${lng}`);
    return response.data;
};

export const getStats = async (): Promise<StatsResponse> => {
    const response = await axios.get<StatsResponse>(`${API_URL}/stats`);
    return response.data;
};

