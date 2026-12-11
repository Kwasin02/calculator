import type { Operation } from '../operations'

/** One entry per input, in order: an error message, or undefined if valid. */
export type FieldErrors = (string | undefined)[]

/**
 * A discriminated union: check `ok` and TypeScript narrows the type, so
 * `operands` only exists on success and `errors` only on failure.
 */
export type ValidationResult = { ok: true; operands: number[] } | { ok: false; errors: FieldErrors }

export const MESSAGES = {
  required: 'This field is required.',
  notANumber: 'Enter a valid number, e.g. 42, -3.5 or 1e3.',
  tooLarge: 'This number is too large.',
  divisionByZero: 'Cannot divide by zero.',
  negativeSqrt: 'Cannot take the square root of a negative number.',
} as const

// Optional sign, digits with an optional decimal point (".5" and "5." allowed),
// optional exponent. Rejects things Number() would accept but a user did not
// mean as a number: "", "0x10", "Infinity", "1,5", "1_000".
const NUMBER_PATTERN = /^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$/

type ParsedOperand = { ok: true; value: number } | { ok: false; error: string }

export function parseOperand(raw: string): ParsedOperand {
  const text = raw.trim()
  if (text === '') return { ok: false, error: MESSAGES.required }
  if (!NUMBER_PATTERN.test(text)) return { ok: false, error: MESSAGES.notANumber }
  const value = Number(text)
  if (!Number.isFinite(value)) return { ok: false, error: MESSAGES.tooLarge }
  return { ok: true, value }
}

/** Errors we can detect for a single well-formed number before calling the API. */
function domainError(operation: Operation, index: number, value: number): string | undefined {
  if (operation === 'divide' && index > 0 && value === 0) return MESSAGES.divisionByZero
  if (operation === 'sqrt' && value < 0) return MESSAGES.negativeSqrt
  return undefined
}

/**
 * Validates the raw input strings for an operation, one error slot per input.
 * It catches what we can know before calling the API (empty, not a number,
 * ÷0, √negative). How many inputs there are is controlled by the UI from the
 * operation's arity; the backend still validates everything and remains the
 * source of truth, e.g. for overflow.
 */
export function validateCalculation(operation: Operation, rawOperands: readonly string[]): ValidationResult {
  const errors: FieldErrors = []
  const operands: number[] = []

  rawOperands.forEach((raw, index) => {
    const parsed = parseOperand(raw)
    if (!parsed.ok) {
      errors.push(parsed.error)
      return
    }
    errors.push(domainError(operation, index, parsed.value))
    operands.push(parsed.value)
  })

  return errors.every((error) => error === undefined) ? { ok: true, operands } : { ok: false, errors }
}
