<script setup lang="ts">
import { computed, onMounted, ref, watch, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import {
  addComment,
  downloadMusicUrl,
  favoriteMusic,
  getMusicDetail,
  likeMusic,
  type CommentInfo,
  type MusicInfo,
} from '../api/endpoints'
import { useAuthStore } from '../stores/auth'
import { player, playMusic, togglePlay } from '../utils/player'

const route = useRoute()
const auth = useAuthStore()

const id = computed(() => Number(route.params.id))

const loading = ref(false)
const errMsg = ref('')

const music = ref<MusicInfo | null>(null)
const comments = ref<CommentInfo[]>([])

const commentText = ref('')
const commentLoading = ref(false)

// LRC 歌词解析
type LrcLine = { time: number; text: string }
const lrcLines = ref<LrcLine[]>([])
const activeLrcIndex = ref(-1)
const lyricScrollRef = ref<HTMLElement | null>(null)

function parseLrc(lrc: string): LrcLine[] {
  if (!lrc) return []
  const lines = lrc.split('\n')
  const result: LrcLine[] = []
  const timeExp = /\[(\d{2}):(\d{2})(?:\.(\d{2,3}))?\]/g

  for (const line of lines) {
    const text = line.replace(timeExp, '').trim()
    if (!text) continue

    timeExp.lastIndex = 0
    let match
    while ((match = timeExp.exec(line)) !== null) {
      const min = parseInt(match[1])
      const sec = parseInt(match[2])
      const ms = match[3] ? parseInt(match[3].padEnd(3, '0')) : 0
      result.push({
        time: min * 60 + sec + ms / 1000,
        text,
      })
    }
  }
  return result.sort((a, b) => a.time - b.time)
}

// 监听播放进度更新高亮行
watch(() => player.progress, (curTime) => {
  if (!lrcLines.value.length) return
  
  let index = -1
  for (let i = 0; i < lrcLines.value.length; i++) {
    if (curTime >= lrcLines.value[i].time) {
      index = i
    } else {
      break
    }
  }
  
  if (index !== activeLrcIndex.value) {
    activeLrcIndex.value = index
    scrollToActiveLine()
  }
})

async function scrollToActiveLine() {
  await nextTick()
  const container = lyricScrollRef.value
  if (!container) return
  
  const activeLine = container.querySelector('.lyricLine.active') as HTMLElement
  if (activeLine) {
    const containerHeight = container.clientHeight
    const lineOffsetTop = activeLine.offsetTop
    const lineHeight = activeLine.clientHeight
    
    // 滚动到容器中间
    container.scrollTo({
      top: lineOffsetTop - containerHeight / 2 + lineHeight / 2,
      behavior: 'smooth'
    })
  }
}

async function fetchDetail() {
  if (!id.value) {
    errMsg.value = '参数错误'
    return
  }
  loading.value = true
  errMsg.value = ''
  try {
    const resp = await getMusicDetail(id.value)
    music.value = resp.music
    comments.value = resp.comments ?? []
    
    // 解析歌词
    if (music.value.lyrics) {
      lrcLines.value = parseLrc(music.value.lyrics)
    }
  } catch (e: any) {
    errMsg.value = e?.message ?? '加载失败'
  } finally {
    loading.value = false
  }
}

async function onLike() {
  if (!music.value) return
  if (!auth.isAuthed) {
    errMsg.value = '请先登录'
    return
  }
  try {
    const resp = await likeMusic(music.value.id)
    music.value.is_liked = resp.is_liked
    music.value.like_count = resp.like_count
  } catch (e: any) {
    errMsg.value = e?.message ?? '操作失败'
  }
}

async function onFav() {
  if (!music.value) return
  if (!auth.isAuthed) {
    errMsg.value = '请先登录'
    return
  }
  try {
    const resp = await favoriteMusic(music.value.id)
    music.value.is_favorited = resp.is_favorited
    music.value.favorite_count = resp.favorite_count
  } catch (e: any) {
    errMsg.value = e?.message ?? '操作失败'
  }
}

async function onAddComment() {
  if (!music.value) return
  if (!auth.isAuthed) {
    errMsg.value = '请先登录'
    return
  }
  const content = commentText.value.trim()
  if (!content) return

  commentLoading.value = true
  errMsg.value = ''
  try {
    const resp = await addComment(music.value.id, content)
    comments.value = [resp.comment, ...comments.value]
    commentText.value = ''
  } catch (e: any) {
    errMsg.value = e?.message ?? '评论失败'
  } finally {
    commentLoading.value = false
  }
}

const downloadUrl = computed(() => {
  if (!music.value) return ''
  return downloadMusicUrl(music.value.id)
})

const coverBgStyle = computed(() => {
  if (!music.value) return {}
  const url = `/v1/music/${music.value.id}/cover?v=${Date.now()}`
  return {
    backgroundImage: `url(${url})`,
  }
})

const hasLyrics = computed(() => {
  return !!music.value?.lyrics && !!music.value.lyrics.trim()
})

async function onPlay() {
  if (!music.value) return
  try {
    // 如果当前播放器已经在播放这首歌，则切换播放/暂停
    if (player.current?.id === music.value.id) {
      togglePlay()
    } else {
      // 否则开始播放这首歌
      await playMusic(music.value)
    }
  } catch (e: any) {
    errMsg.value = e?.message ?? '播放失败'
  }
}

function isPlaying() {
  return player.current?.id === music.value?.id && player.playing
}

onMounted(fetchDetail)
</script>

<template>
  <div v-if="errMsg" class="u-alert u-alert--error">{{ errMsg }}</div>

  <div v-if="loading" class="u-muted">加载中...</div>

  <section v-else-if="music" class="page" :style="coverBgStyle">
    <div class="overlay">
      <div class="wrap u-col">
        <!-- 返回按钮 -->
        <div class="top-nav">
          <button class="u-btn u-btn--ghost" @click="$router.back()">← 返回</button>
        </div>

        <div class="u-card metaCard">
          <div class="meta">
            <h2 class="u-title">{{ music.title }}</h2>
            <p class="u-subtitle">{{ music.artist }}<span v-if="music.album"> · {{ music.album }}</span></p>

            <div class="actions">
              <button class="u-btn u-btn--primary play-btn" @click="onPlay">
                {{ isPlaying() ? '暂停播放' : '立即播放' }}
              </button>
              <button class="u-btn" @click="onLike">{{ music.is_liked ? '已赞' : '点赞' }} · {{ music.like_count }}</button>
              <button class="u-btn" @click="onFav">{{ music.is_favorited ? '已藏' : '收藏' }} · {{ music.favorite_count }}</button>
              <a class="u-btn" :href="downloadUrl" target="_blank" rel="noreferrer">下载</a>
            </div>
          </div>
        </div>

        <div class="u-card lyricCard">
          <h3 class="u-title">歌词</h3>
          <!-- 动态滚动歌词区 -->
          <div v-if="hasLyrics" class="lyricScroll" ref="lyricScrollRef">
            <div v-if="lrcLines.length > 0" class="lrcList">
              <p
                v-for="(line, index) in lrcLines"
                :key="index"
                class="lyricLine"
                :class="{ active: index === activeLrcIndex }"
              >
                {{ line.text }}
              </p>
            </div>
            <!-- 如果不是标准 LRC，退回到纯文本展示 -->
            <pre v-else class="lyricText">{{ music.lyrics }}</pre>
          </div>
          <div v-else class="lyricEmpty">暂无歌词资源</div>
        </div>

        <div class="u-card">
          <h3 class="u-title">评论 ({{ comments.length }})</h3>

          <div class="commentBox">
            <input
              class="u-input"
              v-model="commentText"
              :disabled="commentLoading"
              placeholder="写下你的评论..."
              @keyup.enter="onAddComment"
            />
            <button class="u-btn u-btn--primary" :disabled="commentLoading" @click="onAddComment">
              {{ commentLoading ? '发送中...' : '发送' }}
            </button>
          </div>

          <div class="commentList">
            <div v-for="c in comments" :key="c.id" class="commentItem">
              <div class="commentHead">
                <div class="name">{{ c.username || ('用户 ' + c.user_id) }}</div>
                <div class="time">{{ c.created_at }}</div>
              </div>
              <div class="content">{{ c.content }}</div>
            </div>
            <div v-if="comments.length === 0" class="u-muted">暂无评论</div>
          </div>
        </div>
      </div>
    </div>
  </section>

  <div v-else class="u-muted">音乐不存在</div>
</template>

<style scoped>
.page {
  position: relative;
  min-height: calc(100vh - 86px);
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
  background-attachment: fixed; /* 背景图固定不移动 */
  border-radius: 18px;
  overflow: hidden;
}

.overlay {
  min-height: calc(100vh - 86px);
  padding: 14px;
  /* 去掉模糊，改为深色半透明遮罩实现淡化感 */
  background: linear-gradient(
    180deg, 
    rgba(0, 0, 0, 0.4) 0%, 
    rgba(0, 0, 0, 0.6) 100%
  );
}

.wrap {
  gap: 14px;
  max-width: 980px;
  margin: 0 auto;
}

.metaCard {
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.12);
  padding: 30px 24px; /* 增加内边距让标题更舒展 */
}

.meta {
  display: flex;
  flex-direction: column;
  align-items: center; /* 居中对齐 */
  text-align: center;
}

.meta .u-title {
  font-size: 42px; /* 大字号标题 */
  font-weight: 900;
  color: #fff;
  text-shadow: 0 4px 12px rgba(0, 0, 0, 0.5); /* 增加投影增强可读性 */
  margin-bottom: 8px;
}

.meta .u-subtitle {
  font-size: 20px; /* 大字号歌手 */
  color: rgba(255, 255, 255, 0.85);
  font-weight: 500;
  letter-spacing: 0.5px;
}

.top-nav {
  margin-bottom: 10px;
}

.play-btn {
  padding: 0 30px;
  font-weight: 700;
  font-size: 16px;
}

.actions {
  margin-top: 24px; /* 增加操作按钮间距 */
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  justify-content: center;
}

.lyricCard {
  display: flex;
  flex-direction: column;
  background: rgba(255, 255, 255, 0.10);
  border: 1px solid rgba(255, 255, 255, 0.14);
}

.lyricScroll {
  margin-top: 10px;
  height: 400px;
  overflow-y: auto;
  padding: 20px 0;
  scrollbar-width: none; /* 隐藏滚动条 */
  mask-image: linear-gradient(
    to bottom,
    transparent 0%,
    black 15%,
    black 85%,
    transparent 100%
  );
}
.lyricScroll::-webkit-scrollbar { display: none; }

.lrcList {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
  padding: 100px 0; /* 前后留白方便居中 */
}

.lyricLine {
  font-size: 18px;
  color: rgba(255, 255, 255, 0.5);
  text-align: center;
  transition: all 0.3s ease;
  margin: 0;
  padding: 0 20px;
  cursor: default;
}

.lyricLine.active {
  color: #fff;
  font-size: 24px;
  font-weight: 700;
  transform: scale(1.1);
  text-shadow: 0 0 15px rgba(255, 255, 255, 0.5);
}

.lyricText {
  white-space: pre-wrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace;
  line-height: 1.7;
  color: rgba(255, 255, 255, 0.92);
  background: rgba(15, 23, 42, 0.18);
  padding: 12px;
  border-radius: var(--radius-sm);
  border: 1px solid rgba(255, 255, 255, 0.14);
  text-align: center;
}

.lyricEmpty {
  margin-top: 12px;
  padding: 16px;
  border-radius: var(--radius-sm);
  border: 1px dashed rgba(255, 255, 255, 0.22);
  background: rgba(15, 23, 42, 0.18);
  color: rgba(255, 255, 255, 0.75);
  text-align: center;
}

.commentBox {
  margin-top: 10px;
  display: flex;
  gap: 10px;
}

.commentList {
  margin-top: 12px;
  display: grid;
  gap: 10px;
}

.commentItem {
  padding: 10px;
  border-radius: var(--radius-sm);
  border: 1px solid rgba(255, 255, 255, 0.14);
  background: rgba(15, 23, 42, 0.18);
}

.commentHead {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
}

.name {
  font-weight: 700;
  color: rgba(255, 255, 255, 0.92);
}

.time {
  color: rgba(255, 255, 255, 0.65);
  font-size: 12px;
}

.content {
  margin-top: 6px;
  color: rgba(255, 255, 255, 0.88);
}
</style>
