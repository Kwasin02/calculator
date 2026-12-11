/** Same limit as the backend (expression.MaxLength), counted in characters. */
export const MAX_EXPRESSION_LENGTH = 1000

export const MESSAGES = {
  required: 'Enter an expression, e.g. 2 + 3 × 4.',
  tooLong: `The expression must not exceed ${String(MAX_EXPRESSION_LENGTH)} characters.`,
  invalidCharacter: (character: string) =>
    `"${character}" is not allowed. Use numbers, + − × ÷ ^ % √ and parentheses.`,
  missingClose: 'A "(" is missing its closing ")".',
  missingOpen: 'A ")" has no matching "(".',
} as const

/**
 * A discriminated union: check `ok` and TypeScript narrows the type, so
 * `expression` only exists on success and `error` only on failure.
 */
export type ValidationResult = { ok: true; expression: string } | { ok: false; error: string }

// Characters the backend grammar can use. "e"/"E" is for exponents (1e3);
// the word "sqrt" is removed before this check.
const ALLOWED_CHARACTER = /[\d.eE\s+\-−*×/÷^%√()]/u

/**
 * Quick checks that give instant feedback before calling the API: empty input,
 * length, characters that can never be valid, and unbalanced parentheses.
 *
 * It deliberately does NOT re-implement the grammar. The backend parser is the
 * single source of truth for precedence and syntax, and it reports the exact
 * position of any other mistake (e.g. "2 + * 3").
 */
export function validateExpression(raw: string): ValidationResult {
  const expression = raw.trim()
  if (expression === '') return { ok: false, error: MESSAGES.required }

  // Array.from counts characters (code points), as the backend does, not UTF-16 units.
  if (Array.from(expression).length > MAX_EXPRESSION_LENGTH) return { ok: false, error: MESSAGES.tooLong }

  const withoutSqrt = expression.replace(/sqrt/giu, '')
  const invalid = Array.from(withoutSqrt).find((character) => !ALLOWED_CHARACTER.test(character))
  if (invalid !== undefined) return { ok: false, error: MESSAGES.invalidCharacter(invalid) }

  const parenthesesError = checkParentheses(expression)
  if (parenthesesError !== undefined) return { ok: false, error: parenthesesError }

  return { ok: true, expression }
}

function checkParentheses(expression: string): string | undefined {
  let open = 0
  for (const character of expression) {
    if (character === '(') open++
    if (character === ')') {
      if (open === 0) return MESSAGES.missingOpen
      open--
    }
  }
  return open > 0 ? MESSAGES.missingClose : undefined
}
