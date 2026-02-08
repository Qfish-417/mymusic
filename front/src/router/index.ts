import { createRouter, createWebHistory } from 'vue-router'

const HomeView = () => import('../views/HomeView.vue')
const LoginView = () => import('../views/LoginView.vue')
const RegisterView = () => import('../views/RegisterView.vue')
const MusicListView = () => import('../views/MusicListView.vue')
const MusicDetailView = () => import('../views/MusicDetailView.vue')
const MyFavoritesView = () => import('../views/MyFavoritesView.vue')
const UploadMusicView = () => import('../views/UploadMusicView.vue')
const AdminMusicView = () => import('../views/AdminMusicView.vue')
const AdminUserView = () => import('../views/AdminUserView.vue')

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/login', name: 'login', component: LoginView },
    { path: '/register', name: 'register', component: RegisterView },
    { path: '/music', name: 'music-list', component: MusicListView },
    { path: '/music/:id', name: 'music-detail', component: MusicDetailView, props: true },
    { path: '/favorites', name: 'favorites', component: MyFavoritesView },
    { path: '/upload', name: 'upload', component: UploadMusicView },
    { path: '/admin/music', name: 'admin-music', component: AdminMusicView },
    { path: '/admin/users', name: 'admin-users', component: AdminUserView },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})
