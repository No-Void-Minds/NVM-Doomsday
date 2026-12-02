import { fileURLToPath, URL } from 'node:url'

import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    host: '127.0.0.1',
    // 5174 dipakai letter. strictPort supaya Vite gagal jelas, bukan diam-diam pindah port.
    port: 5175,
    strictPort: true,
    // Satu origin seperti di belakang Nginx: /go/{slug} dijawab backend dengan redirect ke Shopee.
    proxy: {
      '/api': 'http://127.0.0.1:8082',
      '/go': 'http://127.0.0.1:8082',
    },
  },
})
