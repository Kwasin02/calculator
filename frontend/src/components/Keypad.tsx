import { KEYS } from './keys'

interface KeypadProps {
  onInsert: (text: string) => void
  onBackspace: () => void
  onClear: () => void
}

/**
 * On-screen keys, so the calculator is usable with a mouse or a phone without
 * hunting for × ÷ ^ √ on the keyboard. Typing in the input still works.
 * Every key is type="button" so it never submits the form.
 */
export function Keypad({ onInsert, onBackspace, onClear }: KeypadProps) {
  return (
    <div className="keypad" role="group" aria-label="Keypad">
      {KEYS.map((key) => (
        <button
          key={key.label}
          type="button"
          className={key.kind === 'operator' ? 'key key-operator' : 'key'}
          aria-label={key.name}
          onClick={() => {
            onInsert(key.insert)
          }}
        >
          {key.label}
        </button>
      ))}
      <button type="button" className="key key-wide key-clear" onClick={onClear}>
        Clear
      </button>
      <button type="button" className="key key-wide" aria-label="Delete last character" onClick={onBackspace}>
        ⌫
      </button>
    </div>
  )
}
