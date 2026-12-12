import { describe, expect, it } from 'vitest'
import { normalizeGatewayModelId } from '@/api/canvas'

describe('normalizeGatewayModelId', () => {
  it('keeps the super-resolution alias for model mapping', () => {
    expect(normalizeGatewayModelId('[超分] gpt-image-2')).toBe('[超分] gpt-image-2')
    expect(normalizeGatewayModelId('[超分] [超分] gpt-image-2.5-sunburst')).toBe(
      '[超分] [超分] gpt-image-2.5-sunburst'
    )
  })

  it('preserves channel routing prefixes', () => {
    expect(normalizeGatewayModelId(' [AS专线] gemini-3.1-flash-image ')).toBe('[AS专线] gemini-3.1-flash-image')
    expect(normalizeGatewayModelId('[专线] gemini-3.1-flash-image')).toBe('[专线] gemini-3.1-flash-image')
  })
})
