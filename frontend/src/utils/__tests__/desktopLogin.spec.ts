import { describe, expect, it } from 'vitest'
import { desktopLoginRequest } from '../desktopLogin'
describe('desktop login callback validation', () => {
  const state = 'a'.repeat(43)
  it('accepts only a random-port IPv4 loopback callback', () => {
    expect(desktopLoginRequest({ callback: 'http://127.0.0.1:41960/callback', state })).toEqual({ callback: 'http://127.0.0.1:41960/callback', state })
    for (const callback of ['https://attacker.example/callback', 'http://127.0.0.1.evil:41960/callback', 'http://localhost:41960/callback', 'http://127.0.0.1:80/callback', 'http://127.0.0.1:41960/other', 'http://user:pass@127.0.0.1:41960/callback', 'http://127.0.0.1:41960/callback?x=1']) expect(desktopLoginRequest({ callback, state })).toBeNull()
    expect(desktopLoginRequest({ callback: 'http://127.0.0.1:41960/callback', state: ['a', 'b'] })).toBeNull()
  })
})
