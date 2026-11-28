import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'
import tailwindcss from '@tailwindcss/vite'

// admin dev server on 5174, proxying to the Go backend.
// Point the proxy at production with:
//   ADMIN_API_TARGET=https://api.aiagenthub.cc npm run dev
// (default stays local 8080 so everyday dev never touches prod data)
const target = process.env.ADMIN_API_TARGET || 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5174,
    proxy: {
      '/api': { target, changeOrigin: true },
      '/uploads': { target, changeOrigin: true },
      // seed case covers are static files served by the local Go backend
      // (prod admin rewrites /covers to the shop domain in vercel.json)
      '/covers': { target: 'http://127.0.0.1:8080', changeOrigin: true },
    },
  },
})
