// 当前前端不再解析音频标签，一律交由后端解析。
// 仅保留类型定义，避免引用报错。

export type AudioMeta = {
  title?: string
  artist?: string
  album?: string
  lyrics?: string
}

export async function readAudioMeta(_file: File): Promise<AudioMeta> {
  // 返回空对象，让调用方不要依赖前端解析
  return {}
}
