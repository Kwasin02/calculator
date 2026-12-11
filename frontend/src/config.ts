export const DEFAULT_API_BASE_URL = 'http://localhost:8080'

/**
 * Normalizes the configured API base URL: falls back to the default when it is
 * empty and strips trailing slashes so `${base}/api/v1/add` never has `//`.
 */
export function resolveApiBaseUrl(raw: string | undefined): string {
  const value = raw?.trim()
  return (value === undefined || value === '' ? DEFAULT_API_BASE_URL : value).replace(/\/+$/, '')
}

/**
 * Vite replaces `import.meta.env.VITE_*` at BUILD time with the value from the
 * environment or a `.env` file. Only variables prefixed with VITE_ are exposed
 * to browser code, so secrets without the prefix cannot leak into the bundle.
 */
export const API_BASE_URL = resolveApiBaseUrl(import.meta.env.VITE_API_BASE_URL)
