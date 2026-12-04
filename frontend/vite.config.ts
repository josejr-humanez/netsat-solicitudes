import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Proxy al backend (8080): el navegador habla con un solo origen, así que el
// backend no necesita CORS.
const backend = 'http://localhost:8080'
const proxy = { '/yo': backend, '/solicitudes': backend }

export default defineConfig({
  plugins: [vue()],
  server: { port: 5173, proxy }, // npm run dev
  preview: { port: 4173, proxy }, // npm run preview (sirve la versión compilada)
})
