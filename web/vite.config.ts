import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import path from 'path'
import viteCompression from 'vite-plugin-compression';

// https://vitejs.dev/config/
export default defineConfig(({ mode }) => ({
  define: {
    'process.env.NODE_ENV': JSON.stringify(mode),
  },
  plugins: [
    vue(),
    tailwindcss(),
    viteCompression({
      verbose: true,
      disable: false,
      threshold: 10240,
      algorithm: 'gzip',
      ext: '.gz',
    }),
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src'),
    },
  },
  server: {
    port: 3000,
    proxy: {
      '/datax/api': {
        target: 'http://127.0.0.1:28080',
        // 保持浏览器 Host：后端 CORS 中间件用 Origin==Host 判定同源，
        // 改写 Host 会让所有带 Origin 的请求被判为跨域并返回 403。
        changeOrigin: false,
        rewrite: (path) => path.replace(/^\/datax/, ''),
      },
      '/datax/ws': {
        target: 'ws://127.0.0.1:28080',
        ws: true,
        changeOrigin: false,
        rewrite: (path) => path.replace(/^\/datax/, ''),
      },
    },
  },
  build: {
    outDir: 'dist',
    assetsDir: 'assets',
    minify: 'terser',
    terserOptions: {
      compress: {
        drop_console: true,
        drop_debugger: true
      }
    },
    sourcemap: false,
    chunkSizeWarningLimit: 1500,
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (!id.includes('node_modules')) return
          if (/[\\/]node_modules[\\/](vue|@vue|vue-router|pinia)[\\/]/.test(id)) {
            return 'vue-vendor'
          }
          if (/[\\/]node_modules[\\/](echarts|zrender)[\\/]/.test(id)) {
            return 'echarts-vendor'
          }
          if (/[\\/]node_modules[\\/]@xterm[\\/]/.test(id)) {
            return 'xterm-vendor'
          }
          if (/[\\/]node_modules[\\/]reka-ui[\\/]/.test(id)) {
            return 'reka-vendor'
          }
          if (/[\\/]node_modules[\\/]@lucide[\\/]vue[\\/]/.test(id)) {
            return 'lucide-vendor'
          }
        },
      },
    },
  },
  base: '/datax/',
}))
