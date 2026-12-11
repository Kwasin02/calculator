import { describe, expect, it, vi } from 'vitest'
import { ApiError, createCalculatorClient, NETWORK_ERROR, UNEXPECTED_RESPONSE } from './client'

const BASE_URL = 'http://api.test'

/** Builds a real Response with a JSON body, as fetch would return it. */
function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

/** A typed mock of fetch, injected into the client instead of the real one. */
function mockFetch(implementation: () => Promise<Response>) {
  return vi.fn<typeof fetch>(implementation)
}

/** Runs evaluate and returns the ApiError it throws (fails the test otherwise). */
async function catchApiError(promise: Promise<unknown>): Promise<ApiError> {
  try {
    await promise
  } catch (error) {
    expect(error).toBeInstanceOf(ApiError)
    return error as ApiError
  }
  throw new Error('expected evaluate() to throw')
}

describe('createCalculatorClient', () => {
  it('POSTs the expression as JSON to /api/v1/evaluate and returns the result', async () => {
    const fetchFn = mockFetch(() => Promise.resolve(jsonResponse(200, { expression: '2 + 3 × 4', result: 14 })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    await expect(client.evaluate('2 + 3 × 4')).resolves.toBe(14)

    expect(fetchFn).toHaveBeenCalledOnce()
    expect(fetchFn).toHaveBeenCalledWith(`${BASE_URL}/api/v1/evaluate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ expression: '2 + 3 × 4' }),
    })
  })

  it.each([
    [422, 'DIVISION_BY_ZERO', 'division by zero is not allowed'],
    [400, 'INVALID_EXPRESSION', 'invalid expression: expected a number before "*" at position 5'],
    [404, 'NOT_FOUND', 'resource not found'],
    [500, 'INTERNAL_ERROR', 'internal server error'],
  ])('turns an HTTP %d API error into an ApiError with code %s', async (status, code, message) => {
    const fetchFn = mockFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message } })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.evaluate('1 / 0'))
    expect(error).toMatchObject({ name: 'ApiError', status, code, message })
  })

  it('reports a network failure (server down, CORS blocked) as NETWORK_ERROR', async () => {
    const fetchFn = mockFetch(() => Promise.reject(new TypeError('Failed to fetch')))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.evaluate('1 + 2'))
    expect(error.code).toBe(NETWORK_ERROR)
    expect(error.status).toBe(0)
    expect(error.message).toMatch(/could not reach/i)
  })

  it('handles an error response whose body is not JSON (e.g. a proxy page)', async () => {
    const fetchFn = mockFetch(() => Promise.resolve(new Response('<html>Bad Gateway</html>', { status: 502 })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.evaluate('1 + 2'))
    expect(error).toMatchObject({ code: UNEXPECTED_RESPONSE, status: 502 })
    expect(error.message).toContain('HTTP 502')
  })

  it('handles an error response with JSON of the wrong shape', async () => {
    const fetchFn = mockFetch(() => Promise.resolve(jsonResponse(400, { message: 'no error envelope' })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.evaluate('1 + 2'))
    expect(error).toMatchObject({ code: UNEXPECTED_RESPONSE, status: 400 })
  })

  it.each([
    ['a non-JSON body', new Response('ok', { status: 200 })],
    ['a missing result', jsonResponse(200, { expression: '1 + 2' })],
    ['a string result', jsonResponse(200, { expression: '1 + 2', result: '3' })],
    ['a null body', jsonResponse(200, null)],
  ])('rejects a 200 response with %s', async (_name, response) => {
    const fetchFn = mockFetch(() => Promise.resolve(response))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.evaluate('1 + 2'))
    expect(error).toMatchObject({ code: UNEXPECTED_RESPONSE, status: 200 })
  })
})
