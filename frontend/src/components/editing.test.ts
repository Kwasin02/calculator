import { describe, expect, it } from 'vitest'
import { deleteBackward, insertText } from './editing'

const at = (position: number) => ({ start: position, end: position })

describe('insertText', () => {
  it.each([
    ['into empty text', '', at(0), '7', '7', 1],
    ['at the end', '12', at(2), '+', '12+', 3],
    ['at the start', '12', at(0), '(', '(12', 1],
    ['in the middle', '12', at(1), '×', '1×2', 2],
    ['over a selection', '1234', { start: 1, end: 3 }, '+', '1+4', 2],
    ['several characters', '', at(0), '√(', '√(', 2],
    ['with a caret past the end (text got shorter)', '12', at(9), '3', '123', 3],
    ['with a negative caret', '12', at(-1), '0', '012', 1],
  ])('inserts %s', (_name, value, selection, text, wantValue, wantCaret) => {
    expect(insertText(value, selection, text)).toEqual({ value: wantValue, caret: wantCaret })
  })
})

describe('deleteBackward', () => {
  it.each([
    ['the character before the caret', '123', at(3), '12', 2],
    ['in the middle', '123', at(2), '13', 1],
    ['a selection', '12345', { start: 1, end: 4 }, '15', 1],
    ['nothing at the start', '123', at(0), '123', 0],
    ['nothing in empty text', '', at(0), '', 0],
    ['with a caret past the end', '123', at(10), '12', 2],
  ])('deletes %s', (_name, value, selection, wantValue, wantCaret) => {
    expect(deleteBackward(value, selection)).toEqual({ value: wantValue, caret: wantCaret })
  })
})
