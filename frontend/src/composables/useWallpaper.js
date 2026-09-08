import { reactive } from 'vue'

// 自设壁纸：让工具从"办公后台"变成"玩家个人面板"。
// 图片只存本地（localStorage，base64），不上传、不联网。为避免超出
// localStorage 配额，导入时用 canvas 降采样并转 JPEG。
const LS_IMAGE = 'steamtools-wallpaper'
const LS_DIM = 'steamtools-wp-dim'
const LS_BLUR = 'steamtools-wp-blur'

export const wallpaper = reactive({
  image: '',      // base64 dataURL，空表示无壁纸
  dim: 45,        // 遮罩暗度 0-80（数值越大背景越暗、文字越清晰）
  blur: 0,        // 背景模糊 0-24 px
  loaded: false,
})

function apply() {
  const root = document.documentElement
  if (wallpaper.image) {
    root.style.setProperty('--wp-image', `url("${wallpaper.image}")`)
    root.classList.add('has-wallpaper')
  } else {
    root.style.removeProperty('--wp-image')
    root.classList.remove('has-wallpaper')
  }
  root.style.setProperty('--wp-dim', (Math.min(80, Math.max(0, wallpaper.dim)) / 100).toFixed(2))
  root.style.setProperty('--wp-blur', `${Math.min(24, Math.max(0, wallpaper.blur))}px`)
}

export function loadWallpaper() {
  wallpaper.image = localStorage.getItem(LS_IMAGE) || ''
  const dim = Number(localStorage.getItem(LS_DIM))
  const blur = Number(localStorage.getItem(LS_BLUR))
  if (Number.isFinite(dim)) wallpaper.dim = dim
  if (Number.isFinite(blur)) wallpaper.blur = blur
  wallpaper.loaded = true
  apply()
}

export function setDim(v) {
  wallpaper.dim = Number(v) || 0
  localStorage.setItem(LS_DIM, String(wallpaper.dim))
  apply()
}

export function setBlur(v) {
  wallpaper.blur = Number(v) || 0
  localStorage.setItem(LS_BLUR, String(wallpaper.blur))
  apply()
}

export function clearWallpaper() {
  wallpaper.image = ''
  localStorage.removeItem(LS_IMAGE)
  apply()
}

// 读取文件 → 按最长边降采样 → JPEG dataURL
function downscale(file, maxEdge, quality) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = () => reject(new Error('读取文件失败'))
    reader.onload = () => {
      const img = new Image()
      img.onerror = () => reject(new Error('图片格式无法解析'))
      img.onload = () => {
        const scale = Math.min(1, maxEdge / Math.max(img.width, img.height))
        const w = Math.max(1, Math.round(img.width * scale))
        const h = Math.max(1, Math.round(img.height * scale))
        const canvas = document.createElement('canvas')
        canvas.width = w
        canvas.height = h
        const ctx = canvas.getContext('2d')
        ctx.drawImage(img, 0, 0, w, h)
        resolve(canvas.toDataURL('image/jpeg', quality))
      }
      img.src = reader.result
    }
    reader.readAsDataURL(file)
  })
}

// 尝试写入 localStorage，配额不足时逐级压缩重试
export async function setWallpaperFromFile(file) {
  if (!file) return { ok: false, message: '未选择文件' }
  if (!/^image\//.test(file.type)) return { ok: false, message: '请选择图片文件' }
  const attempts = [
    { maxEdge: 2560, quality: 0.82 },
    { maxEdge: 1920, quality: 0.75 },
    { maxEdge: 1366, quality: 0.68 },
  ]
  let lastErr = ''
  for (const a of attempts) {
    try {
      const dataUrl = await downscale(file, a.maxEdge, a.quality)
      localStorage.setItem(LS_IMAGE, dataUrl)
      wallpaper.image = dataUrl
      apply()
      return { ok: true }
    } catch (e) {
      lastErr = e?.message || String(e)
      // 配额类错误则继续用更小尺寸重试，其它错误直接失败
      const quota = /quota|exceeded/i.test(lastErr) || e?.name === 'QuotaExceededError'
      if (!quota) return { ok: false, message: lastErr }
    }
  }
  return { ok: false, message: '图片过大，已尝试压缩仍超出本地存储限制，请换一张更小的图片' }
}
