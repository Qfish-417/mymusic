<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()

const username = ref('')
const password = ref('')
const loading = ref(false)
const errMsg = ref('')

async function onSubmit() {
  errMsg.value = ''
  loading.value = true
  try {
    await auth.register(username.value.trim(), password.value)
    await auth.login(username.value.trim(), password.value)
    router.push('/music')
  } catch (e: any) {
    errMsg.value = e?.message ?? '注册失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="card">
    <h2>注册</h2>

    <div v-if="errMsg" class="error">{{ errMsg }}</div>

    <form class="form" @submit.prevent="onSubmit">
      <label>
        <span>用户名</span>
        <input v-model="username" autocomplete="username" />
      </label>

      <label>
        <span>密码</span>
        <input v-model="password" type="password" autocomplete="new-password" />
      </label>

      <button class="btn primary" type="submit" :disabled="loading">
        {{ loading ? '注册中...' : '注册' }}
      </button>

      <p class="muted">
        已有账号？
        <RouterLink to="/login">去登录</RouterLink>
      </p>
    </form>
  </section>
</template>

<style scoped>
.card {
  max-width: 420px;
  margin: 40px auto;
  padding: 18px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.04);
}
.form {
  margin-top: 12px;
  display: grid;
  gap: 12px;
}
label {
  display: grid;
  gap: 6px;
}
input {
  height: 36px;
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.16);
  background: rgba(0, 0, 0, 0.25);
  color: #fff;
  padding: 0 10px;
  outline: none;
}
.btn {
  height: 36px;
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  background: rgba(255, 255, 255, 0.06);
  color: #fff;
  cursor: pointer;
}
.primary {
  background: rgba(99, 102, 241, 0.22);
}
.muted {
  color: rgba(255, 255, 255, 0.7);
}
.error {
  margin-top: 10px;
  padding: 10px;
  border-radius: 10px;
  border: 1px solid rgba(239, 68, 68, 0.35);
  background: rgba(239, 68, 68, 0.12);
  color: #fecaca;
}
</style>
