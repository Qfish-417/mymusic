import { reactive } from 'vue'
import type { MusicInfo } from '../api/endpoints'

export type PlayerState = {
  current: MusicInfo | null
  playing: boolean
  progress: number
  duration: number
}

const audio = new Audio()
// 让浏览器使用媒体缓存/Range
audio.preload = 'metadata'

export const player = reactive<PlayerState>({
  current: null,
  playing: false,
  progress: 0,
  duration: 0,
})

function ensureUrl(url: string) {
  // 后端返回的 file_path 通常是 /uploads/music/xxx.mp3
  // 但当前页面运行在 Vite(5173)，直接用相对路径会变成 http://localhost:5173/uploads/... 从而 404/不支持。
  // 这里强制指向后端 8888。
  if (!url) return url
  if (url.startsWith('http://') || url.startsWith('https://')) return url
  if (!url.startsWith('/')) url = '/' + url
  return `http://127.0.0.1:8888${url}`
}

audio.addEventListener('timeupdate', () => {
  player.progress = audio.currentTime || 0
})

audio.addEventListener('durationchange', () => {
  player.duration = audio.duration || 0
})

audio.addEventListener('ended', () => {
  player.playing = false
})

audio.addEventListener('play', () => {
  player.playing = true
})

audio.addEventListener('pause', () => {
  player.playing = false
})

export async function playMusic(m: MusicInfo) {
  player.current = m
  const src = ensureUrl(m.file_path)
  audio.src = src
  try {
    await audio.play()
  } catch (e: any) {
    console.error('[Player] play failed', e)
    // 可选：把错误抛到外层，让页面显示提示
    throw new Error(`播放失败: ${e.message || '未知错误'} (URL=${src})`)
  }
}

export function togglePlay() {
  if (!player.current) return
  if (audio.paused) void audio.play()
  else audio.pause()
}

export function seek(sec: number) {
  audio.currentTime = sec
}

export function stopMusic() {
  audio.pause()
  audio.src = ''
  player.current = null
  player.playing = false
  player.progress = 0
  player.duration = 0
}
