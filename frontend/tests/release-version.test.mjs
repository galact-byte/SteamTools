import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import config from '../vite.config.js'

const read = path => readFileSync(new URL('../../' + path, import.meta.url), 'utf8')
const { info } = JSON.parse(read('wails.json'))

test('手账、Windows 文件和产品版本与 Wails 发布版本一致', () => {
  assert.equal(JSON.parse(config.define.__APP_VERSION__), info.productVersion)
  const resource = JSON.parse(read('build/windows/info.json'))
  assert.equal(resource.fixed.file_version, '{{.Info.ProductVersion}}')
  assert.equal(resource.fixed.product_version, resource.fixed.file_version)
  const strings = resource.info['0804']
  assert.equal(strings.FileVersion, resource.fixed.file_version)
  assert.equal(strings.ProductVersion, resource.fixed.product_version)
})

test('安装器保留旧版安装目录与卸载标识，不递归删除安装目录', () => {
  const installer = read('build/windows/installer/project.nsi')
  assert.ok(installer.includes('!define UNINST_KEY_NAME "SingSingSteamTools"'))
  assert.ok(installer.includes('InstallDir "$PROGRAMFILES64\\SingSing\\${INFO_PRODUCTNAME}"'))
  assert.doesNotMatch(installer, /RMDir\s+\/r\b/i)
})
