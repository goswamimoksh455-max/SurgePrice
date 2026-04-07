// FILE: ui/src/services/api.ts
import axios from 'axios';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8085/api/v1';

export const getTopSurgeCells = async () => {
    const response = await axios.get(`${API_URL}/surge/top?limit=20`);
    return response.data;
};
