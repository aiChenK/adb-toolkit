import { fileURLToPath, URL } from 'node:url';
import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  server: {
    port: 8080,
    proxy: {
      '^/(adb|devices|ip)(?:[/?]|$)': {
        target: 'http://127.0.0.1:8088',
        // 保留开发页面的 Host，供后端核对浏览器 Origin。
        changeOrigin: false
      }
    }
  },
  build: {
    target: 'es2020',
    sourcemap: false
  }
});
