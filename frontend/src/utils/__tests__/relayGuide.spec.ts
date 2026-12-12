import { describe, expect, it } from 'vitest'
import { relayEndpoints, powershellString, bashString } from '../relayGuide'

describe('relay tutorial addresses', () => {
  it.each(['https://relay.example', 'https://relay.example/', 'https://relay.example/v1/'])('creates one v1 prefix for %s', (input) => {
    expect(relayEndpoints(input)).toEqual({ root: 'https://relay.example', v1: 'https://relay.example/v1', models: 'https://relay.example/v1/models' })
  })
  it('preserves a provider-specific prefix', () => {
    expect(relayEndpoints('https://relay.example/antigravity/v1')?.v1).toBe('https://relay.example/antigravity/v1')
  })
  it.each(['javascript:alert(1)', 'https://user:password@relay.example', 'https://relay.example?api_key=secret', 'https://relay.example/#/login', 'relay.example'])('rejects unsafe or non-API input %s', (value) => {
    expect(relayEndpoints(value)).toBeNull()
  })
  it('quotes model names without making them shell commands', () => {
    expect(powershellString("model'$(private)")).toBe("'model''$(private)'")
    expect(bashString("model'$(private)")).toBe("'model'\\''$(private)'")
  })
})
