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

/** Runs calculate and returns the ApiError it throws (fails the test otherwise). */
async function catchApiError(promise: Promise<unknown>): Promise<ApiError> {
  try {
    await promise
  } catch (error) {
    expect(error).toBeInstanceOf(ApiError)
    return error as ApiError
  }
  throw new Error('expected calculate() to throw')
}

describe('createCalculatorClient', () => {
  it('POSTs JSON to /api/v1/{operation} and returns the result', async () => {
    const fetchFn = mockFetch(() => Promise.resolve(jsonResponse(200, { operation: 'add', result: 9 })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    await expect(client.calculate('add', [2, 3, 4])).resolves.toBe(9)

    expect(fetchFn).toHaveBeenCalledOnce()
    expect(fetchFn).toHaveBeenCalledWith(`${BASE_URL}/api/v1/add`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ operands: [2, 3, 4] }),
    })
  })

  it('sends a single-element list for a unary operation', async () => {
    const fetchFn = mockFetch(() => Promise.resolve(jsonResponse(200, { operation: 'sqrt', result: 4 })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    await client.calculate('sqrt', [16])

    const init = fetchFn.mock.calls[0]?.[1]
    expect(init?.body).toBe('{"operands":[16]}')
  })

  it.each([
    [422, 'DIVISION_BY_ZERO', 'division by zero is not allowed'],
    [400, 'INVALID_OPERAND_COUNT', 'operation "add" takes between 2 and 100 operands, got 1'],
    [404, 'UNKNOWN_OPERATION', 'unknown operation: "modulo"'],
    [500, 'INTERNAL_ERROR', 'internal server error'],
  ])('turns an HTTP %d API error into an ApiError with code %s', async (status, code, message) => {
    const fetchFn = mockFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message } })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.calculate('divide', [1, 0]))
    expect(error).toMatchObject({ name: 'ApiError', status, code, message })
  })

  it('reports a network failure (server down, CORS blocked) as NETWORK_ERROR', async () => {
    const fetchFn = mockFetch(() => Promise.reject(new TypeError('Failed to fetch')))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.calculate('add', [1, 2]))
    expect(error.code).toBe(NETWORK_ERROR)
    expect(error.status).toBe(0)
    expect(error.message).toMatch(/could not reach/i)
  })

  it('handles an error response whose body is not JSON (e.g. a proxy page)', async () => {
    const fetchFn = mockFetch(() => Promise.resolve(new Response('<html>Bad Gateway</html>', { status: 502 })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.calculate('add', [1, 2]))
    expect(error).toMatchObject({ code: UNEXPECTED_RESPONSE, status: 502 })
    expect(error.message).toContain('HTTP 502')
  })

  it('handles an error response with JSON of the wrong shape', async () => {
    const fetchFn = mockFetch(() => Promise.resolve(jsonResponse(400, { message: 'no error envelope' })))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.calculate('add', [1, 2]))
    expect(error).toMatchObject({ code: UNEXPECTED_RESPONSE, status: 400 })
  })

  it.each([
    ['a non-JSON body', new Response('ok', { status: 200 })],
    ['a missing result', jsonResponse(200, { operation: 'add' })],
    ['a string result', jsonResponse(200, { operation: 'add', result: '5' })],
    ['a null body', jsonResponse(200, null)],
  ])('rejects a 200 response with %s', async (_name, response) => {
    const fetchFn = mockFetch(() => Promise.resolve(response))
    const client = createCalculatorClient(BASE_URL, fetchFn)

    const error = await catchApiError(client.calculate('add', [1, 2]))
    expect(error).toMatchObject({ code: UNEXPECTED_RESPONSE, status: 200 })
  })
})
