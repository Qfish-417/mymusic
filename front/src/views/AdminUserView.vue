<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getUserList, updateUser, type UserInfoResp } from '../api/endpoints'

const loading = ref(false)
const list = ref<UserInfoResp[]>([])
const errMsg = ref('')

const editingId = ref<number | null>(null)
const editForm = ref({
  username: '',
  password: ''
})

async function fetchUsers() {
  loading.value = true
  try {
    const resp = await getUserList()
    list.value = resp.list
  } catch (e: any) {
    errMsg.value = e.message || '加载用户列表失败'
  } finally {
    loading.value = false
  }
}

function startEdit(u: UserInfoResp) {
  editingId.value = Number(u.id)
  editForm.value = {
    username: u.username,
    password: '' // 密码默认为空，不填表示不修改
  }
}

async function saveEdit() {
  if (!editingId.value) return
  try {
    await updateUser({
      id: editingId.value,
      username: editForm.value.username,
      password: editForm.value.password || undefined
    })
    editingId.value = null
    fetchUsers()
  } catch (e: any) {
    alert('保存失败: ' + e.message)
  }
}

onMounted(fetchUsers)
</script>

<template>
  <div class="admin-container">
    <div class="u-row">
      <h2 class="u-title">账号管理</h2>
      <span>系统内普通用户列表</span>
    </div>

    <div v-if="errMsg" class="u-alert u-alert--error">{{ errMsg }}</div>

    <div class="list-wrap">
      <table class="admin-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>用户名</th>
            <th>角色</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in list" :key="u.id">
            <td>{{ u.id }}</td>
            <td>{{ u.username }}</td>
            <td><span class="u-badge">{{ u.role }}</span></td>
            <td>
              <button class="u-btn u-btn--ghost u-btn--sm" @click="startEdit(u)">修改账号密码</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 修改弹窗 -->
    <div v-if="editingId" class="modal-overlay" @click.self="editingId = null">
      <div class="modal-card u-card">
        <h3>修改用户信息</h3>
        <p style="font-size: 13px; color: var(--muted); margin-top: 4px;">密码留空表示不修改</p>
        <div class="u-col" style="gap: 12px; margin-top: 16px;">
          <label class="u-label">用户名<input class="u-input" v-model="editForm.username" /></label>
          <label class="u-label">新密码<input class="u-input" type="password" v-model="editForm.password" placeholder="如需修改请输入新密码" /></label>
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
.modal-card { width: 100%; max-width: 400px; padding: 24px; }
</style>
