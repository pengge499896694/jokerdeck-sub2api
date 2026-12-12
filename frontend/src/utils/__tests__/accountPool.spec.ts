import { describe, expect, it } from 'vitest'
import { parsePoolRows, poolBaseUrl, poolError, poolModelWarning } from '../accountPool'
describe('account pool input', () => {
  it('accepts shared upstream and per-row credentials', () => {
    expect(parsePoolRows('key-a\nB|https://b.example/v1/|key-b', 'https://a.example/', 'Pool')).toEqual([{ name: 'Pool-1', baseUrl: 'https://a.example', apiKey: 'key-a' }, { name: 'B', baseUrl: 'https://b.example/v1', apiKey: 'key-b' }])
  })
  it('rejects duplicates, oversized batches and invalid URLs without echoing secrets', () => {
    expect(() => parsePoolRows('secret-key\nsecret-key', 'https://a.example', 'Pool')).toThrow('第 2 行')
    expect(() => parsePoolRows('secret-key', 'https://a.example?key=secret-key', 'Pool')).toThrow('第 1 行上游地址无效')
    expect(() => parsePoolRows(Array(101).fill('key').join('\n'), 'https://a.example', '')).toThrow('1–100')
    for (const url of ['file:///etc/passwd', 'https://u:p@a.example', 'https://a.example/#x']) expect(() => poolBaseUrl(url)).toThrow()
  })
  it('displays the actual API error rather than an object string', () => {
    expect(poolError({ message: 'SMTP 535 Login fail', reason: 'TEST_EMAIL_FAILED' })).toBe('邮件发送失败：SMTP 535 登录验证失败，请检查邮箱授权配置。')
  })
  it('distinguishes timeouts from interrupted responses in Chinese', () => {
    expect(poolError({ status: 0, code: 'ECONNABORTED' })).toContain('请求超时')
    expect(poolError({ status: 0, code: 'ERR_NETWORK' })).toContain('连接中断')
    expect(poolModelWarning({ code: 'upstream_model_metadata_partial', message: 'Some model capabilities were saved; remaining models are still incomplete.' })).toContain('部分模型的能力信息已更新')
  })
})
