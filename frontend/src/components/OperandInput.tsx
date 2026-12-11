interface OperandInputProps {
  id: string
  label: string
  value: string
  error?: string | undefined
  autoFocus?: boolean
  onChange: (value: string) => void
  /** When provided, a remove button is shown next to the input. */
  onRemove?: (() => void) | undefined
}

/**
 * A controlled text input: React state is the single source of truth for its
 * value. It is type="text", not type="number", because a number input reports
 * "" for invalid text like "1..2", which would hide the error from our
 * validation and from the user.
 */
export function OperandInput({ id, label, value, error, autoFocus = false, onChange, onRemove }: OperandInputProps) {
  const errorId = `${id}-error`
  const hasError = error !== undefined
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <div className="field-row">
        <input
          id={id}
          type="text"
          autoComplete="off"
          spellCheck={false}
          // Only true for an input the user just added with "Add number".
          autoFocus={autoFocus}
          value={value}
          onChange={(event) => {
            onChange(event.target.value)
          }}
          aria-invalid={hasError}
          aria-describedby={hasError ? errorId : undefined}
        />
        {onRemove !== undefined && (
          <button type="button" className="remove-operand" aria-label={`Remove ${label}`} onClick={onRemove}>
            ×
          </button>
        )}
      </div>
      {hasError && (
        <p id={errorId} className="field-error">
          {error}
        </p>
      )}
    </div>
  )
}
