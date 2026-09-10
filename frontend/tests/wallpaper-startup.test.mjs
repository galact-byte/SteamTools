import { test } from 'node:test'
import assert from 'node:assert/strict'
import * as wp from '../src/composables/useWallpaper.js'

test('启动有图片自动启用，无旧配置不写回；关闭仅影响当前运行', async () => {
 const classes = new Set()
 globalThis.document = {documentElement:{style:{setProperty(){},removeProperty(){}},classList:{add:k=>classes.add(k),remove:k=>classes.delete(k)}}}
 globalThis.localStorage = {getItem:()=>null,removeItem(){}}
 let saves = 0
 let saved = {enabled:false,file:'wallpaper.jpg',stamp:42,mask:0.7,blur:3,panel:0.62,fillMode:'cover'}
 globalThis.window = {go:{main:{App:{GetWallpaper:async()=>saved,SaveWallpaperSettings:async s=>{saves++;saved={...s};return saved}}}}}
 await wp.loadWallpaper()
 assert.equal(saves,0)
 assert.equal(wp.wallpaper.enabled,true)
 assert.equal(wp.wallpaper.mask,0.7)
 assert.ok(classes.has('has-wallpaper'))
 await wp.setEnabled(false)
 assert.equal(wp.wallpaper.enabled,false)
 await wp.loadWallpaper()
 assert.equal(wp.wallpaper.enabled,true)
 saved={...saved,file:'',enabled:false}
 await wp.loadWallpaper()
 assert.equal(wp.wallpaper.enabled,false)
 assert.equal(classes.has('has-wallpaper'),false)
})
