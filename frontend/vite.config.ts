import { defineConfig } from 'vite'
import svelte from '@sveltejs/vite-plugin-svelte'
import { fileURLToPath } from 'node:url'
import { rename } from 'node:fs'

function fixPath(p) {
  return p
}
export default defineConfig({
  plugins: [svelte()],
  css: {
    preprocessorOptions: {
     scss: {
        furtherOptions: true
      }
    }
  },
  resolve: {
    alias: {
      '@': fileURLToPath new URL('./src', import.meta.url)
    }
  }
})
