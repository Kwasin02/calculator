import { describe, expect, it } from 'vitest'
import { MAX_OPERANDS } from '../operations'
import { createField, fitToOperation, initialFields } from './operandFields'

describe('createField', () => {
  it('creates fields with unique ids', () => {
    const ids = Array.from({ length: 50 }, () => createField().id)
    expect(new Set(ids).size).toBe(50)
  })

  it('starts empty unless a value is given', () => {
    expect(createField().value).toBe('')
    expect(createField('7').value).toBe('7')
  })
})

describe('initialFields', () => {
  it.each([
    ['add', 2],
    ['power', 2],
    ['sqrt', 1],
  ] as const)('creates the minimum number of inputs for %s (%d)', (operation, count) => {
    const fields = initialFields(operation)
    expect(fields).toHaveLength(count)
    expect(fields.every((field) => field.value === '')).toBe(true)
  })
})

describe('fitToOperation', () => {
  const three = () => [createField('1'), createField('2'), createField('3')]

  it('keeps all inputs when they fit', () => {
    const fields = three()
    expect(fitToOperation(fields, 'multiply')).toEqual(fields.map(({ id, value }) => ({ id, value })))
  })

  it('drops inputs beyond the new maximum, keeping the first ones', () => {
    const fields = three()
    expect(fitToOperation(fields, 'power').map((f) => f.value)).toEqual(['1', '2'])
    expect(fitToOperation(fields, 'sqrt').map((f) => f.value)).toEqual(['1'])
  })

  it('keeps the same ids so React keeps the same inputs', () => {
    const fields = three()
    expect(fitToOperation(fields, 'power').map((f) => f.id)).toEqual([fields[0]?.id, fields[1]?.id])
  })

  it('adds empty inputs up to the new minimum', () => {
    const result = fitToOperation([createField('9')], 'add')
    expect(result.map((f) => f.value)).toEqual(['9', ''])
  })

  it('clears errors, which belonged to the previous operation', () => {
    const fields = [{ ...createField('-4'), error: 'old error' }, createField('2')]
    expect(fitToOperation(fields, 'add').every((f) => f.error === undefined)).toBe(true)
  })

  it('never exceeds MAX_OPERANDS', () => {
    const many = Array.from({ length: MAX_OPERANDS + 5 }, () => createField('1'))
    expect(fitToOperation(many, 'add')).toHaveLength(MAX_OPERANDS)
  })
})
