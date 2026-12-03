/**
 * Vite 构建配置。
 *
 * 关键约束：
 * - 端口由 Wails 通过 `WAILS_VITE_PORT` 注入，`strictPort` 保证端口被占用时直接失败，
 *   而不是静默换端口导致 Wails 连不上开发服务器；
 * - 打包/压缩走 Vite 8 默认的 Rolldown + Oxc 组合，不再额外安装 terser；
 * - `wails("./src/bindings")` 插件负责监听 bindings 目录变化并触发热更新。
 */
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import wails from '@wailsio/runtime/plugins/vite'
import path from 'path'

// https://vitejs.dev/config/
export default defineConfig({
  server: {
    host: '127.0.0.1',
    // Wails 启动 dev 模式时会注入端口；独立启动 vite 时回落到 9245
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  resolve: {
    alias: {
      // '@' 指向 src，全量源码统一用别名导入，避免相对路径层级混乱
      '@': path.resolve(import.meta.dirname, './src'),
    },
    // 默认值就是这个，可不写；写出来更稳
    extensions: ['.mjs', '.js', '.mts', '.ts', '.jsx', '.tsx', '.json'],
  },
  build: {
    outDir: 'dist',
    // Vite 8 默认用 Oxc 压缩（Rolldown 打包），无需额外依赖；terser/esbuild 仅作为可选替代
    minify: 'oxc',
    // 禁用 gzip 压缩大小报告，可略微减少打包时间
    reportCompressedSize: false,
    // 规定触发警告的 chunk 大小
    // chunkSizeWarningLimit: 2000,
    chunkSizeWarningLimit: 4000,
    rollupOptions: {
      output: {
        // Oxc 压缩细节：生产构建去掉 console.* 与 debugger
        minify: {
          compress: {
            dropConsole: true,
            dropDebugger: true,
          },
        },
        // 静态资源分目录输出，便于排查产物与设置缓存策略
        chunkFileNames: 'assets/js/[name]-[hash].js',
        entryFileNames: 'assets/js/[name]-[hash].js',
        assetFileNames: 'assets/[ext]/[name]-[hash].[ext]',
      },
    },
  },
  // wails 插件以 bindings 目录为监听目标，Go 侧重新生成 bindings 后前端类型可即时更新
  plugins: [vue(), wails('./src/bindings')],
})
