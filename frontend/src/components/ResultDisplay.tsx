import { formatResult } from '../format'

/**
 * Every state the result area can be in. Modelling it as one union (instead of
 * separate isLoading / error / result variables) makes impossible combinations
 * such as "loading AND error" unrepresentable.
 */
export type Outcome =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'success'; expression: string; result: number }
  | { status: 'error'; message: string }

interface ResultDisplayProps {
  outcome: Outcome
}

/** aria-live="polite" makes screen readers announce changes to this area. */
export function ResultDisplay({ outcome }: ResultDisplayProps) {
  return (
    <div className="result" aria-live="polite">
      {renderOutcome(outcome)}
    </div>
  )
}

function renderOutcome(outcome: Outcome) {
  switch (outcome.status) {
    case 'idle':
      return <p className="result-placeholder">Type an expression and press Calculate.</p>
    case 'loading':
      return (
        <p className="result-loading" role="status">
          <span className="spinner" aria-hidden="true" />
          Waiting for the server…
        </p>
      )
    case 'success':
      return (
        <p className="result-success" role="status">
          <span className="result-expression">{outcome.expression} =</span>
          {/* A <span>, not <output>: <output> has an implicit role="status",
              which would nest a second live region inside this one. */}
          <span className="result-value">{formatResult(outcome.result)}</span>
        </p>
      )
    case 'error':
      return (
        <p className="result-error" role="alert">
          {outcome.message}
        </p>
      )
  }
}
