// Adds DOM matchers such as toBeInTheDocument() and toHaveAttribute() to expect.
import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

// Unmount rendered components after each test so tests never share DOM state.
// (Testing Library does this automatically only when Vitest globals are enabled.)
afterEach(() => {
  cleanup()
})
