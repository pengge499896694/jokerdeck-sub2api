import { extractApiErrorMessage } from '@/utils/apiError'
export interface PoolInputRow { name: string; baseUrl: string; apiKey: string }

export function poolBaseUrl(value: string): string {
  let url: URL
  try { url = new URL(value.trim()) } catch { throw new Error('请输入完整上游地址，例如 https://relay.example.com') }
  if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password || url.search || url.hash) throw new Error('上游地址只支持 HTTP / HTTPS，不能包含密码、查询参数或锚点')
  return url.toString().replace(/\/+$/, '')
}

// Errors identify a line without echoing its secret. Duplicate credentials are
// rejected before any discovery or account creation request is made.
export function parsePoolRows(text: string, commonUrl: string, prefix: string): PoolInputRow[] {
  const lines = text.split(/\r?\n/).map(value => value.trim()).filter(Boolean)
  if (!lines.length || lines.length > 100) throw new Error('每批请填写 1–100 行账号')
  const seen = new Set<string>()
  return lines.map((line, index) => {
    const parts = line.split('|').map(value => value.trim())
    if (parts.length !== 1 && parts.length !== 3) throw new Error(`第 ${index + 1} 行格式错误：填写 Key，或 名称|上游地址|Key`)
    const name = parts.length === 3 ? parts[0] : `${prefix.trim() || '上游'}-${index + 1}`
    let baseUrl: string
    try { baseUrl = poolBaseUrl(parts.length === 3 ? parts[1] : commonUrl) } catch { throw new Error(`第 ${index + 1} 行上游地址无效`) }
    const apiKey = parts.length === 3 ? parts[2] : parts[0]
    if (!name || name.length > 128 || !apiKey || apiKey.length > 4096 || /\s/.test(apiKey)) throw new Error(`第 ${index + 1} 行名称或 Key 无效`)
    const identity = `${baseUrl}\n${apiKey}`
    if (seen.has(identity)) throw new Error(`第 ${index + 1} 行与前面的账号重复`)
    seen.add(identity)
    return { name, baseUrl, apiKey }
  })
}

export function poolError(error: unknown): string {
  if (error && typeof error === 'object') {
    const value = error as { code?: string; status?: number }
    if (value.code === 'ECONNABORTED' || value.code === 'ETIMEDOUT') return '请求超时，请稍后刷新重试；若已提交新增账号，请先在账号管理中核对结果。'
    if (value.status === 0 || value.code === 'ERR_NETWORK') return '连接中断，未能完整收到服务器响应，请稍后刷新重试。'
    if (value.status === 401) return '身份验证失败，请检查登录状态或上游 Key。'
    if (value.status === 403) return '请求被拒绝，请检查账号权限和所选分组。'
    if (value.status === 429) return '请求过于频繁，请稍后重试。'
    if (value.status === 502 || value.status === 503 || value.status === 504) return '服务暂时不可用，请稍后重试。'
  }
  const message = extractApiErrorMessage(error, '请求失败，请刷新后重试')
  if (/invalid (?:api )?key|incorrect api key/i.test(message)) return '上游 Key 无效，请检查后重试。'
  if (/group mismatch/i.test(message)) return '账号与所选分组不匹配，请检查分组协议。'
  if (message === 'Network error. Please check your connection.') return '连接中断，未能完整收到服务器响应，请稍后刷新重试。'
  if (/SMTP\s*535/i.test(message)) return '邮件发送失败：SMTP 535 登录验证失败，请检查邮箱授权配置。'
  return /\p{Script=Han}/u.test(message) ? message : '请求失败，请检查配置与账号状态后重试。'
}

export function poolModelWarning(warning: { code: string; message: string }): string {
  const messages: Record<string, string> = {
    upstream_model_metadata_incomplete: '模型列表已获取，但模型能力信息尚不完整。',
    upstream_model_metadata_partial: '部分模型的能力信息已更新，其余模型的能力信息尚不完整。',
    grok_model_catalog_configured_fallback: '上游模型列表暂不可用，本次仅使用已配置模型补充能力信息。'
  }
  return messages[warning.code] || (/\p{Script=Han}/u.test(warning.message) ? warning.message : '上游返回了模型同步提示，请检查模型能力配置。')
}
