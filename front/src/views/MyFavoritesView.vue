<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { favoriteMusic, getMyFavorites, likeMusic, type MusicInfo } from '../api/endpoints'
import { useAuthStore } from '../stores/auth'
import { playMusic, player, togglePlay } from '../utils/player'

const auth = useAuthStore()

const loading = ref(false)
const errMsg = ref('')

const page = ref(1)
const pageSize = ref(20)
const list = ref<MusicInfo[]>([])
const total = ref(0)

function coverUrl(id: number) {
  return `/v1/music/${id}/cover?v=${Date.now()}`
}

async function fetchList() {
  loading.value = true
  errMsg.value = ''
  try {
    const resp = await getMyFavorites({ page: page.value, page_size: pageSize.value })
    list.value = resp.list
    total.value = resp.total
  } catch (e: any) {
    errMsg.value = e?.message ?? '加载失败'
  } finally {
    loading.value = false
  }
}

async function onLike(item: MusicInfo) {
  errMsg.value = ''
  if (!auth.isAuthed) {
    errMsg.value = '请先登录后再点赞'
    return
  }
  try {
    const resp = await likeMusic(item.id)
    item.is_liked = resp.is_liked
    item.like_count = resp.like_count
  } catch (e: any) {
    errMsg.value = e?.message ?? '操作失败'
  }
}

async function onFav(item: MusicInfo) {
  errMsg.value = ''
  if (!auth.isAuthed) {
    errMsg.value = '请先登录后再收藏'
    return
  }
  try {
    const resp = await favoriteMusic(item.id)
    item.is_favorited = resp.is_favorited
    item.favorite_count = resp.favorite_count
    // 取消收藏后从列表中移除
    if (!item.is_favorited) {
      list.value = list.value.filter((m) => m.id !== item.id)
      total.value = Math.max(0, total.value - 1)
    }
  } catch (e: any) {
    errMsg.value = e?.message ?? '操作失败'
  }
}

function isPlaying(m: MusicInfo) {
  return player.current?.id === m.id && player.playing
}

async function onPlay(m: MusicInfo) {
  errMsg.value = ''
  try {
    if (player.current?.id === m.id) {
      togglePlay()
      return
    }
    await playMusic(m)
  } catch (e: any) {
    errMsg.value = e?.message ?? '播放失败'
  }
}

onMounted(fetchList)
</script>

<template>
  <section class="hero u-card">
    <div class="u-row" style="align-items: flex-end">
      <div>
        <h1 class="heroTitle">我的收藏</h1>
        <p class="u-subtitle">共 {{ total }} 首（点击标题进入详情/评论，点击播放按钮播放）</p>
      </div>
      <button class="u-btn" :disabled="loading" @click="fetchList">刷新</button>
    </div>
  </section>

  <div v-if="errMsg" class="u-alert u-alert--error" style="margin-top: 12px">{{ errMsg }}</div>

  <div v-if="loading" class="u-muted" style="margin-top: 10px">加载中...</div>

  <div v-else class="list" style="margin-top: 12px">
    <div v-for="m in list" :key="m.id" class="row u-card">
      <div class="cover" @click="$router.push(`/music/${m.id}`)">
        <img class="coverImg" :src="coverUrl(m.id)" alt="cover" />
      </div>

      <div class="info" @click="onPlay(m)" style="cursor: pointer;">
        <div class="title">
          {{ m.title }}
          <span v-if="m.category" class="badge">{{ m.category }}</span>
        </div>
        <div class="sub">{{ m.artist }}<span v-if="m.album"> · {{ m.album }}</span></div>
      </div>

      <div class="ops" @click.stop>
        <button class="u-btn u-btn--primary" @click="onPlay(m)">{{ isPlaying(m) ? '暂停' : '播放' }}</button>
        <button class="u-btn" @click="onLike(m)">{{ m.is_liked ? '已赞' : '点赞' }} {{ m.like_count }}</button>
        <button class="u-btn" @click="onFav(m)">{{ m.is_favorited ? '已藏' : '取消收藏' }} {{ m.favorite_count }}</button>
        <RouterLink class="u-btn" :to="`/music/${m.id}`">评论</RouterLink>
      </div>
    </div>

    <div v-if="!list.length" class="u-muted" style="margin-top: 8px">暂无收藏</div>
  </div>
</template>

<style scoped>
.hero {
  background: radial-gradient(700px 260px at 10% 0%, rgba(37, 99, 235, 0.10), transparent 55%),
    radial-gradient(700px 260px at 90% 10%, rgba(6, 182, 212, 0.08), transparent 55%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.95), rgba(255, 255, 255, 0.85));
}
.heroTitle {
  margin: 0;
  font-size: 32px;
  letter-spacing: 0.2px;
}

.list {
  display: grid;
  gap: 10px;
}

.row {
  display: grid;
  grid-template-columns: 96px 1fr auto;
  gap: 14px;
  align-items: center;
  padding: 10px 12px;
  cursor: default;
  transition: transform 0.08s ease, box-shadow 0.2s ease, border-color 0.2s ease;
}
.row:hover {
  transform: translateY(-1px);
  border-color: rgba(37, 99, 235, 0.18);
  box-shadow: 0 18px 50px rgba(15, 23, 42, 0.10);
}

.cover {
  width: 96px;
  height: 96px;
  border-radius: 14px;
  overflow: hidden;
  background: rgba(15, 23, 42, 0.04);
  border: 1px solid rgba(15, 23, 42, 0.08);
  cursor: pointer;
}

.coverImg {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.info {
  min-width: 0;
  color: inherit;
  text-decoration: none;
}

.title {
  font-weight: 900;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sub {
  margin-top: 2px;
  color: rgba(15, 23, 42, 0.65);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.badge {
  margin-left: 8px;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  background: rgba(59, 130, 246, 0.08);
  color: rgba(37, 99, 235, 0.95);
  border: 1px solid rgba(37, 99, 235, 0.22);
}

.ops {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  justify-content: flex-end;
}
</style>
