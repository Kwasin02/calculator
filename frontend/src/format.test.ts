import { describe, expect, it } from 'vitest'
import { formatResult } from './format'

describe('formatResult', () => {
  it.each([
    [5, '5'],
    [2.5, '2.5'],
    [-12, '-12'],
    [0, '0'],
    [0.1 + 0.2, '0.3'], // hides binary floating-point noise
    [1 / 3, '0.333333333333'], // 12 significant digits
    [1e21, '1e+21'],
    [1.5e-7, '1.5e-7'],
    [123456789012345, '123456789012000'],
  ])('formats %d as %j', (value, expected) => {
    expect(formatResult(value)).toBe(expected)
  })
})
