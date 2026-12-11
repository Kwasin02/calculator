import { useRef, useState, type SubmitEvent, type SyntheticEvent } from 'react'
import { ApiError } from '../api/client'
import type { CalculatorClient } from '../api/types'
import { validateExpression } from '../validation/validate'
import { deleteBackward, insertText, type Edit, type Selection } from './editing'
import { Keypad } from './Keypad'
import { ResultDisplay, type Outcome } from './ResultDisplay'

interface CalculatorProps {
  /**
   * Injected rather than imported, so tests can pass a fake client and the
   * component never knows about fetch or URLs (dependency inversion).
   */
  client: CalculatorClient
}

const GENERIC_ERROR = 'Something went wrong. Please try again.'
const INPUT_ID = 'expression'
const HINT_ID = 'expression-hint'
const ERROR_ID = 'expression-error'

export function Calculator({ client }: CalculatorProps) {
  const [expression, setExpression] = useState('')
  const [fieldError, setFieldError] = useState<string | undefined>(undefined)
  const [outcome, setOutcome] = useState<Outcome>({ status: 'idle' })

  // Where the caret was last seen in the input. Clicking a keypad button moves
  // focus away from the input, so it is remembered here. A ref, not state:
  // changing it must not re-render.
  const selection = useRef<Selection>({ start: 0, end: 0 })

  const loading = outcome.status === 'loading'

  function rememberSelection(event: SyntheticEvent<HTMLInputElement>) {
    const { selectionStart, selectionEnd, value } = event.currentTarget
    selection.current = { start: selectionStart ?? value.length, end: selectionEnd ?? value.length }
  }

  function apply(edit: Edit) {
    setExpression(edit.value)
    setFieldError(undefined) // editing clears the previous validation error
    selection.current = { start: edit.caret, end: edit.caret }
  }

  function handleClear() {
    apply({ value: '', caret: 0 })
    setOutcome({ status: 'idle' })
  }

  async function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault() // stop the browser's full-page form submission

    const validation = validateExpression(expression)
    if (!validation.ok) {
      setFieldError(validation.error)
      setOutcome({ status: 'idle' })
      return
    }

    setOutcome({ status: 'loading' })
    try {
      const result = await client.evaluate(validation.expression)
      setOutcome({ status: 'success', expression: validation.expression, result })
    } catch (error) {
      setOutcome({ status: 'error', message: error instanceof ApiError ? error.message : GENERIC_ERROR })
    }
  }

  return (
    <form
      className="calculator"
      noValidate
      aria-busy={loading}
      onSubmit={(event) => {
        void handleSubmit(event)
      }}
    >
      {/* A disabled fieldset disables every control inside it, so the input
          cannot change while a request is in flight and the result always matches it. */}
      <fieldset className="controls" disabled={loading}>
        <div className="field">
          <label htmlFor={INPUT_ID}>Expression</label>
          <input
            id={INPUT_ID}
            type="text"
            className="expression-input"
            value={expression}
            placeholder="e.g. 2 + 3 × (4 − 1)"
            autoComplete="off"
            autoCorrect="off"
            autoCapitalize="off"
            spellCheck={false}
            enterKeyHint="go"
            aria-invalid={fieldError !== undefined}
            aria-describedby={fieldError === undefined ? HINT_ID : `${HINT_ID} ${ERROR_ID}`}
            onChange={(event) => {
              apply({ value: event.target.value, caret: event.target.selectionStart ?? event.target.value.length })
            }}
            onSelect={rememberSelection}
          />
          <p id={HINT_ID} className="field-hint">
            × and ÷ are done before + and −. Use parentheses to change the order.
          </p>
          {fieldError !== undefined && (
            <p id={ERROR_ID} className="field-error">
              {fieldError}
            </p>
          )}
        </div>

        <Keypad
          onInsert={(text) => {
            apply(insertText(expression, selection.current, text))
          }}
          onBackspace={() => {
            apply(deleteBackward(expression, selection.current))
          }}
          onClear={handleClear}
        />

        <button type="submit" className="submit">
          {loading ? 'Calculating…' : 'Calculate'}
        </button>
      </fieldset>

      <ResultDisplay outcome={outcome} />
    </form>
  )
}
