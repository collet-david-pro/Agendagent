import { cpSync, existsSync } from 'node:fs'
import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// Fichiers annexes de PDF.js (polices, images compressées), servis hors ligne.
const pdfjs = 'node_modules/pdfjs-dist'
for (const d of ['cmaps', 'standard_fonts', 'wasm', 'iccs'])
  if (existsSync(`${pdfjs}/${d}`)) cpSync(`${pdfjs}/${d}`, `public/pdfjs/${d}`, { recursive: true })

// Interface embarquée dans l'exécutable par Wails (frontend/dist).
export default defineConfig({ plugins: [svelte()], build: { chunkSizeWarningLimit: 2000 } })
