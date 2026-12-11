import { describe, expect, it } from 'vitest'
import { MAX_EXPRESSION_LENGTH, MESSAGES, validateExpression } from './validate'

describe('validateExpression', () => {
  it.each([
    ['a single number', '42'],
    ['the four basic operations', '1 + 2 - 3 * 4 / 5'],
    ['unicode operators', '6 × 4 ÷ 3 − 1'],
    ['power, percent and square root', '2^3 + 50% + √(9)'],
    ['the sqrt word in any case', 'sqrt(4) + SQRT(9) + Sqrt 16'],
    ['decimals and exponents', '.5 + 2.75 + 1e3 + 2.5E-4'],
    ['nested parentheses', '((1 + 2) * (3 + 4))'],
  ])('accepts %s', (_name, input) => {
    expect(validateExpression(input)).toEqual({ ok: true, expression: input })
  })

  it('trims surrounding whitespace', () => {
    expect(validateExpression('  1 + 1 \n')).toEqual({ ok: true, expression: '1 + 1' })
  })

  it.each([
    ['empty', ''],
    ['only spaces', '   '],
  ])('requires an expression (%s)', (_name, input) => {
    expect(validateExpression(input)).toEqual({ ok: false, error: MESSAGES.required })
  })

  it('accepts the maximum length and rejects one more character', () => {
    expect(validateExpression('1'.repeat(MAX_EXPRESSION_LENGTH)).ok).toBe(true)
    expect(validateExpression('1'.repeat(MAX_EXPRESSION_LENGTH + 1))).toEqual({ ok: false, error: MESSAGES.tooLong })
  })

  it('counts characters, not UTF-16 units, like the backend', () => {
    // "𝟏" is one character but two UTF-16 units; it is rejected as invalid,
    // not as too long, which shows the length check counted it once.
    const input = '1'.repeat(MAX_EXPRESSION_LENGTH - 1) + '𝟏'
    expect(validateExpression(input)).toEqual({ ok: false, error: MESSAGES.invalidCharacter('𝟏') })
  })

  it.each([
    ['a letter', '2 + x', 'x'],
    ['an unknown name', 'pi * 2', 'p'],
    ['a comma as decimal separator', '1,5 + 1', ','],
    ['an ampersand', '2 & 3', '&'],
    ['a word that contains sqrt', 'sqrtx(4)', 'x'],
  ])('rejects %s and names the character', (_name, input, character) => {
    expect(validateExpression(input)).toEqual({ ok: false, error: MESSAGES.invalidCharacter(character) })
  })

  it.each([
    ['an unclosed "("', '(1 + 2', MESSAGES.missingClose],
    ['an unclosed inner "("', '((1 + 2) * 3', MESSAGES.missingClose],
    ['a ")" without "("', '1 + 2)', MESSAGES.missingOpen],
    ['a ")" before its "("', ')1 + 2(', MESSAGES.missingOpen],
  ])('rejects %s', (_name, input, error) => {
    expect(validateExpression(input)).toEqual({ ok: false, error })
  })

  it('leaves other syntax errors to the backend, which reports the position', () => {
    expect(validateExpression('2 + * 3').ok).toBe(true)
  })
})
