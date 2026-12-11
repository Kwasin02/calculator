/**
 * The operations the backend supports. `as const` makes this a readonly tuple
 * of string literals, so `Operation` below is the union 'add' | 'subtract' | …
 * and TypeScript rejects any other string at compile time.
 */
export const OPERATIONS = ['add', 'subtract', 'multiply', 'divide', 'power', 'sqrt', 'percentage'] as const

export type Operation = (typeof OPERATIONS)[number]

/** Mirrors calculator.MaxOperands in the backend. */
export const MAX_OPERANDS = 100

interface OperationInfo {
  /** Accessible name shown to screen readers and used as the button tooltip. */
  label: string
  /** Short symbol shown on the button and between operands in the expression. */
  symbol: string
  /** How many operands the operation accepts (mirrors the backend's Arity). */
  minOperands: number
  maxOperands: number
  /** Input labels by position. Positions without a label use "Number N". */
  operandLabels?: readonly string[]
}

const VARIADIC = { minOperands: 2, maxOperands: MAX_OPERANDS } as const

// The Record type makes a missing operation a compile error.
export const OPERATION_INFO: Record<Operation, OperationInfo> = {
  add: { ...VARIADIC, label: 'Add', symbol: '+' },
  subtract: { ...VARIADIC, label: 'Subtract', symbol: '−' },
  multiply: { ...VARIADIC, label: 'Multiply', symbol: '×' },
  divide: { ...VARIADIC, label: 'Divide', symbol: '÷' },
  power: { label: 'Power', symbol: 'xʸ', minOperands: 2, maxOperands: 2, operandLabels: ['Base', 'Exponent'] },
  sqrt: { label: 'Square root', symbol: '√', minOperands: 1, maxOperands: 1, operandLabels: ['Number'] },
  percentage: {
    label: 'Percentage',
    symbol: '%',
    minOperands: 2,
    maxOperands: 2,
    operandLabels: ['Percent (%)', 'Of number'],
  },
}

/** Label for the input at `index` (0-based), e.g. "Base" or "Number 3". */
export function operandLabel(operation: Operation, index: number): string {
  return OPERATION_INFO[operation].operandLabels?.[index] ?? `Number ${String(index + 1)}`
}

/** Human-readable expression, e.g. "20 − 5 − 3", "√16", "20% of 50". */
export function describeExpression(operation: Operation, operands: readonly number[]): string {
  const [a, b] = operands.map(String)
  switch (operation) {
    case 'sqrt':
      return `√${a ?? ''}`
    case 'percentage':
      return `${a ?? ''}% of ${b ?? ''}`
    case 'power':
      return `${a ?? ''} ^ ${b ?? ''}`
    default:
      return operands.map(String).join(` ${OPERATION_INFO[operation].symbol} `)
  }
}
