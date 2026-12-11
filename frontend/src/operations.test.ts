import { describe, expect, it } from 'vitest'
import { describeExpression, MAX_OPERANDS, OPERATION_INFO, OPERATIONS, operandLabel } from './operations'

describe('operations', () => {
  it('matches the operations the backend exposes', () => {
    expect(OPERATIONS).toEqual(['add', 'subtract', 'multiply', 'divide', 'power', 'sqrt', 'percentage'])
  })

  it.each([
    ['add', 2, MAX_OPERANDS],
    ['subtract', 2, MAX_OPERANDS],
    ['multiply', 2, MAX_OPERANDS],
    ['divide', 2, MAX_OPERANDS],
    ['power', 2, 2],
    ['percentage', 2, 2],
    ['sqrt', 1, 1],
  ] as const)('%s takes %d to %d operands (same as the backend)', (operation, min, max) => {
    expect(OPERATION_INFO[operation]).toMatchObject({ minOperands: min, maxOperands: max })
  })

  it.each([
    ['add', 0, 'Number 1'],
    ['add', 4, 'Number 5'],
    ['power', 0, 'Base'],
    ['power', 1, 'Exponent'],
    ['percentage', 0, 'Percent (%)'],
    ['percentage', 1, 'Of number'],
    ['sqrt', 0, 'Number'],
  ] as const)('labels %s input %d as %j', (operation, index, expected) => {
    expect(operandLabel(operation, index)).toBe(expected)
  })

  it.each([
    ['add', [1, 2, 3], '1 + 2 + 3'],
    ['subtract', [20, 5, -3], '20 − 5 − -3'],
    ['multiply', [2, 3], '2 × 3'],
    ['divide', [100, 5, 2], '100 ÷ 5 ÷ 2'],
    ['power', [2, 8], '2 ^ 8'],
    ['percentage', [20, 50], '20% of 50'],
    ['sqrt', [16], '√16'],
  ] as const)('describes %s %j as %j', (operation, operands, expected) => {
    expect(describeExpression(operation, operands)).toBe(expected)
  })

  it('does not print "undefined" when operands are missing', () => {
    expect(describeExpression('power', [])).toBe(' ^ ')
    expect(describeExpression('percentage', [])).toBe('% of ')
    expect(describeExpression('sqrt', [])).toBe('√')
  })
})
