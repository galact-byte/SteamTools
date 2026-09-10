import { test } from 'node:test'
import assert from 'node:assert/strict'
import * as wp from '../src/composables/useWallpaper.js'

test('在线应用同步 DOM 背景，失败不提示成功或修改当前显示', async () => {
 const styles = new Map(), classes = new Set()
 globalThis.document = { documentElement: { style: {setProperty:(k,v)=>styles.set(k,v), removeProperty:k=>styles.delete(k)}, classList:{add:k=>classes.add(k),remove:k=>classes.delete(k)} } }
 globalThis.Image = class { set src(v) { this.url=v; queueMicrotask(()=>this.onload()) } }
 globalThis.window = {go:{main:{App:{ApplyWallhavenWallpaper: async()=>({enabled:true,file:'wallpaper.jpg',stamp:42,mask:0.7,panel:0.62,blur:0,fillMode:'cover'})}}}}
 assert.equal(typeof wp.applyOnlineWallpaper, 'function')
 assert.deepEqual(await wp.applyOnlineWallpaper('https://w.wallhaven.cc/full/test.jpg'), {ok:true})
 assert.equal(styles.get('--wp-image'), 'url("/__wallpaper?v=42")')
 assert.ok(classes.has('has-wallpaper'))
 globalThis.Image = class { set src(v) { queueMicrotask(()=>this.onerror()) } }
 const result = await wp.applyOnlineWallpaper('https://w.wallhaven.cc/full/test.jpg')
 assert.equal(result.ok,false)
 assert.match(result.message,/显示|加载/)
 assert.equal(styles.get('--wp-image'), 'url("/__wallpaper?v=42")')
})
