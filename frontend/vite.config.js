import { execSync } from 'node:child_process'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function git(cmd, fallback = '') {
  try {
    return execSync(cmd, { encoding: 'utf8', cwd: root }).trim()
  } catch {
    return fallback
  }
}

function appVersion() {
  return git('git describe --tags --abbrev=0', '0.0.0').replace(/^v/i, '')
}

function appBuildTime() {
  const tag = git('git describe --tags --abbrev=0')
  if (!tag) return new Date().toISOString().slice(0, 10)
  return git(`git log -1 --format=%cs ${tag}`, new Date().toISOString().slice(0, 10))
}

export default defineConfig({
  plugins: [vue()],
  define: {
    __APP_VERSION__: JSON.stringify(appVersion()),
    __APP_BUILD_TIME__: JSON.stringify(appBuildTime()),
  },
})
