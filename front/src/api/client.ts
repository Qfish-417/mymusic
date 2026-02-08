import axios from 'axios'

export type ApiResult<T> = {
  code: number
  msg: string
  data: T
}

const api = axios.create({
  baseURL: '/v1',
  timeout: 15000,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers = config.headers ?? {}
    // go-zero jwt 默认使用 Authorization: Bearer <token>
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (resp) => {
    const body = resp.data as ApiResult<any>
    if (body && typeof body.code === 'number') {
      // 你的后端 biz.Success 使用的 code 不是 0，而是 200（从登录返回可见）
      if (body.code === 0 || body.code === 200) return body.data
      const err = new Error(body.msg || '请求失败') as Error & { code?: number }
      err.code = body.code
      throw err
    }
    // 非标准响应，直接透传
    return resp.data
  },
  (err) => {
    throw err
  },
)

export default api
