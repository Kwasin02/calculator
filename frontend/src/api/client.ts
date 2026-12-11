import type { Operation } from '../operations'
import type { ApiErrorResponse, CalculationRequest, CalculationResponse, CalculatorClient } from './types'

/** Error codes produced by the client itself (the backend's codes are passed through). */
export const NETWORK_ERROR = 'NETWORK_ERROR'
export const UNEXPECTED_RESPONSE = 'UNEXPECTED_RESPONSE'

/**
 * Every failure of `calculate` is an ApiError, so callers handle one type.
 * `status` is the HTTP status, or 0 when the server could not be reached.
 */
export class ApiError extends Error {
  readonly code: string
  readonly status: number

  constructor(message: string, code: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}

/**
 * Creates the HTTP client. `fetchFn` is injectable so tests can pass a mock
 * instead of patching the global `fetch`.
 */
export function createCalculatorClient(baseUrl: string, fetchFn: typeof fetch = fetch): CalculatorClient {
  return {
    async calculate(operation: Operation, operands: readonly number[]): Promise<number> {
      const request: CalculationRequest = { operands }
      let response: Response
      try {
        response = await fetchFn(`${baseUrl}/api/v1/${operation}`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(request),
        })
      } catch {
        // fetch only rejects on network failures (server down, DNS, CORS blocked).
        throw new ApiError('Could not reach the calculator service. Is the backend running?', NETWORK_ERROR, 0)
      }

      // Parse as `unknown`: the server's JSON is untrusted until a type guard checks it.
      const body: unknown = await response.json().catch(() => null)

      if (!response.ok) {
        if (isApiErrorResponse(body)) {
          throw new ApiError(body.error.message, body.error.code, response.status)
        }
        throw new ApiError(
          `Unexpected response from the server (HTTP ${String(response.status)}).`,
          UNEXPECTED_RESPONSE,
          response.status,
        )
      }

      if (!isCalculationResponse(body)) {
        throw new ApiError('Unexpected response from the server.', UNEXPECTED_RESPONSE, response.status)
      }
      return body.result
    },
  }
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function isCalculationResponse(value: unknown): value is CalculationResponse {
  return isObject(value) && typeof value.result === 'number' && Number.isFinite(value.result)
}

function isApiErrorResponse(value: unknown): value is ApiErrorResponse {
  return (
    isObject(value) &&
    isObject(value.error) &&
    typeof value.error.code === 'string' &&
    typeof value.error.message === 'string'
  )
}
