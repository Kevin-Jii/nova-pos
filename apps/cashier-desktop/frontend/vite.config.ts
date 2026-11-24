import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'node:path'

// Vite 3 cannot resolve @fontsource/inter v5 package "exports" for "*.css" subpaths
// (e.g. "@fontsource/inter/400.css"), which makes `wails dev` / `pnpm run build` fail.
const interRoot = path.resolve(__dirname, 'node_modules/@fontsource/inter')
const interCss = Object.fromEntries(
  [400, 500, 600, 700].map((weight) => [
    `@fontsource/inter/${weight}.css`,
    path.resolve(interRoot, `${weight}.css`),
  ]),
)

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
      ...interCss,
    },
  },
})
