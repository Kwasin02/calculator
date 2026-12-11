import { createCalculatorClient } from './api/client'
import { Calculator } from './components/Calculator'
import { API_BASE_URL } from './config'

// Created once at module load: the client is stateless, so one instance is enough.
const client = createCalculatorClient(API_BASE_URL)

export default function App() {
  return (
    <main className="app">
      <h1>Calculator</h1>
      <Calculator client={client} />
    </main>
  )
}
