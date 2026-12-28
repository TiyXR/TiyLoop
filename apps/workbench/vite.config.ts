import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { viteSingleFile } from 'vite-plugin-singlefile'

export default defineConfig({
  plugins: [vue(), viteSingleFile()],
  build: {
    outDir: '../../artifacts/design/workbench',
    emptyOutDir: false,
    license: { fileName: 'licenses.md' },
  },
})
