import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src')
    }
  },
  server: {
    port: 3000,
    proxy: {
        // message-service: WebSocket + 会话 + 访客
        '/api/v1/ws': {
            target: 'http://127.0.0.1:8881',
            changeOrigin: true,
            ws: true
        },
        '/api/v1/admin/sessions': {
            target: 'http://127.0.0.1:8881',
            changeOrigin: true,
            ws: true
        },
        '/api/v1/visitor': {
            target: 'http://127.0.0.1:8881',
            changeOrigin: true
        },
        // admin-service: 管理后台 CRUD（兜底规则放最后）
      '/api': {
        target: 'http://127.0.0.1:8880',
        changeOrigin: true,
        ws: true
      }
    }
  }
})
