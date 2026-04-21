import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig(({ mode }) => {
    // Load env variables based on `mode` in the current working directory.
    const env = loadEnv(mode, process.cwd(), '')
    // Extract origin from VITE_API_URL or fallback to backend port 8085
    const apiOrigin = env.VITE_API_URL ? new URL(env.VITE_API_URL).origin : 'http://localhost:8085';

    return {
        plugins: [react()],
        server: {
            proxy: {
                '/api': {
                    target: apiOrigin,
                    changeOrigin: true,
                }
            }
        }
    }
})