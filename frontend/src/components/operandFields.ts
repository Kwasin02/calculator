import { OPERATION_INFO, type Operation } from '../operations'

/**
 * One input in the dynamic list. `id` is a stable identity used as the React
 * `key`: unlike the array index, it stays with the same input when another
 * one is removed, so React never moves a typed value or focus to the wrong box.
 */
export interface OperandField {
  id: number
  value: string
  error?: string | undefined
}

let nextId = 0

export function createField(value = ''): OperandField {
  nextId += 1
  return { id: nextId, value }
}

/** The initial list for an operation: as many empty inputs as it requires. */
export function initialFields(operation: Operation): OperandField[] {
  return Array.from({ length: OPERATION_INFO[operation].minOperands }, () => createField())
}

/**
 * Adapts the current inputs to another operation: keeps typed values, drops
 * inputs beyond the new maximum, adds empty ones up to the new minimum, and
 * clears errors (they belonged to the previous operation).
 */
export function fitToOperation(fields: readonly OperandField[], operation: Operation): OperandField[] {
  const { minOperands, maxOperands } = OPERATION_INFO[operation]
  const kept = fields.slice(0, maxOperands).map(({ id, value }) => ({ id, value }))
  while (kept.length < minOperands) kept.push(createField())
  return kept
}
