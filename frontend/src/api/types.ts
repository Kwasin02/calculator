/** Body sent to POST /api/v1/evaluate. */
export interface EvaluateRequest {
  expression: string
}

/** 200 response from the backend. */
export interface EvaluateResponse {
  expression: string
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
  evaluate(expression: string): Promise<number>
}
