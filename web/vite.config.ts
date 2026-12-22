import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

// The commercial edition (SMARTLDAR_EDITION=pro) adds the parts in src/pro; the open edition
// resolves '@pro' to an empty module (docs/editions.md).
const pro = process.env.SMARTLDAR_EDITION === 'pro'
if (pro && !existsSync(new URL('./src/pro/index.ts', import.meta.url))) throw new Error('SMARTLDAR_EDITION=pro needs src/pro')
const src = (p: string) => fileURLToPath(new URL('./src/' + p, import.meta.url))

// The production build goes into the Go server, which embeds and serves it.
export default defineConfig({
  plugins: [vue()],
  base: '/',
  resolve: { alias: { '@pro': src(pro ? 'pro/index.ts' : 'edition/open.ts'), '@': src('') } },
  server: { port: 5174, proxy: { '/api': 'http://127.0.0.1:18650' } },
  build: {
    outDir: '../server/internal/webui/dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 1500,
    rollupOptions: {
      output: {
        manualChunks: { echarts: ['echarts'], element: ['element-plus'] },
      },
    },
  },
})
