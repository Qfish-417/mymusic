<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getMusicList, updateMusic, deleteMusic, type MusicInfo } from '../api/endpoints'

const loading = ref(false)
const list = ref<MusicInfo[]>([])
const total = ref(0)
const errMsg = ref('')

const editingId = ref<number | null>(null)
const editForm = ref({
  title: '',
  artist: '',
  album: '',
  lyrics: '',
  category: ''
})

async function fetchAll() {
  loading.value = true
  try {
    // 管理员查看所有，这里简单取第一页大数量，或后续加分页
    const resp = await getMusicList({ page: 1, page_size: 100 })
    list.value = resp.list
    total.value = resp.total
  } catch (e: any) {
    errMsg.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function startEdit(m: MusicInfo) {
  editingId.value = m.id
  editForm.value = {
    title: m.title,
    artist: m.artist,
    album: m.album,
    lyrics: m.lyrics,
    category: m.category
  }
}

async function saveEdit() {
  if (!editingId.value) return
  try {
    await updateMusic({ id: editingId.value, ...editForm.value })
    editingId.value = null
    fetchAll()
  } catch (e: any) {
    alert('保存失败: ' + e.message)
  }
}

async function removeMusic(id: number) {
  if (!confirm('确定要删除这首歌吗？此操作不可逆。')) return
  try {
    await deleteMusic(id)
    fetchAll()
  } catch (e: any) {
    alert('删除失败: ' + e.message)
  }
}

onMounted(fetchAll)
</script>

<template>
  <div class="admin-container">
    <div class="u-row">
      <h2 class="u-title">音乐管理</h2>
      <span>共 {{ total }} 首</span>
    </div>

    <div v-if="errMsg" class="u-alert u-alert--error">{{ errMsg }}</div>

    <div class="list-wrap">
      <table class="admin-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>标题</th>
            <th>歌手</th>
            <th>分类</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in list" :key="m.id">
            <td>{{ m.id }}</td>
            <td>{{ m.title }}</td>
            <td>{{ m.artist }}</td>
            <td><span class="u-badge">{{ m.category || '-' }}</span></td>
            <td>
              <button class="u-btn u-btn--ghost u-btn--sm" @click="startEdit(m)">编辑</button>
              <button class="u-btn u-btn--error u-btn--sm" style="margin-left: 8px;" @click="removeMusic(m.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 编辑弹窗 -->
    <div v-if="editingId" class="modal-overlay" @click.self="editingId = null">
      <div class="modal-card u-card">
        <h3>编辑音乐信息</h3>
        <div class="u-col" style="gap: 12px; margin-top: 16px;">
          <label class="u-label">标题<input class="u-input" v-model="editForm.title" /></label>
          <label class="u-label">歌手<input class="u-input" v-model="editForm.artist" /></label>
          <label class="u-label">专辑<input class="u-input" v-model="editForm.album" /></label>
          <label class="u-label">分类<input class="u-input" v-model="editForm.category" /></label>
          <label class="u-label">歌词<textarea class="u-textarea" v-model="editForm.lyrics" rows="5"></textarea></label>
        </div>
        <div class="u-row" style="justify-content: flex-end; margin-top: 20px; gap: 10px;">
          <button class="u-btn" @click="editingId = null">取消</button>
          <button class="u-btn u-btn--primary" @click="saveEdit">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.admin-container { padding: 20px; }
.list-wrap { margin-top: 20px; background: var(--panel); border-radius: 12px; overflow: hidden; border: 1px solid var(--border); }
.admin-table { width: 100%; border-collapse: collapse; text-align: left; }
.admin-table th, .admin-table td { padding: 12px 16px; border-bottom: 1px solid var(--border); }
.admin-table th { background: rgba(0,0,0,0.05); font-weight: 700; }
.modal-overlay { position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.6); display: flex; align-items: center; justify-content: center; z-index: 100; }
.modal-card { width: 100%; max-width: 500px; padding: 24px; }
</style>
