import type { Operation } from '../operations'

/** Body sent to POST /api/v1/{operation}. */
export interface CalculationRequest {
  operands: readonly number[]
}

/** 200 response from the backend. */
export interface CalculationResponse {
  operation: Operation
  result: number
}

/** Shape of every error response from the backend. */
export interface ApiErrorResponse {
  error: {
    code: string
    message: string
  }
}

/** What the UI depends on. Components receive this, never `fetch` directly. */
export interface CalculatorClient {
  calculate(operation: Operation, operands: readonly number[]): Promise<number>
}
