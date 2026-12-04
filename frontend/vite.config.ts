import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// El backend corre en el puerto 8080. Vite reenvía (proxy) las llamadas a la API:
// el navegador solo habla con un origen (el de Vite), así que no hace falta
// habilitar CORS en el backend.
const backend = 'http://localhost:8080'
const proxy = { '/yo': backend, '/solicitudes': backend }

export default defineConfig({
  plugins: [vue()],
  server: { port: 5173, proxy }, // npm run dev
  preview: { port: 4173, proxy }, // npm run preview (sirve la versión compilada)
})
