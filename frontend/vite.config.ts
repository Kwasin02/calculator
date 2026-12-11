import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// One config for both Vite (dev/build) and Vitest, so tests compile code
// exactly the way the app does.
export default defineConfig({
  plugins: [react()],
  test: {
    environment: 'jsdom', // a simulated browser DOM in Node
    setupFiles: ['./src/test/setup.ts'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html'],
      include: ['src/**/*.{ts,tsx}'],
      exclude: [
        'src/**/*.test.{ts,tsx}',
        'src/test/**',
        'src/main.tsx', // only mounts <App /> into the DOM
        'src/**/*.d.ts',
        'src/api/types.ts', // type declarations only, no runtime code
      ],
      // Fail `npm run coverage` if coverage drops below these levels.
      thresholds: {
        lines: 90,
        functions: 90,
        branches: 90,
        statements: 90,
      },
    },
  },
})
