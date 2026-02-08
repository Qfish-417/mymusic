<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  name?: string
  src?: string | null
  size?: number
}>()

const sizePx = computed(() => props.size ?? 32)

const initials = computed(() => {
  const n = (props.name ?? '').trim()
  if (!n) return 'U'
  // 取前两个字符（兼容中文/英文）
  return Array.from(n).slice(0, 2).join('')
})
</script>

<template>
  <div class="avatar" :style="{ width: sizePx + 'px', height: sizePx + 'px' }" title="avatar">
    <img v-if="src" :src="src" alt="avatar" />
    <div v-else class="fallback">{{ initials }}</div>
  </div>
</template>

<style scoped>
.avatar {
  border-radius: 999px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.22);
  background: linear-gradient(135deg, rgba(99, 102, 241, 0.28), rgba(236, 72, 153, 0.22));
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.25);
  flex: 0 0 auto;
}
.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.fallback {
  width: 100%;
  height: 100%;
  display: grid;
  place-items: center;
  font-weight: 800;
  color: rgba(255, 255, 255, 0.95);
  letter-spacing: 0.2px;
}
</style>
