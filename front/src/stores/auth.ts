import { defineStore } from 'pinia'
import { getUserInfo, login as loginApi, register as registerApi } from '../api/endpoints'

export type User = { id: number; username: string; avatar_url?: string; role: string }

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: (localStorage.getItem('token') as string | null) ?? null,
    user: null as User | null,
    loading: false,
  }),
  getters: {
    isAuthed: (s) => !!s.token,
    isAdmin: (s) => s.user?.role === 'admin',
  },
  actions: {
    setToken(token: string | null) {
      this.token = token
      if (token) localStorage.setItem('token', token)
      else localStorage.removeItem('token')
    },
    async fetchUser() {
      if (!this.token) {
        this.user = null
        return
      }
      this.loading = true
      try {
        const u = await getUserInfo()
        this.user = { id: u.id, username: u.username, avatar_url: u.avatar_url, role: u.role }
      } catch {
        // token 失效
        this.setToken(null)
        this.user = null
      } finally {
        this.loading = false
      }
    },
    async login(username: string, password: string) {
      const resp = await loginApi({ username, password })
      this.setToken(resp.token)
      await this.fetchUser()
    },
    async register(username: string, password: string) {
      await registerApi({ username, password })
    },
    logout() {
      this.setToken(null)
      this.user = null
    },
  },
})
