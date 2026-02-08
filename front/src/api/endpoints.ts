import api from './client'

export type LoginReq = { username: string; password: string }

export type PreviewMetaResp = {
  title: string
  artist: string
  album: string
  lyrics: string
}

export type PreviewCoverResp = {
  cover_data: string
}
export type LoginResp = { token: string }

export type RegisterReq = { username: string; password: string }
export type RegisterResp = Record<string, never>

export type UserInfoResp = { username: string; id: number; avatar_url: string }

export type MusicInfo = {
  id: number
  title: string
  artist: string
  album: string
  category: string
  file_path: string
  cover_path: string
  lyrics: string
  duration: number
  play_count: number
  like_count: number
  favorite_count: number
  is_liked?: boolean
  is_favorited?: boolean
  upload_user_id: number
  created_at: string
}

export type CommentInfo = {
  id: number
  music_id: number
  user_id: number
  username: string
  content: string
  created_at: string
}

export type MusicListResp = {
  list: MusicInfo[]
  total: number
  page: number
  page_size: number
}

export type MusicDetailResp = {
  music: MusicInfo
  comments: CommentInfo[]
}

export type LikeMusicResp = { is_liked: boolean; like_count: number }
export type FavoriteMusicResp = { is_favorited: boolean; favorite_count: number }
export type AddCommentResp = { comment: CommentInfo }
export type MyFavoritesResp = { list: MusicInfo[]; total: number; page: number; page_size: number }

export type UploadMusicResp = {
  id: number
  file_path: string
  cover_path: string
  title: string
  artist: string
  album: string
  category: string
}

export type UpdateMusicReq = {
  id: number
  title?: string
  artist?: string
  album?: string
  lyrics?: string
  category?: string
}

export type UpdateUserReq = {
  id: number
  username?: string
  password?: string
}

export type UserListResp = {
  list: UserInfoResp[]
}

export function updateMusic(data: UpdateMusicReq) {
  return api.post<any, any>('/music/update', data)
}

export function deleteMusic(id: number) {
  return api.delete<any, any>(`/music/delete/${id}`)
}

export function getUserList() {
  return api.get<any, UserListResp>('/user/list')
}

export function updateUser(data: UpdateUserReq) {
  return api.post<any, any>('/user/update', data)
}

export function login(data: LoginReq) {
  return api.post<any, any>('/user/login', data).then((d: any) => {
    const token = d?.token ?? d?.Token
    return { token } as LoginResp
  })
}

export function register(data: RegisterReq) {
  return api.post<any, RegisterResp>('/user/register', data)
}

export function getUserInfo() {
  return api.get<any, UserInfoResp>('/user/info')
}

export function getMusicList(params?: { page?: number; page_size?: number; category?: string; keyword?: string }) {
  return api.get<any, MusicListResp>('/music/list', { params })
}

export function getCategories() {
  return api.get<any, { categories: string[] }>('/music/categories')
}

export function getMusicDetail(id: number) {
  return api.get<any, MusicDetailResp>(`/music/${id}`)
}

export function downloadMusicUrl(id: number) {
  return `/v1/music/${id}/download`
}

export function likeMusic(music_id: number) {
  return api.post<any, LikeMusicResp>('/music/like', { music_id })
}

export function favoriteMusic(music_id: number) {
  return api.post<any, FavoriteMusicResp>('/music/favorite', { music_id })
}

export function addComment(music_id: number, content: string) {
  return api.post<any, AddCommentResp>('/music/comment', { music_id, content })
}

export function getMyFavorites(params?: { page?: number; page_size?: number }) {
  return api.get<any, MyFavoritesResp>('/music/my/favorites', { params })
}

export function getLyrics(id: number) {
  return api.get<any, string>(`/music/${id}/lyrics`, { responseType: 'text' })
}

export function previewMusicMeta(audio: File) {
  const fd = new FormData()
  fd.append('audio', audio)
  // api 客户端已经自动解包 {code,msg,data} 为 data，这里直接返回 PreviewMetaResp
  return api.post<any, PreviewMetaResp>('/music/previewMeta', fd, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export function previewMusicCover(audio: File) {
  const fd = new FormData()
  fd.append('audio', audio)
  return api.post<any, PreviewCoverResp>('/music/previewCover', fd, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export function uploadMusicMultipart(
  payload: {
    title: string
    artist: string
    album?: string
    lyrics?: string
    category?: string
    audio: File
    cover?: File
  },
  onProgress?: (percent: number) => void,
) {
  const fd = new FormData()
  fd.append('title', payload.title)
  fd.append('artist', payload.artist)
  if (payload.album) fd.append('album', payload.album)
  if (payload.lyrics) fd.append('lyrics', payload.lyrics)
  if (payload.category) fd.append('category', payload.category)
  fd.append('audio', payload.audio)
  if (payload.cover) fd.append('cover', payload.cover)

  return api.post<any, UploadMusicResp>('/music/upload', fd, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (evt) => {
      if (!evt.total) return
      const p = Math.round((evt.loaded / evt.total) * 100)
      onProgress?.(p)
    },
  })
}
