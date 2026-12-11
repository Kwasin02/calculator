import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../api/client'
import type { CalculatorClient } from '../api/types'
import { MAX_OPERANDS } from '../operations'
import { MESSAGES } from '../validation/validate'
import { Calculator } from './Calculator'

// These tests use the component like a user does: find elements by their
// accessible role and label (as a screen reader would), type, click, and
// assert on what is visible. They never reach into component state.

function setup(calculate: CalculatorClient['calculate'] = vi.fn(() => Promise.resolve(0))) {
  const client = { calculate: vi.fn(calculate) }
  const user = userEvent.setup()
  render(<Calculator client={client} />)
  return { client, user }
}

/** A promise we resolve or reject from the test, to observe the loading state. */
function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

// Matches both "Calculate" and "Calculating…" (the label while loading).
const calculateButton = () => screen.getByRole('button', { name: /^calculat/i })
const addButton = () => screen.getByRole('button', { name: '+ Add number' })
const input = (label: string) => screen.getByLabelText(label)
const allInputs = () => screen.getAllByRole('textbox')

describe('Calculator', () => {
  it('starts with "Add" selected, two inputs and an idle message', () => {
    setup()
    expect(screen.getByRole('radio', { name: 'Add' })).toBeChecked()
    expect(allInputs()).toHaveLength(2)
    expect(input('Number 1')).toHaveValue('')
    expect(input('Number 2')).toHaveValue('')
    expect(screen.getByText(/enter the numbers/i)).toBeInTheDocument()
  })

  it('offers all seven operations', () => {
    setup()
    const names = screen.getAllByRole('radio').map((radio) => radio.getAttribute('value'))
    expect(names).toEqual(['add', 'subtract', 'multiply', 'divide', 'power', 'sqrt', 'percentage'])
  })

  it('calls the API with parsed numbers and shows the expression and result', async () => {
    const { client, user } = setup(() => Promise.resolve(5))

    await user.type(input('Number 1'), '2')
    await user.type(input('Number 2'), '3')
    await user.click(calculateButton())

    expect(client.calculate).toHaveBeenCalledExactlyOnceWith('add', [2, 3])
    const status = await screen.findByRole('status')
    expect(status).toHaveTextContent('2 + 3 =')
    expect(status).toHaveTextContent('5')
  })

  describe('more than two numbers', () => {
    it('adds an input, focuses it, and sends every number in order', async () => {
      const { client, user } = setup(() => Promise.resolve(12))

      await user.click(screen.getByRole('radio', { name: 'Subtract' }))
      await user.type(input('Number 1'), '20')
      await user.type(input('Number 2'), '5')
      await user.click(addButton())

      expect(input('Number 3')).toHaveFocus() // the user can type right away
      await user.keyboard('3')
      await user.click(calculateButton())

      expect(client.calculate).toHaveBeenCalledExactlyOnceWith('subtract', [20, 5, 3])
      expect(await screen.findByRole('status')).toHaveTextContent('20 − 5 − 3 =')
    })

    it('shows remove buttons only when there are more inputs than the minimum', async () => {
      const { user } = setup()
      expect(screen.queryByRole('button', { name: /^remove/i })).not.toBeInTheDocument()

      await user.click(addButton())

      expect(screen.getAllByRole('button', { name: /^remove/i })).toHaveLength(3)
    })

    it('removes the chosen input and keeps the other values in place', async () => {
      const { user } = setup()
      await user.click(addButton())
      await user.type(input('Number 1'), '1')
      await user.type(input('Number 2'), '2')
      await user.type(input('Number 3'), '3')

      await user.click(screen.getByRole('button', { name: 'Remove Number 2' }))

      // Stable keys: "3" moves up to position 2 instead of being lost or duplicated.
      expect(allInputs().map((el) => (el as HTMLInputElement).value)).toEqual(['1', '3'])
      expect(screen.queryByRole('button', { name: /^remove/i })).not.toBeInTheDocument()
    })

    it('shows a field error under the exact input that is wrong', async () => {
      const { client, user } = setup()
      await user.click(addButton())
      await user.type(input('Number 1'), '1')
      await user.type(input('Number 2'), '2')
      await user.type(input('Number 3'), 'x')
      await user.click(calculateButton())

      expect(client.calculate).not.toHaveBeenCalled()
      expect(input('Number 1')).toHaveAttribute('aria-invalid', 'false')
      expect(input('Number 2')).toHaveAttribute('aria-invalid', 'false')
      expect(input('Number 3')).toHaveAccessibleDescription(MESSAGES.notANumber)
    })

    it('hides "Add number" once the maximum is reached', () => {
      setup()
      // fireEvent is synchronous: 98 userEvent clicks (which simulate the full
      // pointer sequence each time) would be slow, and an async loop that
      // outlives a timed-out test would keep clicking in the next test's DOM.
      for (let i = 2; i < MAX_OPERANDS; i++) fireEvent.click(addButton())

      expect(allInputs()).toHaveLength(MAX_OPERANDS)
      expect(screen.queryByRole('button', { name: '+ Add number' })).not.toBeInTheDocument()
    })
  })

  describe('switching operation', () => {
    it.each([
      ['Power', ['Base', 'Exponent']],
      ['Percentage', ['Percent (%)', 'Of number']],
      ['Square root', ['Number']],
      ['Divide', ['Number 1', 'Number 2']],
    ])('shows the right inputs for %s', async (operation, labels) => {
      const { user } = setup()
      await user.click(screen.getByRole('radio', { name: operation }))
      expect(allInputs()).toHaveLength(labels.length)
      for (const label of labels) expect(input(label)).toBeInTheDocument()
    })

    it('offers "Add number" only for operations that accept more inputs', async () => {
      const { user } = setup()
      expect(addButton()).toBeInTheDocument()
      await user.click(screen.getByRole('radio', { name: 'Power' }))
      expect(screen.queryByRole('button', { name: '+ Add number' })).not.toBeInTheDocument()
    })

    it('keeps the typed values that still fit and drops the rest', async () => {
      const { user } = setup()
      await user.click(addButton())
      await user.type(input('Number 1'), '9')
      await user.type(input('Number 2'), '8')
      await user.type(input('Number 3'), '7')

      await user.click(screen.getByRole('radio', { name: 'Power' }))
      expect(input('Base')).toHaveValue('9')
      expect(input('Exponent')).toHaveValue('8')

      await user.click(screen.getByRole('radio', { name: 'Square root' }))
      expect(allInputs()).toHaveLength(1)
      expect(input('Number')).toHaveValue('9')

      await user.click(screen.getByRole('radio', { name: 'Add' }))
      expect(input('Number 1')).toHaveValue('9')
      expect(input('Number 2')).toHaveValue('') // added back empty to reach the minimum
    })

    it('clears the previous result', async () => {
      const { user } = setup(() => Promise.resolve(5))
      await user.type(input('Number 1'), '2')
      await user.type(input('Number 2'), '3')
      await user.click(calculateButton())
      expect(await screen.findByRole('status')).toHaveTextContent('5')

      await user.click(screen.getByRole('radio', { name: 'Multiply' }))

      expect(screen.queryByRole('status')).not.toBeInTheDocument()
      expect(screen.getByText(/enter the numbers/i)).toBeInTheDocument()
    })
  })

  it('submits when the user presses Enter', async () => {
    const { client, user } = setup(() => Promise.resolve(42))

    await user.type(input('Number 1'), '6')
    await user.type(input('Number 2'), '7{Enter}')

    expect(client.calculate).toHaveBeenCalledOnce()
    expect(await screen.findByRole('status')).toHaveTextContent('42')
  })

  it('formats floating-point noise away', async () => {
    const { user } = setup(() => Promise.resolve(0.1 + 0.2))

    await user.type(input('Number 1'), '0.1')
    await user.type(input('Number 2'), '0.2')
    await user.click(calculateButton())

    expect(await screen.findByRole('status')).toHaveTextContent(/=\s*0\.3$/)
  })

  it('shows a loading state and disables the form while the request is in flight', async () => {
    const pending = deferred<number>()
    const { user } = setup(() => pending.promise)

    await user.type(input('Number 1'), '1')
    await user.type(input('Number 2'), '2')
    await user.click(calculateButton())

    expect(calculateButton()).toHaveTextContent('Calculating…')
    expect(calculateButton()).toBeDisabled()
    expect(input('Number 1')).toBeDisabled()
    expect(addButton()).toBeDisabled()
    expect(screen.getByRole('radio', { name: 'Divide' })).toBeDisabled()
    expect(screen.getByRole('status')).toHaveTextContent(/waiting for the server/i)
    expect(calculateButton().closest('form')).toHaveAttribute('aria-busy', 'true')

    pending.resolve(3)

    expect(await screen.findByText('3')).toBeInTheDocument()
    expect(calculateButton()).toHaveTextContent('Calculate')
    expect(calculateButton()).toBeEnabled()
    expect(input('Number 1')).toBeEnabled()
    expect(calculateButton().closest('form')).toHaveAttribute('aria-busy', 'false')
  })

  it('shows field errors and does not call the API when input is invalid', async () => {
    const { client, user } = setup()

    await user.type(input('Number 2'), 'abc')
    await user.click(calculateButton())

    expect(client.calculate).not.toHaveBeenCalled()
    expect(input('Number 1')).toHaveAttribute('aria-invalid', 'true')
    expect(input('Number 1')).toHaveAccessibleDescription(MESSAGES.required)
    expect(input('Number 2')).toHaveAttribute('aria-invalid', 'true')
    expect(input('Number 2')).toHaveAccessibleDescription(MESSAGES.notANumber)
  })

  it('clears a field error as soon as the user edits that field', async () => {
    const { user } = setup()

    await user.click(calculateButton())
    expect(screen.getAllByText(MESSAGES.required)).toHaveLength(2)

    await user.type(input('Number 1'), '1')

    expect(screen.getAllByText(MESSAGES.required)).toHaveLength(1)
    expect(input('Number 1')).toHaveAttribute('aria-invalid', 'false')
  })

  it('blocks division by zero on the client with a clear message', async () => {
    const { client, user } = setup()

    await user.click(screen.getByRole('radio', { name: 'Divide' }))
    await user.type(input('Number 1'), '1')
    await user.type(input('Number 2'), '0')
    await user.click(calculateButton())

    expect(client.calculate).not.toHaveBeenCalled()
    expect(input('Number 2')).toHaveAccessibleDescription(MESSAGES.divisionByZero)
  })

  it('sends a single number for square root', async () => {
    const { client, user } = setup(() => Promise.resolve(4))

    await user.click(screen.getByRole('radio', { name: 'Square root' }))
    await user.type(input('Number'), '16')
    await user.click(calculateButton())

    expect(client.calculate).toHaveBeenCalledExactlyOnceWith('sqrt', [16])
    expect(await screen.findByRole('status')).toHaveTextContent('√16 =')
  })

  it('shows the message from an API error', async () => {
    const { user } = setup(() =>
      Promise.reject(new ApiError('result is not a finite number', 'NON_FINITE_RESULT', 422)),
    )

    await user.click(screen.getByRole('radio', { name: 'Power' }))
    await user.type(input('Base'), '10')
    await user.type(input('Exponent'), '400')
    await user.click(calculateButton())

    expect(await screen.findByRole('alert')).toHaveTextContent('result is not a finite number')
    expect(calculateButton()).toBeEnabled() // the user can try again
  })

  it('shows a generic message for unexpected (non-API) errors', async () => {
    const { user } = setup(() => Promise.reject(new Error('boom')))

    await user.type(input('Number 1'), '1')
    await user.type(input('Number 2'), '2')
    await user.click(calculateButton())

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent(/something went wrong/i)
    expect(alert).not.toHaveTextContent('boom')
  })
})
