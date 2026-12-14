import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

// 试构建与正式包使用同一版本，避免未打标签时显示上一版。
const { info } = JSON.parse(readFileSync(path.join(root, 'wails.json'), 'utf8'))

function appBuildTime() {
  try {
    return execFileSync('git', ['log', '-1', '--format=%cs', 'HEAD'], { cwd: root, encoding: 'utf8' }).trim()
  } catch {
    return new Date().toISOString().slice(0, 10)
  }
}

export default defineConfig({
  plugins: [vue()],
  define: {
    __APP_VERSION__: JSON.stringify(info.productVersion),
    __APP_BUILD_TIME__: JSON.stringify(appBuildTime()),
  },
})
