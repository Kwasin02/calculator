import { describe, expect, it } from 'vitest'
import { MESSAGES, parseOperand, validateCalculation } from './validate'

describe('parseOperand', () => {
  it.each([
    ['42', 42],
    ['-3.5', -3.5],
    ['+7', 7],
    ['0', 0],
    ['.5', 0.5],
    ['5.', 5],
    ['1e3', 1000],
    ['2.5E-2', 0.025],
    ['  12  ', 12], // surrounding whitespace is ignored
  ])('accepts %j as %d', (raw, expected) => {
    expect(parseOperand(raw)).toEqual({ ok: true, value: expected })
  })

  it.each(['', '   '])('rejects empty input %j as required', (raw) => {
    expect(parseOperand(raw)).toEqual({ ok: false, error: MESSAGES.required })
  })

  // All of these are accepted by Number() but are not what a user means by a number.
  it.each(['abc', '1..2', '1,5', '0x10', 'Infinity', 'NaN', '1_000', '--1', '1e', 'e5', '.', '-'])(
    'rejects %j as not a number',
    (raw) => {
      expect(parseOperand(raw)).toEqual({ ok: false, error: MESSAGES.notANumber })
    },
  )

  it('rejects numbers outside the float64 range', () => {
    expect(parseOperand('1e400')).toEqual({ ok: false, error: MESSAGES.tooLarge })
  })
})

describe('validateCalculation', () => {
  it('returns the parsed operands in order', () => {
    expect(validateCalculation('add', ['2', '3'])).toEqual({ ok: true, operands: [2, 3] })
  })

  it('handles any number of operands', () => {
    expect(validateCalculation('add', ['1', '2', '3', '4', '5'])).toEqual({ ok: true, operands: [1, 2, 3, 4, 5] })
  })

  it('handles a single operand', () => {
    expect(validateCalculation('sqrt', ['16'])).toEqual({ ok: true, operands: [16] })
  })

  it('reports one error slot per input, undefined for valid ones', () => {
    expect(validateCalculation('multiply', ['', '4', 'x'])).toEqual({
      ok: false,
      errors: [MESSAGES.required, undefined, MESSAGES.notANumber],
    })
  })

  it.each(['0', '-0', '0.0', '0e5'])('rejects division by %j', (zero) => {
    expect(validateCalculation('divide', ['1', zero])).toEqual({
      ok: false,
      errors: [undefined, MESSAGES.divisionByZero],
    })
  })

  it('rejects a zero divisor in any later position', () => {
    expect(validateCalculation('divide', ['8', '2', '0'])).toEqual({
      ok: false,
      errors: [undefined, undefined, MESSAGES.divisionByZero],
    })
  })

  it('allows zero as the dividend', () => {
    expect(validateCalculation('divide', ['0', '5'])).toEqual({ ok: true, operands: [0, 5] })
  })

  it('allows zero in later positions for operations other than divide', () => {
    expect(validateCalculation('multiply', ['5', '0', '2'])).toEqual({ ok: true, operands: [5, 0, 2] })
  })

  it('rejects the square root of a negative number', () => {
    expect(validateCalculation('sqrt', ['-4'])).toEqual({ ok: false, errors: [MESSAGES.negativeSqrt] })
  })

  it('reports a parse error, not a sqrt error, for invalid sqrt input', () => {
    expect(validateCalculation('sqrt', ['x'])).toEqual({ ok: false, errors: [MESSAGES.notANumber] })
  })

  it('allows negative numbers where the math is defined', () => {
    expect(validateCalculation('power', ['-2', '3'])).toEqual({ ok: true, operands: [-2, 3] })
  })
})
