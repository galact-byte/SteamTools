import { reactive } from 'vue'

// 工作区背景：让工具从"办公后台"变成"玩家个人面板"。
// 图片存在本地配置目录（后端 %AppData%/SteamTools/），前端只拿 HTTP 地址，
// 不上传、不联网、不压缩原图。

const FILL_MODES = {
  cover: { size: 'cover', repeat: 'no-repeat', position: 'center' },
  contain: { size: 'contain', repeat: 'no-repeat', position: 'center' },
  center: { size: 'auto', repeat: 'no-repeat', position: 'center' },
  tile: { size: 'auto', repeat: 'repeat', position: 'top left' },
}

export const wallpaper = reactive({
  enabled: false,
  file: '',
  stamp: 0,
  mask: 0.70,     // 遮罩浓度 0-1，越大越接近纯主题色（文字越清晰）
  blur: 0,        // 背景模糊 0-20 px
  panel: 0.62,    // 面板不透明度 0.15-1
  fillMode: 'cover',
  loaded: false,
  available: false, // 后端绑定是否可用（浏览器 dev 环境下为 false）
})

// 旧版把 base64 图片和参数塞在 localStorage 里，这里只用于一次性迁移。
const LS_IMAGE = 'steamtools-wallpaper'
const LS_DIM = 'steamtools-wp-dim'
const LS_BLUR = 'steamtools-wp-blur'

function bindings() {
  return window?.go?.main?.App || null
}

function assign(s) {
  if (!s) return
  wallpaper.enabled = !!s.enabled
  wallpaper.file = s.file || ''
  wallpaper.stamp = s.stamp || 0
  if (Number.isFinite(s.mask)) wallpaper.mask = s.mask
  if (Number.isFinite(s.blur)) wallpaper.blur = s.blur
  if (Number.isFinite(s.panel)) wallpaper.panel = s.panel
  if (s.fillMode) wallpaper.fillMode = s.fillMode
  apply()
}

function apply() {
  const root = document.documentElement
  const on = wallpaper.enabled && !!wallpaper.file
  if (on) {
    // stamp 做缓存 key：换图后文件名可能不变，不带它 WebView 会一直显示旧图。
    root.style.setProperty('--wp-image', `url("/__wallpaper?v=${wallpaper.stamp}")`)
    root.classList.add('has-wallpaper')
  } else {
    root.style.removeProperty('--wp-image')
    root.classList.remove('has-wallpaper')
  }
  const fill = FILL_MODES[wallpaper.fillMode] || FILL_MODES.cover
  root.style.setProperty('--wp-size', fill.size)
  root.style.setProperty('--wp-repeat', fill.repeat)
  root.style.setProperty('--wp-position', fill.position)
  root.style.setProperty('--wp-mask', wallpaper.mask.toFixed(2))
  root.style.setProperty('--wp-panel', wallpaper.panel.toFixed(2))
  root.style.setProperty('--wp-blur', `${wallpaper.blur}px`)
  // 模糊把边缘晕开会漏出底色，只有铺满模式才补偿放大，其余模式放大会破坏构图。
  const scale = wallpaper.blur > 0 && wallpaper.fillMode === 'cover'
    ? (1 + wallpaper.blur * 0.006).toFixed(3)
    : '1'
  root.style.setProperty('--wp-scale', scale)
}

// migrateLegacy 把旧版 localStorage 里的壁纸搬到后端，成功与否都清掉旧键，
// 避免每次启动都重试一个坏数据。
async function migrateLegacy(api) {
  const dim = Number(localStorage.getItem(LS_DIM) ?? NaN)
  const blur = Number(localStorage.getItem(LS_BLUR) ?? NaN)
  const image = localStorage.getItem(LS_IMAGE) || ''
  if (!image && !Number.isFinite(dim) && !Number.isFinite(blur)) return null

  let next = null
  if (image && api.ImportWallpaperDataURL) {
    try {
      next = await api.ImportWallpaperDataURL(image)
    } catch {
      next = null
    }
  }
  // 旧的 dim 是 0-80 的"暗度"，与新的 0-1 遮罩浓度同向，量纲换算即可。
  const patch = { ...(next || wallpaper) }
  if (Number.isFinite(dim)) patch.mask = Math.min(1, Math.max(0, dim / 100))
  if (Number.isFinite(blur)) patch.blur = Math.min(20, Math.max(0, blur))
  localStorage.removeItem(LS_IMAGE)
  localStorage.removeItem(LS_DIM)
  localStorage.removeItem(LS_BLUR)
  try {
    return await api.SaveWallpaperSettings(toDTO(patch))
  } catch {
    return next
  }
}

function toDTO(s) {
  return {
    enabled: !!s.enabled,
    file: s.file || '',
    stamp: s.stamp || 0,
    mask: Number(s.mask) || 0,
    blur: Math.round(Number(s.blur) || 0),
    panel: Number(s.panel) || 0.62,
    fillMode: s.fillMode || 'cover',
  }
}

export async function loadWallpaper() {
  const api = bindings()
  wallpaper.available = !!(api && api.GetWallpaper)
  if (!wallpaper.available) {
    wallpaper.loaded = true
    apply()
    return
  }
  try {
    const migrated = await migrateLegacy(api)
    const saved = migrated || (await api.GetWallpaper())
    // 已保存的图片在每次启动时默认启用；本次运行仍可手动关闭。
    assign({ ...saved, enabled: !!saved?.file })
  } catch {
    // 壁纸只是外观增强，读失败就当没设置，不打断启动。
  }
  wallpaper.loaded = true
  apply()
}

async function patch(fields) {
  Object.assign(wallpaper, fields)
  apply()
  const api = bindings()
  if (!api?.SaveWallpaperSettings) return { ok: true }
  try {
    assign(await api.SaveWallpaperSettings(toDTO(wallpaper)))
    return { ok: true }
  } catch (e) {
    return { ok: false, message: e?.message || String(e) }
  }
}

export const setMask = (v) => patch({ mask: Math.min(1, Math.max(0, Number(v) || 0)) })
export const setBlur = (v) => patch({ blur: Math.min(20, Math.max(0, Math.round(Number(v) || 0))) })
export const setPanel = (v) => patch({ panel: Math.min(1, Math.max(0.15, Number(v) || 0.62)) })
export const setFillMode = (v) => patch({ fillMode: FILL_MODES[v] ? v : 'cover' })
export const setEnabled = (v) => patch({ enabled: !!v })

export async function pickWallpaperImage() {
  const api = bindings()
  if (!api?.ChooseWallpaperImage) return { ok: false, message: '当前环境不支持选择图片' }
  try {
    assign(await api.ChooseWallpaperImage())
    return { ok: true }
  } catch (e) {
    return { ok: false, message: e?.message || String(e) }
  }
}

// 在线下载也必须走 assign/apply，单独更新 reactive 对象不会更新根节点 CSS。
export async function applyOnlineWallpaper(url) {
  try {
    const api = bindings()
    if (!api?.ApplyWallhavenWallpaper) throw new Error('桌面接口尚未就绪')
    const saved = await api.ApplyWallhavenWallpaper(url)
    if (!saved?.enabled || !saved.file || !saved.stamp) throw new Error('后端未返回有效壁纸')
    await new Promise((resolve, reject) => {
      const image = new Image()
      const timer = setTimeout(() => finish(new Error('壁纸显示加载超时，请重试')), 20000)
      function finish(error) {
        clearTimeout(timer)
        image.onload = image.onerror = null
        if (error) reject(error)
        else resolve()
      }
      image.onload = () => finish()
      image.onerror = () => finish(new Error('壁纸已下载，但显示加载失败，请重试'))
      image.src = `/__wallpaper?v=${saved.stamp}`
    })
    assign(saved)
    return { ok: true }
  } catch (e) {
    return { ok: false, message: e?.message || String(e) }
  }
}

export async function clearWallpaper() {
  const api = bindings()
  if (!api?.ClearWallpaperImage) {
    assign({ ...wallpaper, file: '', stamp: 0, enabled: false })
    return { ok: true }
  }
  try {
    assign(await api.ClearWallpaperImage())
    return { ok: true }
  } catch (e) {
    return { ok: false, message: e?.message || String(e) }
  }
}
