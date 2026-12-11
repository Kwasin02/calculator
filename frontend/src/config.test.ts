import { describe, expect, it } from 'vitest'
import { DEFAULT_API_BASE_URL, resolveApiBaseUrl } from './config'

describe('resolveApiBaseUrl', () => {
  it.each([
    ['undefined', undefined, DEFAULT_API_BASE_URL],
    ['empty', '', DEFAULT_API_BASE_URL],
    ['whitespace', '   ', DEFAULT_API_BASE_URL],
    ['a plain URL', 'http://api.example.com', 'http://api.example.com'],
    ['a trailing slash', 'http://api.example.com/', 'http://api.example.com'],
    ['several trailing slashes', 'http://api.example.com///', 'http://api.example.com'],
    ['a path prefix', ' https://example.com/calc/ ', 'https://example.com/calc'],
  ])('handles %s', (_name, raw, expected) => {
    expect(resolveApiBaseUrl(raw)).toBe(expected)
  })
})
