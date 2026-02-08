<script setup lang="ts">
import { computed, ref } from 'vue'
import { previewMusicMeta, previewMusicCover, uploadMusicMultipart, type UploadMusicResp } from '../api/endpoints'
import { useAuthStore } from '../stores/auth'
import { readAudioMeta } from '../utils/audioMeta'

const auth = useAuthStore()

const title = ref('')
const artist = ref('')
const album = ref('')
const lyrics = ref('')
const category = ref('')

const audioFile = ref<File | null>(null)
const coverFile = ref<File | null>(null)
const coverPreview = ref<string>('')

const loading = ref(false)
const progress = ref(0)
const errMsg = ref('')
const okMsg = ref('')
const result = ref<UploadMusicResp | null>(null)

const isAudioDragOver = ref(false)
const isCoverDragOver = ref(false)

const canUpload = computed(() => {
  return !!audioFile.value && !!title.value.trim() && !!artist.value.trim() && auth.isAuthed && !loading.value
})

async function setAudio(file: File) {
  audioFile.value = file

  // 每次选择新音频时，先清空右侧自动识别的信息
  title.value = ''
  artist.value = ''
  album.value = ''
  lyrics.value = ''

  const fallbackTitle = file.name.replace(/\.[^/.]+$/, '')

  // 使用后端预解析接口获取 MP3 标签信息
  try {
    const meta = await previewMusicMeta(file)
    if (meta) {
      title.value = meta.title?.trim() || fallbackTitle
      artist.value = meta.artist?.trim() || 'Unknown'
      album.value = meta.album?.trim() || ''
      lyrics.value = meta.lyrics?.trim() || ''
    } else {
      title.value = fallbackTitle
    }
  } catch (e) {
    console.error('previewMusicMeta failed', e)
    title.value = fallbackTitle
  }

  // 使用后端预解析接口获取内嵌封面
  try {
    const cover = await previewMusicCover(file)
    if (cover && cover.cover_data) {
      coverPreview.value = cover.cover_data
      // 这里不强制把 coverFile 设为文件，封面可以由后台按需处理
    } else {
      coverPreview.value = ''
    }
  } catch (e) {
    console.error('previewMusicCover failed', e)
    coverPreview.value = ''
  }
}

function onAudioFileChange(e: Event) {
  const files = (e.target as HTMLInputElement).files
  if (!files || !files.length) return
  const file = files[0]
  setAudio(file)
}

function onCoverFileChange(e: Event) {
  const files = (e.target as HTMLInputElement).files
  if (!files || !files.length) return
  coverFile.value = files[0]
}

function handleAudioDrop(e: DragEvent) {
  e.preventDefault()
  isAudioDragOver.value = false
  if (!e.dataTransfer || !e.dataTransfer.files.length) return
  const file = e.dataTransfer.files[0]
  setAudio(file)
}

function handleCoverDrop(e: DragEvent) {
  e.preventDefault()
  isCoverDragOver.value = false
  if (!e.dataTransfer || !e.dataTransfer.files.length) return
  coverFile.value = e.dataTransfer.files[0]
}

function preventDragDefault(e: DragEvent) {
  e.preventDefault()
}

async function doUpload() {
  errMsg.value = ''
  okMsg.value = ''
  result.value = null
  progress.value = 0

  if (!canUpload.value) {
    errMsg.value = '请先完成必填项'
    return
  }

  loading.value = true
  try {
    const resp = await uploadMusicMultipart(
      {
        title: title.value.trim(),
        artist: artist.value.trim(),
        album: album.value.trim() || undefined,
        lyrics: lyrics.value.trim() || undefined,
        category: category.value.trim() || undefined,
        audio: audioFile.value!,
        cover: coverFile.value ?? undefined,
      },
      (p) => (progress.value = p),
    )
    result.value = resp
    // 使用后端解析/最终确认后的标题与歌手回填显示
    if (resp.title) title.value = resp.title
    if (resp.artist) artist.value = resp.artist
    if (resp.album) album.value = resp.album
    if (resp.category) category.value = resp.category
    okMsg.value = `上传成功，ID=${resp.id}，歌名=${resp.title}，歌手=${resp.artist}`
  } catch (e: any) {
    errMsg.value = e?.message ?? '上传失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="u-card" style="max-width: 920px; margin: 0 auto">
    <div class="u-row">
      <div>
        <h2 class="u-title">上传音乐</h2>
        <p class="u-subtitle">拖入音频后将自动识别信息，填写分类后点击上传</p>
      </div>
      <button class="u-btn u-btn--primary" :disabled="!canUpload" @click="doUpload">
        {{ loading ? `上传中... ${progress}%` : '确认上传' }}
      </button>
    </div>

    <div v-if="errMsg" class="u-alert u-alert--error" style="margin-top: 12px">{{ errMsg }}</div>
    <div v-if="okMsg" class="u-alert u-alert--ok" style="margin-top: 12px">{{ okMsg }}</div>

    <div style="margin-top: 14px" class="u-grid" :style="{ gridTemplateColumns: '1.2fr .8fr' }">
      <div class="u-col">
        <!-- 音频拖拽 / 选择方框 -->
        <div
          class="drop"
          :class="{ drag: isAudioDragOver }"
          @dragenter.stop.prevent="isAudioDragOver = true"
          @dragover.stop.prevent="preventDragDefault"
          @dragleave.stop.prevent="isAudioDragOver = false"
          @drop.stop="handleAudioDrop"
        >
          <div class="dropTitle">拖拽音频文件到此处，或点击选择</div>
          <p style="margin-top: 8px; font-size: 13px; color: #666">支持常见格式：mp3 / flac / wav 等</p>
          <div style="margin-top: 12px">
            <label class="u-btn u-btn--ghost">
              选择音频文件
              <input type="file" accept="audio/*" style="display: none" @change="onAudioFileChange" />
            </label>
          </div>
          <div v-if="audioFile" style="margin-top: 10px; font-size: 13px; color: #333">
            已选择：{{ audioFile!.name }}
          </div>
        </div>

        <!-- 封面拖拽 / 选择方框 -->
        <div
          class="drop"
          :class="{ drag: isCoverDragOver }"
          style="margin-top: 14px"
          @dragenter.stop.prevent="isCoverDragOver = true"
          @dragover.stop.prevent="preventDragDefault"
          @dragleave.stop.prevent="isCoverDragOver = false"
          @drop.stop="handleCoverDrop"
        >
          <div class="dropTitle">可选：拖拽封面图片到此处，或点击选择</div>
          <p style="margin-top: 8px; font-size: 13px; color: #666">建议 1:1 比例，JPG / PNG</p>
          <div v-if="coverPreview" class="coverPreviewBox">
            <img :src="coverPreview" alt="封面预览" class="coverPreviewImg" />
          </div>
          <div style="margin-top: 12px">
            <label class="u-btn u-btn--ghost">
              选择封面图片
              <input type="file" accept="image/*" style="display: none" @change="onCoverFileChange" />
            </label>
          </div>
          <div v-if="coverFile" style="margin-top: 10px; font-size: 13px; color: #333">
            已选择：{{ coverFile!.name }}
          </div>
        </div>
      </div>

      <!-- 右侧信息表单 -->
      <div class="u-card" style="padding: 14px">
        <div class="u-col">
          <label class="u-label">
            标题 (自动识别)
            <input class="u-input" v-model="title" />
          </label>
          <label class="u-label">
            歌手 (自动识别)
            <input class="u-input" v-model="artist" />
          </label>
          <label class="u-label">
            专辑 (自动识别)
            <input class="u-input" v-model="album" />
          </label>
          <label class="u-label">
            分类
            <input class="u-input" v-model="category" placeholder="例如: 流行, 摇滚" />
          </label>
          <label class="u-label">
            歌词
            <textarea
              class="u-textarea"
              rows="7"
              v-model="lyrics"
              placeholder="若 MP3 内嵌歌词将自动填充"
            ></textarea>
          </label>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.drop {
  border: 1.5px dashed #ccc;
  border-radius: 16px;
  padding: 16px;
  text-align: center;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.drop.drag {
  border-color: #3b82f6;
  background-color: #eff6ff;
}

.dropTitle {
  font-weight: 800;
}

.coverPreviewBox {
  margin-top: 10px;
  width: 120px;
  height: 120px;
  border-radius: 16px;
  overflow: hidden;
  margin-left: auto;
  margin-right: auto;
  border: 1px solid rgba(148, 163, 184, 0.6);
}

.coverPreviewImg {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
</style>
