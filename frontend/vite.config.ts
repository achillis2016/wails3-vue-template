import { resolve } from 'path';
import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import wails from '@wailsio/runtime/plugins/vite';

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue(), wails('./bindings')],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
      '@bindings': resolve(__dirname, 'bindings'),
    },
  },
  server: {
    host: '127.0.0.1',
    port: 9245,
    strictPort: true,
  },
  build: {
    chunkSizeWarningLimit: 2000,
  },
});
