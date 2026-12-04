import { describe, expect, it } from 'vitest'
import { displaySize } from './displaySize'

describe('displaySize', () => {
  it('formats byte values without a decimal', () => {
    expect(displaySize(12)).toBe('12 b')
  })

  it('formats larger units with one decimal and lowercase labels', () => {
    expect(displaySize(1536)).toBe('1.5 kib')
    expect(displaySize(1024 ** 3)).toBe('1.0 gib')
  })

  it('returns zero for invalid and non-positive values', () => {
    expect(displaySize(0)).toBe('0 b')
    expect(displaySize(-1)).toBe('0 b')
    expect(displaySize(Number.NaN)).toBe('0 b')
  })
})
