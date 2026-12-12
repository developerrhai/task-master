// Same origin everywhere: vite.config.ts (dev) and vercel.json (production) proxy /api to the backend.
export const env = { API_URL: import.meta.env.VITE_API_BASE_URL || '/api/v1' };
