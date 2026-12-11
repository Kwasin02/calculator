/**
 * Pure text-editing helpers for the on-screen keypad. They take the current
 * text and caret/selection and return the new text and caret, so they can be
 * unit-tested without a DOM.
 */

export interface Selection {
  start: number
  end: number
}

export interface Edit {
  value: string
  caret: number
}

/** Keeps a remembered selection inside the text, which may have changed since. */
function clamp({ start, end }: Selection, length: number): Selection {
  const s = Math.min(Math.max(start, 0), length)
  const e = Math.min(Math.max(end, s), length)
  return { start: s, end: e }
}

/** Inserts text at the caret, replacing the selected text if there is any. */
export function insertText(value: string, selection: Selection, text: string): Edit {
  const { start, end } = clamp(selection, value.length)
  return { value: value.slice(0, start) + text + value.slice(end), caret: start + text.length }
}

/** Deletes the selected text, or the character before the caret (Backspace). */
export function deleteBackward(value: string, selection: Selection): Edit {
  const { start, end } = clamp(selection, value.length)
  if (start !== end) return { value: value.slice(0, start) + value.slice(end), caret: start }
  if (start === 0) return { value, caret: 0 }
  return { value: value.slice(0, start - 1) + value.slice(start), caret: start - 1 }
}
