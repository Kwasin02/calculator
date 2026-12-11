import { useState, type SubmitEvent } from 'react'
import { ApiError } from '../api/client'
import type { CalculatorClient } from '../api/types'
import { describeExpression, OPERATION_INFO, operandLabel, type Operation } from '../operations'
import { validateCalculation } from '../validation/validate'
import { createField, fitToOperation, initialFields, type OperandField } from './operandFields'
import { OperandInput } from './OperandInput'
import { OperationSelector } from './OperationSelector'
import { ResultDisplay, type Outcome } from './ResultDisplay'

interface CalculatorProps {
  /**
   * Injected rather than imported, so tests can pass a fake client and the
   * component never knows about fetch or URLs (dependency inversion).
   */
  client: CalculatorClient
}

const INITIAL_OPERATION: Operation = 'add'
const GENERIC_ERROR = 'Something went wrong. Please try again.'

export function Calculator({ client }: CalculatorProps) {
  const [operation, setOperation] = useState<Operation>(INITIAL_OPERATION)
  // A lazy initializer runs only on the first render, not on every render.
  const [fields, setFields] = useState<OperandField[]>(() => initialFields(INITIAL_OPERATION))
  const [addedFieldId, setAddedFieldId] = useState<number | null>(null)
  const [outcome, setOutcome] = useState<Outcome>({ status: 'idle' })

  const { minOperands, maxOperands } = OPERATION_INFO[operation]
  const canAdd = fields.length < maxOperands
  const canRemove = fields.length > minOperands
  const loading = outcome.status === 'loading'

  function handleOperationChange(next: Operation) {
    setOperation(next)
    setFields((prev) => fitToOperation(prev, next))
    // A result or error for the previous operation would be misleading now.
    setOutcome({ status: 'idle' })
  }

  function handleInputChange(id: number, value: string) {
    // Functional updates read the latest state, avoiding stale-closure bugs.
    // Editing a field clears its own error.
    setFields((prev) => prev.map((field) => (field.id === id ? { id, value } : field)))
  }

  function handleAdd() {
    const field = createField()
    setFields((prev) => [...prev, field])
    setAddedFieldId(field.id)
  }

  function handleRemove(id: number) {
    setFields((prev) => prev.filter((field) => field.id !== id))
  }

  async function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault() // stop the browser's full-page form submission

    const validation = validateCalculation(
      operation,
      fields.map((field) => field.value),
    )
    if (!validation.ok) {
      const { errors } = validation
      setFields((prev) => prev.map((field, index) => ({ ...field, error: errors[index] })))
      setOutcome({ status: 'idle' })
      return
    }

    const { operands } = validation
    setOutcome({ status: 'loading' })
    try {
      const result = await client.calculate(operation, operands)
      setOutcome({ status: 'success', expression: describeExpression(operation, operands), result })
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
      {/* A disabled fieldset disables every control inside it, so inputs cannot
          change while a request is in flight and the result always matches them. */}
      <fieldset className="controls" disabled={loading}>
        <OperationSelector value={operation} onChange={handleOperationChange} />

        <div className="operands">
          {fields.map((field, index) => (
            <OperandInput
              key={field.id}
              id={`operand-${String(field.id)}`}
              label={operandLabel(operation, index)}
              value={field.value}
              error={field.error}
              autoFocus={field.id === addedFieldId}
              onChange={(value) => {
                handleInputChange(field.id, value)
              }}
              onRemove={
                canRemove
                  ? () => {
                      handleRemove(field.id)
                    }
                  : undefined
              }
            />
          ))}
        </div>

        {canAdd && (
          <button type="button" className="add-operand" onClick={handleAdd}>
            + Add number
          </button>
        )}

        <button type="submit" className="submit">
          {loading ? 'Calculating…' : 'Calculate'}
        </button>
      </fieldset>

      <ResultDisplay outcome={outcome} />
    </form>
  )
}
