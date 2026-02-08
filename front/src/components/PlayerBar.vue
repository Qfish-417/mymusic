<script setup lang="ts">
import { computed } from 'vue'
import { player, seek, togglePlay, stopMusic } from '../utils/player'

const has = computed(() => !!player.current)

const percent = computed(() => {
  if (!player.duration) return 0
  return Math.min(100, Math.round((player.progress / player.duration) * 100))
})

function fmt(sec: number) {
  if (!sec || Number.isNaN(sec)) return '0:00'
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${m}:${String(s).padStart(2, '0')}`
}

function onChange(e: Event) {
  const v = Number((e.target as HTMLInputElement).value)
  seek(v)
}
</script>

<template>
  <div v-if="has" class="bar">
    <div class="left">
      <div class="title">{{ player.current?.title }}</div>
      <div class="sub">{{ player.current?.artist }}<span v-if="player.current?.album"> · {{ player.current?.album }}</span></div>
    </div>

    <div class="center">
      <button class="u-btn u-btn--primary" @click="togglePlay">{{ player.playing ? '暂停' : '播放' }}</button>
      <div class="time">{{ fmt(player.progress) }} / {{ fmt(player.duration) }}</div>
      <input class="range" type="range" min="0" :max="player.duration || 0" :value="player.progress" @input="onChange" />
      <div class="pct">{{ percent }}%</div>
    </div>

    <div class="right">
      <a class="u-btn" :href="player.current?.file_path" target="_blank">下载</a>
      <button class="u-btn" style="margin-left: 8px; color: #ef4444;" @click="stopMusic">关闭</button>
    </div>
  </div>
</template>

<style scoped>
.bar {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 20;
  display: grid;
  grid-template-columns: 1fr 1.3fr auto;
  gap: 12px;
  align-items: center;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.65);
  backdrop-filter: blur(12px);
  border-top: 1px solid rgba(15, 23, 42, 0.06);
  box-shadow: 0 -18px 60px rgba(15, 23, 42, 0.08);
}
.title {
  font-weight: 900;
}
.sub {
  color: rgba(15, 23, 42, 0.65);
  font-size: 12px;
  margin-top: 2px;
}
.center {
  display: grid;
  grid-template-columns: auto auto 1fr auto;
  gap: 10px;
  align-items: center;
}
.time {
  color: rgba(15, 23, 42, 0.65);
  font-size: 12px;
}
.range {
  width: 100%;
}
.pct {
  color: rgba(15, 23, 42, 0.65);
  font-size: 12px;
}
.right {
  display: flex;
  justify-content: flex-end;
}
</style>
