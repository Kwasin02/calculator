import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App.tsx'
import './index.css'

const rootElement = document.getElementById('root')
if (rootElement === null) {
  throw new Error('Root element #root not found in index.html')
}

// StrictMode runs extra development-only checks (e.g. double-invokes renders)
// to surface side effects; it has no effect on the production build.
createRoot(rootElement).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
