import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../api/client'
import type { CalculatorClient } from '../api/types'
import { MESSAGES } from '../validation/validate'
import { Calculator } from './Calculator'
import { KEYS } from './keys'

// These tests use the component like a user does: find elements by their
// accessible role and label (as a screen reader would), type, click, and
// assert on what is visible. They never reach into component state.

function setup(evaluate: CalculatorClient['evaluate'] = vi.fn(() => Promise.resolve(0))) {
  const client = { evaluate: vi.fn(evaluate) }
  const user = userEvent.setup()
  render(<Calculator client={client} />)
  return { client, user }
}

/** A promise we resolve from the test, to observe the loading state. */
function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

const input = () => screen.getByRole('textbox', { name: 'Expression' })
// Matches both "Calculate" and "Calculating…" (the label while loading).
const calculateButton = () => screen.getByRole('button', { name: /^calculat/i })
const key = (name: string) => screen.getByRole('button', { name })

describe('Calculator', () => {
  it('starts with an empty expression, a keypad and an idle message', () => {
    setup()
    expect(input()).toHaveValue('')
    expect(screen.getByRole('group', { name: 'Keypad' })).toBeInTheDocument()
    expect(screen.getByText(/type an expression/i)).toBeInTheDocument()
  })

  it('explains the order of operations next to the input', () => {
    setup()
    expect(input()).toHaveAccessibleDescription(/× and ÷ are done before \+ and −/)
  })

  it('evaluates a typed expression and shows it with the result', async () => {
    const { client, user } = setup(() => Promise.resolve(14))

    await user.type(input(), '2 + 3 * 4')
    await user.click(calculateButton())

    expect(client.evaluate).toHaveBeenCalledExactlyOnceWith('2 + 3 * 4')
    const status = await screen.findByRole('status')
    expect(status).toHaveTextContent('2 + 3 * 4 =')
    expect(status).toHaveTextContent('14')
  })

  it('submits with the Enter key', async () => {
    const { client, user } = setup(() => Promise.resolve(2))
    await user.type(input(), '1+1{Enter}')
    expect(client.evaluate).toHaveBeenCalledExactlyOnceWith('1+1')
  })

  it('sends the trimmed expression', async () => {
    const { client, user } = setup()
    await user.type(input(), '  7  ')
    await user.click(calculateButton())
    expect(client.evaluate).toHaveBeenCalledWith('7')
  })

  it('rounds floating-point noise for display', async () => {
    const { user } = setup(() => Promise.resolve(0.1 + 0.2))
    await user.type(input(), '0.1+0.2')
    await user.click(calculateButton())
    expect(await screen.findByRole('status')).toHaveTextContent('0.3')
  })

  describe('keypad', () => {
    it('has every digit, operator, Clear and Backspace', () => {
      setup()
      const keypad = screen.getByRole('group', { name: 'Keypad' })
      // + 2 for Clear and Backspace.
      expect(keypad.querySelectorAll('button')).toHaveLength(KEYS.length + 2)
      for (const name of ['Divide', 'Multiply', 'Minus', 'Plus', 'Power', 'Square root', 'Percent']) {
        expect(key(name)).toBeInTheDocument()
      }
    })

    it('builds an expression from button clicks', async () => {
      const { client, user } = setup(() => Promise.resolve(14))

      for (const name of ['2', 'Plus', '3', 'Multiply', '4']) {
        await user.click(key(name))
      }
      expect(input()).toHaveValue('2+3×4')

      await user.click(calculateButton())
      expect(client.evaluate).toHaveBeenCalledWith('2+3×4')
    })

    it('inserts every key symbol the backend understands', async () => {
      const { user } = setup()
      for (const name of ['Open parenthesis', '1', 'Close parenthesis', 'Power', '2', 'Divide', 'Square root', '9']) {
        await user.click(key(name))
      }
      await user.click(key('Close parenthesis'))
      for (const name of ['Minus', '5', '0', 'Percent', 'Decimal point', '5']) {
        await user.click(key(name))
      }
      expect(input()).toHaveValue('(1)^2÷√(9)−50%.5')
    })

    it('inserts at the caret, not only at the end', async () => {
      const { user } = setup()
      await user.type(input(), '12')
      // Move the caret between 1 and 2, then use the keypad.
      await user.keyboard('{ArrowLeft}')
      await user.click(key('Plus'))
      expect(input()).toHaveValue('1+2')

      await user.click(key('5'))
      expect(input()).toHaveValue('1+52')
    })

    it('replaces selected text', async () => {
      const { user } = setup()
      await user.type(input(), '1234')
      // Drag-select "23" with the mouse, as a user would.
      await user.pointer([
        { target: input(), offset: 1, keys: '[MouseLeft>]' },
        { offset: 3 },
        { keys: '[/MouseLeft]' },
      ])
      await user.click(key('Plus'))
      expect(input()).toHaveValue('1+4')
    })

    it('deletes the last character with Backspace', async () => {
      const { user } = setup()
      await user.type(input(), '123')
      await user.click(key('Delete last character'))
      expect(input()).toHaveValue('12')
    })

    it('Clear empties the expression and the result', async () => {
      const { user } = setup(() => Promise.resolve(3))
      await user.type(input(), '1+2{Enter}')
      expect(await screen.findByRole('status')).toHaveTextContent('3')

      await user.click(key('Clear'))
      expect(input()).toHaveValue('')
      expect(screen.queryByRole('status')).not.toBeInTheDocument()
      expect(screen.getByText(/type an expression/i)).toBeInTheDocument()
    })
  })

  describe('validation', () => {
    it.each([
      ['empty', '', MESSAGES.required],
      ['a letter', '2 + x', MESSAGES.invalidCharacter('x')],
      ['an unclosed parenthesis', '(1 + 2', MESSAGES.missingClose],
    ])('shows an error for %s and does not call the API', async (_name, text, message) => {
      const { client, user } = setup()
      if (text !== '') await user.type(input(), text)
      await user.click(calculateButton())

      expect(input()).toHaveAttribute('aria-invalid', 'true')
      expect(input()).toHaveAttribute('aria-describedby', 'expression-hint expression-error')
      expect(screen.getByText(message)).toHaveAttribute('id', 'expression-error')
      expect(client.evaluate).not.toHaveBeenCalled()
    })

    it('clears the error when the expression is edited', async () => {
      const { user } = setup()
      await user.click(calculateButton())
      expect(screen.getByText(MESSAGES.required)).toBeInTheDocument()

      await user.type(input(), '1')
      expect(screen.queryByText(MESSAGES.required)).not.toBeInTheDocument()
      expect(input()).toHaveAttribute('aria-invalid', 'false')
    })

    it('clears the error when the keypad edits the expression', async () => {
      const { user } = setup()
      await user.click(calculateButton())
      await user.click(key('7'))
      expect(screen.queryByText(MESSAGES.required)).not.toBeInTheDocument()
    })

    it('removes a previous result when validation fails', async () => {
      const { user } = setup(() => Promise.resolve(2))
      await user.type(input(), '1+1{Enter}')
      expect(await screen.findByRole('status')).toBeInTheDocument()

      await user.clear(input())
      await user.click(calculateButton())
      expect(screen.queryByRole('status')).not.toBeInTheDocument()
    })
  })

  describe('API states', () => {
    it('shows a loading state and locks the form while waiting', async () => {
      const pending = deferred<number>()
      const { user } = setup(() => pending.promise)

      await user.type(input(), '6/2')
      await user.click(calculateButton())

      expect(calculateButton()).toHaveTextContent('Calculating…')
      expect(screen.getByRole('status')).toHaveTextContent(/waiting for the server/i)
      expect(input()).toBeDisabled()
      expect(key('Clear')).toBeDisabled()
      expect(document.querySelector('form')).toHaveAttribute('aria-busy', 'true')

      pending.resolve(3)
      expect(await screen.findByText('3')).toBeInTheDocument()
      expect(input()).toBeEnabled()
      expect(document.querySelector('form')).toHaveAttribute('aria-busy', 'false')
    })

    it('shows the API error message, e.g. a syntax error with its position', async () => {
      const message = 'invalid expression: expected a number before "*" at position 5'
      const { user } = setup(() => Promise.reject(new ApiError(message, 'INVALID_EXPRESSION', 400)))

      await user.type(input(), '2 + * 3{Enter}')

      expect(await screen.findByRole('alert')).toHaveTextContent(message)
    })

    it('shows a math error from the API', async () => {
      const message = 'division by zero is not allowed (at position 3)'
      const { user } = setup(() => Promise.reject(new ApiError(message, 'DIVISION_BY_ZERO', 422)))
      await user.type(input(), '1 / 0{Enter}')
      expect(await screen.findByRole('alert')).toHaveTextContent(message)
    })

    it('shows a generic message for an unexpected error', async () => {
      const { user } = setup(() => Promise.reject(new Error('boom')))
      await user.type(input(), '1{Enter}')
      expect(await screen.findByRole('alert')).toHaveTextContent('Something went wrong. Please try again.')
    })

    it('keeps the expression after an error so it can be fixed', async () => {
      const { user } = setup(() => Promise.reject(new ApiError('bad', 'INVALID_EXPRESSION', 400)))
      await user.type(input(), '2 3{Enter}')
      await screen.findByRole('alert')
      expect(input()).toHaveValue('2 3')
    })
  })
})
