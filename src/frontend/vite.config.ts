import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@vue/test-utils': fileURLToPath(new URL('./node_modules/@vue/test-utils/dist/vue-test-utils.esm-bundler.mjs', import.meta.url)),
    },
  },
  server: {
    host: '127.0.0.1',
    port: 15190,
    fs: {
      allow: ['../..'],
    },
    proxy: {
      '/api': 'http://127.0.0.1:18090',
      '/mcp': 'http://127.0.0.1:18090',
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    target: 'es2022',
  },
  test: {
    environment: 'jsdom',
    include: ['../../test/frontend/**/*.spec.ts'],
    testTimeout: 15000,
  },
})
