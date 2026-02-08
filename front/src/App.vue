<script setup lang="ts">
import { RouterLink, RouterView, useRouter } from 'vue-router'
import { computed, onMounted } from 'vue'
import { useAuthStore } from './stores/auth'
import Avatar from './components/Avatar.vue'
import PlayerBar from './components/PlayerBar.vue'

const auth = useAuthStore()
const router = useRouter()

const username = computed(() => auth.user?.username ?? '')

onMounted(async () => {
  if (auth.token && !auth.user) {
    await auth.fetchUser()
  }
})

function onLogout() {
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <div class="app">
    <header class="topbar">
      <div class="brand">
        <RouterLink class="brandLink" to="/">MyMusic</RouterLink>
      </div>

      <nav class="nav">
        <RouterLink class="navLink" to="/">首页</RouterLink>
        <RouterLink class="navLink" to="/music">每日推荐</RouterLink>
        <RouterLink class="navLink" to="/favorites">我的收藏</RouterLink>
        <RouterLink class="navLink" to="/upload">上传</RouterLink>
        <template v-if="auth.isAdmin">
          <RouterLink class="navLink admin" to="/admin/music">管理音乐</RouterLink>
          <RouterLink class="navLink admin" to="/admin/users">管理账号</RouterLink>
        </template>
      </nav>

      <div class="auth">
        <template v-if="auth.isAuthed">
          <Avatar :name="username" :src="auth.user?.avatar_url ?? null" :size="34" />
          <span class="user">欢迎你，{{ username }}</span>
          <button class="u-btn" @click="onLogout">退出</button>
        </template>
        <template v-else>
          <RouterLink class="u-btn" to="/login">登录</RouterLink>
          <RouterLink class="u-btn u-btn--primary" to="/register">注册</RouterLink>
        </template>
      </div>
    </header>

    <main class="container">
      <RouterView />
    </main>

    <PlayerBar />
  </div>
</template>

<style scoped>
.app {
  min-height: 100vh;
  color: var(--text);
}
.topbar {
  position: sticky;
  top: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.82);
  backdrop-filter: blur(10px);
  border-bottom: 1px solid rgba(15, 23, 42, 0.08);
}
.brandLink {
  font-weight: 900;
  letter-spacing: 0.2px;
  background: linear-gradient(135deg, rgba(37, 99, 235, 0.95), rgba(6, 182, 212, 0.85));
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  text-decoration: none;
}
.nav {
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
}
.navLink {
  height: 34px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid rgba(15, 23, 42, 0.08);
  background: rgba(255, 255, 255, 0.85);
  color: rgba(15, 23, 42, 0.78);
}
.navLink.router-link-active {
  border-color: rgba(37, 99, 235, 0.22);
  background: rgba(37, 99, 235, 0.08);
  color: rgba(15, 23, 42, 0.92);
}
.auth {
  display: flex;
  align-items: center;
  gap: 10px;
}
.user {
  color: rgba(15, 23, 42, 0.78);
  font-weight: 600;
}
.container {
  max-width: 1100px;
  margin: 0 auto;
  padding: 18px;
}
</style>
