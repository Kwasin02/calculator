import { OPERATION_INFO, OPERATIONS, type Operation } from '../operations'

interface OperationSelectorProps {
  value: Operation
  onChange: (operation: Operation) => void
}

/**
 * A radio group styled as buttons. Native radios give keyboard support (arrow
 * keys) and screen-reader semantics ("radio, 1 of 7, checked") for free.
 */
export function OperationSelector({ value, onChange }: OperationSelectorProps) {
  return (
    <fieldset className="operations">
      <legend>Operation</legend>
      <div className="operations-grid">
        {OPERATIONS.map((operation) => {
          const info = OPERATION_INFO[operation]
          return (
            <label key={operation} className="operation" title={info.label}>
              <input
                type="radio"
                name="operation"
                value={operation}
                checked={value === operation}
                onChange={() => {
                  onChange(operation)
                }}
              />
              <span className="operation-symbol" aria-hidden="true">
                {info.symbol}
              </span>
              <span className="visually-hidden">{info.label}</span>
            </label>
          )
        })}
      </div>
    </fieldset>
  )
}
