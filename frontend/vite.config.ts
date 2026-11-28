import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import wails from "@wailsio/runtime/plugins/vite";
import path from 'path'

// https://vitejs.dev/config/
export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  resolve: {
    alias: {
      '@': path.resolve(import.meta.dirname, './src')
    },
    // 默认值就是这个，可不写；写出来更稳
    extensions: ['.mjs', '.js', '.mts', '.ts', '.jsx', '.tsx', '.json']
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
        // Static resource classification and packaging
        chunkFileNames: 'assets/js/[name]-[hash].js',
        entryFileNames: 'assets/js/[name]-[hash].js',
        assetFileNames: 'assets/[ext]/[name]-[hash].[ext]',
      },
    },
  },
  plugins: [vue(), wails("./src/bindings")],
});
