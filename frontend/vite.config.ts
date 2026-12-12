import { fileURLToPath, URL } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig({
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  // The browser only ever talks to its own origin; dev proxies like Vercel does in production.
  server: { port: 5174, proxy: { '/api': 'http://localhost:8090' } },
  plugins: [react()],
});
