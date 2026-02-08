<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { favoriteMusic, getCategories, getMusicList, likeMusic, type MusicInfo } from '../api/endpoints'
import { useAuthStore } from '../stores/auth'
import { playMusic, player, togglePlay } from '../utils/player'

const auth = useAuthStore()

const loading = ref(false)
const errMsg = ref('')

const page = ref(1)
const pageSize = ref(20)

const list = ref<MusicInfo[]>([])
const total = ref(0)

const keyword = ref('')

// 分类相关
const categories = ref<string[]>([])
const activeCategory = ref<string>('') // 空表示“全部分类”

const totalPages = computed(() => {
  if (!total.value) return 1
  return Math.max(1, Math.ceil(total.value / pageSize.value))
})

const pageItems = computed(() => {
  const max = 7
  const tp = totalPages.value
  const cur = page.value
  if (tp <= max) return Array.from({ length: tp }, (_, i) => i + 1)

  const half = Math.floor(max / 2)
  let start = Math.max(1, cur - half)
  let end = Math.min(tp, start + max - 1)
  start = Math.max(1, end - max + 1)
  return Array.from({ length: end - start + 1 }, (_, i) => start + i)
})

function coverUrl(id: number) {
  return `/v1/music/${id}/cover?v=${Date.now()}`
}

async function fetchCategories() {
  try {
    const resp = await getCategories()
    categories.value = resp.categories ?? []
  } catch (e: any) {
    console.error('加载分类失败', e)
  }
}

async function fetchList() {
  loading.value = true
  errMsg.value = ''
  try {
    const params: { page: number; page_size: number; category?: string; keyword?: string } = {
      page: page.value,
      page_size: pageSize.value,
    }
    if (activeCategory.value) params.category = activeCategory.value
    if (keyword.value.trim()) params.keyword = keyword.value.trim()

    const resp = await getMusicList(params)
    list.value = resp.list
    total.value = resp.total
  } catch (e: any) {
    errMsg.value = e?.message ?? '加载失败'
  } finally {
    loading.value = false
  }
}

function onSelectCategory(cat: string) {
  if (activeCategory.value === cat) return
  activeCategory.value = cat
  page.value = 1
  void fetchList()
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
  } catch (e: any) {
    errMsg.value = e?.message ?? '操作失败'
  }
}

function setPage(p: number) {
  if (p < 1 || p > totalPages.value) return
  if (p === page.value) return
  page.value = p
  void fetchList()
  window.scrollTo({ top: 0, behavior: 'smooth' })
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

onMounted(() => {
  void fetchCategories()
  void fetchList()
})
</script>

<template>
  <section class="hero u-card">
    <div class="u-row" style="align-items: flex-end">
      <div>
        <h1 class="heroTitle">发现音乐</h1>
        <p class="u-subtitle">按分类浏览你上传的所有音乐，点击即可播放或进入详情页评论</p>
      </div>
      <button class="u-btn" :disabled="loading" @click="fetchList">刷新</button>
    </div>

    <!-- 搜索栏 -->
    <div class="searchBar">
      <input
        class="u-input"
        v-model="keyword"
        placeholder="搜索歌名或歌手..."
        @keyup.enter="page = 1; fetchList()"
      />
      <button class="u-btn u-btn--primary" :disabled="loading" @click="page = 1; fetchList()">
        搜索
      </button>
    </div>

    <div v-if="categories.length" class="catBar">
      <button
        class="cat-pill"
        :class="{ active: !activeCategory }"
        @click="onSelectCategory('')"
      >
        全部
      </button>
      <button
        v-for="cat in categories"
        :key="cat"
        class="cat-pill"
        :class="{ active: activeCategory === cat }"
        @click="onSelectCategory(cat)"
      >
        {{ cat }}
      </button>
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
        <div class="sub">
          {{ m.artist }}<span v-if="m.album"> · {{ m.album }}</span>
        </div>
      </div>

      <div class="ops" @click.stop>
        <button class="u-btn u-btn--primary" @click="onPlay(m)">{{ isPlaying(m) ? '暂停' : '播放' }}</button>
        <button class="u-btn" @click="onLike(m)">{{ m.is_liked ? '已赞' : '点赞' }} {{ m.like_count }}</button>
        <button class="u-btn" @click="onFav(m)">{{ m.is_favorited ? '已藏' : '收藏' }} {{ m.favorite_count }}</button>
        <RouterLink class="u-btn" :to="`/music/${m.id}`">评论</RouterLink>
      </div>
    </div>

    <div v-if="!list.length" class="u-muted" style="margin-top: 8px">暂无音乐，去上传一首吧～</div>
  </div>

  <div class="pager">
    <button class="u-btn" :disabled="page <= 1" @click="setPage(page - 1)">上一页</button>

    <button v-if="pageItems[0] !== 1" class="u-btn" :class="{ active: page === 1 }" @click="setPage(1)">1</button>
    <span v-if="pageItems[0] > 2" class="dots">...</span>

    <button
      v-for="p in pageItems"
      :key="p"
      class="u-btn"
      :class="{ active: page === p }"
      @click="setPage(p)"
    >
      {{ p }}
    </button>

    <span v-if="pageItems[pageItems.length - 1] < totalPages - 1" class="dots">...</span>
    <button
      v-if="pageItems[pageItems.length - 1] !== totalPages"
      class="u-btn"
      :class="{ active: page === totalPages }"
      @click="setPage(totalPages)"
    >
      {{ totalPages }}
    </button>

    <button class="u-btn" :disabled="page >= totalPages" @click="setPage(page + 1)">下一页</button>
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

.searchBar {
  margin-top: 12px;
  display: flex;
  gap: 8px;
  max-width: 360px;
}

.catBar {
  margin-top: 14px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.cat-pill {
  border-radius: 999px;
  border: 1px solid rgba(148, 163, 184, 0.6);
  padding: 4px 12px;
  font-size: 13px;
  background: rgba(255, 255, 255, 0.9);
  color: rgba(15, 23, 42, 0.78);
  cursor: pointer;
  transition: background 0.12s ease, border-color 0.12s ease, transform 0.08s ease;
}

.cat-pill:hover {
  transform: translateY(-1px);
  border-color: rgba(37, 99, 235, 0.4);
}

.cat-pill.active {
  border-color: rgba(37, 99, 235, 0.8);
  background: linear-gradient(135deg, rgba(37, 99, 235, 0.94), rgba(6, 182, 212, 0.92));
  color: #fff;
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
  cursor: pointer;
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
}
.coverImg {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.info {
  min-width: 0;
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
.pager {
  margin: 16px 0 8px;
  display: flex;
  gap: 8px;
  justify-content: center;
  flex-wrap: wrap;
}
.u-btn.active {
  border-color: rgba(37, 99, 235, 0.26);
  background: rgba(37, 99, 235, 0.08);
}
.dots {
  display: inline-flex;
  align-items: center;
  color: rgba(15, 23, 42, 0.50);
  padding: 0 4px;
}
</style>
