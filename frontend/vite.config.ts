import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import wails from '@wailsio/runtime/plugins/vite'
import { codeInspectorPlugin } from 'code-inspector-plugin'

// Vite 8 的打包内核是 Rolldown，JS/TS 转译与压缩由 Oxc 承担。
// https://vite.dev/config/
export default defineConfig({
  server: {
    host: '127.0.0.1',
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  // 用 Oxc 做 TS/JSX 转译（Vite 8 默认，此处显式声明，便于后续定制）
  oxc: {
    target: 'esnext',
  },
  build: {
    target: 'esnext',
    // Rolldown 打包 + Oxc 压缩（terser / esbuild 仍可按需切换）
    minify: 'oxc',
    // CSS 压缩交给 lightningcss，避免再引入一套 JS 压缩器
    cssMinify: 'lightningcss',
    sourcemap: false,
    reportCompressedSize: true,
  },
  plugins: [
    vue(),
    tailwindcss(),
    wails('./src/bindings'),
    codeInspectorPlugin({
      bundler: 'vite',
      hideConsole: true,
    }),
  ],
})
