import {fileURLToPath} from 'node:url'
import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'
import vuetify from 'vite-plugin-vuetify'
import manifest from './package.json' with {type:'json'}

// modules/ 與 frontend/ 同層。學員的 Panel.vue 也應該使用 frontend 安裝的套件。
const folder = relative => fileURLToPath(new URL(relative, import.meta.url))
export default defineConfig({
  plugins: [vue(), vuetify({ autoImport: true })],
  resolve: { dedupe: Object.keys(manifest.dependencies) },
  server: { fs: { allow: [folder('./'), folder('../modules/')] } },
  build: { target: 'es2022' },
})
