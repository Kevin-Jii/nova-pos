import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import path from 'node:path'

// Vite 3 cannot resolve @fontsource/inter v5 package "exports" for "*.css" subpaths
// (e.g. "@fontsource/inter/400.css"), which makes `wails3 dev` / `pnpm run build` fail.
const interRoot = path.resolve(__dirname, 'node_modules/@fontsource/inter')
const interCss = Object.fromEntries(
  [400, 500, 600, 700].map((weight) => [
    `@fontsource/inter/${weight}.css`,
    path.resolve(interRoot, `${weight}.css`),
  ]),
)

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  plugins: [
    vue(),
    AutoImport({
      imports: [
        'vue',
        'pinia',
        { from: '@/lib/money', imports: ['money', 'parseYuan'] },
      ],
      dirs: ['src/composables', 'src/stores'],
      dts: 'src/auto-imports.d.ts',
      vueTemplate: true,
    }),
    Components({
      dirs: ['src/components'],
      extensions: ['vue'],
      deep: true,
      dts: 'src/components.d.ts',
    }),
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
      ...interCss,
    },
  },
})
