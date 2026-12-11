# Calculator

A full-stack calculator: a **React + TypeScript** frontend that calls a **Go** REST
microservice to perform basic and advanced arithmetic.

- **Expressions:** type a whole calculation such as `2 + 3 × (4 − 1)^2` and get the
  result, with the usual order of operations: parentheses, then `^`, then `×` `÷`, then `+` `−`.
- **Operations:** addition, subtraction, multiplication, division, exponentiation,
  percentage and square root, usable together in one expression. The single-operation
  endpoints (2 to 100 numbers) remain available in the API.
- **Backend:** Go standard library only (`net/http`, `encoding/json`, `testing`).
- **Frontend:** React 19, TypeScript (strict), Vite, Vitest + React Testing Library.
- **Deployment:** one multi-stage Dockerfile per service and a `docker-compose.yml`.

The project favours correctness, clarity, maintainability and testability over extra features.

---

## Contents

1. [Project structure](#project-structure)
2. [Prerequisites](#prerequisites)
3. [Setup](#setup)
4. [Running the backend](#running-the-backend)
5. [Running the frontend](#running-the-frontend)
6. [Running with Docker](#running-with-docker)
7. [Tests and coverage](#tests-and-coverage)
8. [API reference](#api-reference)
9. [Design decisions](#design-decisions)
10. [Assumptions](#assumptions)
11. [Possible future improvements](#possible-future-improvements)

---

## Project structure

```
.
├── backend/
│   ├── cmd/server/            # main: config from env, HTTP server, graceful shutdown
│   ├── internal/calculator/   # pure math + typed errors (no HTTP, no I/O)
│   ├── internal/expression/   # tokenizer + recursive-descent parser, uses calculator
│   ├── internal/httpapi/      # routes, thin handlers, JSON decoding, error mapping, CORS
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── src/api/               # HTTP client (fetch), response types
│   ├── src/validation/        # pure input validation
│   ├── src/components/        # Calculator, Keypad, ResultDisplay, keypad editing helpers
│   ├── src/config.ts          # API base URL from VITE_API_BASE_URL
│   ├── Dockerfile, nginx.conf
│   └── package.json
├── docker-compose.yml
├── README.md
└── PROMPTS.md                 # prompts used to build the project
```

## Prerequisites

| Tool | Version used | Needed for |
|---|---|---|
| [Go](https://go.dev/dl/) | 1.27.4 (any **1.22+** works) | backend |
| [Node.js](https://nodejs.org/) + npm | Node 24.11, npm 11.6 | frontend |
| [Docker Desktop](https://www.docker.com/products/docker-desktop/) | Docker 29.10, Compose v5.8 | optional: running with Docker |

Go 1.22+ is required because the router uses method and wildcard patterns
(`POST /api/v1/{operation}`), which `net/http` supports since 1.22.

## Setup

```sh
git clone <repository-url> calculator
cd calculator

# Frontend dependencies (the backend has none)
cd frontend
npm install
```

Optional: to point the frontend at another API, copy `frontend/.env.example` to
`frontend/.env.local` and edit `VITE_API_BASE_URL`.

## Running the backend

```sh
cd backend
go run ./cmd/server
```

Expected output:

```
time=... level=INFO msg="server listening" addr=:8080 allowed_origin=http://localhost:5173
```

| Environment variable | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | Port to listen on |
| `CORS_ALLOWED_ORIGIN` | `http://localhost:5173` | Browser origin allowed to call the API |

Stop with `Ctrl+C`; the server finishes in-flight requests before exiting.

## Running the frontend

With the backend running, in a second terminal:

```sh
cd frontend
npm run dev
```

Open <http://localhost:5173>.

| Environment variable | Default | Meaning |
|---|---|---|
| `VITE_API_BASE_URL` | `http://localhost:8080` | Base URL of the backend, as seen by the browser |

Vite reads `VITE_*` variables at **build time** (and when `npm run dev` starts), so
restart the dev server or rebuild after changing it.

Other scripts: `npm run build` (type-check + production build), `npm run preview`
(serve the build), `npm run typecheck`, `npm run lint`.

## Running with Docker

Start Docker Desktop, then from the repository root:

```sh
docker compose up --build -d
```

| Service | URL |
|---|---|
| Frontend (nginx) | <http://localhost:3000> |
| Backend (Go) | <http://localhost:8080> |

```sh
docker compose ps      # both services "Up"
docker compose logs -f # follow logs
docker compose down    # stop and remove containers and network
```

The browser loads the UI from port 3000 and calls the API on port 8080 directly, so
compose builds the frontend with `VITE_API_BASE_URL=http://localhost:8080` (a build
argument) and starts the backend with `CORS_ALLOWED_ORIGIN=http://localhost:3000`.

| Image | Base | Size |
|---|---|---|
| `calculator-backend` | `gcr.io/distroless/static-debian12:nonroot` | ~16 MB |
| `calculator-frontend` | `nginxinc/nginx-unprivileged:1.29-alpine` | ~82 MB |

Both images use multi-stage builds and run as a non-root user.

## Tests and coverage

### Backend

```sh
cd backend
gofmt -l .                 # prints nothing when everything is formatted
go vet ./...               # prints nothing when there are no issues
go test ./... -cover
```

Per-line HTML report:

```sh
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

> In PowerShell, quote arguments that contain `=`: `"-coverprofile=coverage.out"`,
> `"-html=coverage.out"`.

### Frontend

```sh
cd frontend
npm test              # run once
npm run test:watch    # re-run on change
npm run coverage      # with coverage; fails below 90% on any metric
npm run typecheck
npm run lint
```

The HTML report is written to `frontend/coverage/index.html`.

### Coverage summary

| Layer | Package / scope | Tests | Coverage |
|---|---|---|---|
| Backend | `internal/calculator` | table-driven unit tests | **100%** statements |
| Backend | `internal/expression` | table-driven parser tests | **98.9%** statements |
| Backend | `internal/httpapi` | `httptest` handler tests | **97.3%** statements |
| Backend | `cmd/server` | config + start/shutdown tests | 69.2% statements |
| Backend | **total** | 305 tests and subtests | **96.6%** statements |
| Frontend | `src/` (excluding `main.tsx` and type-only files) | 89 tests in 7 files | **100%** statements, functions and lines; 95.2% branches |

### Coverage reports

Generated reports are committed in [`docs/coverage/`](docs/coverage/), so they can be
read without running anything:

| File | Contents |
|---|---|
| [`backend.txt`](docs/coverage/backend.txt) | `go test ./... -cover` per package and `go tool cover -func` per function |
| [`backend.html`](docs/coverage/backend.html) | Go per-line report (`go tool cover -html`) |
| [`frontend.txt`](docs/coverage/frontend.txt) | Vitest coverage per file: statements, branches, functions, lines |
| [`frontend/index.html`](docs/coverage/frontend/index.html) | Vitest per-line HTML report |

GitHub shows `.html` files as source code: download the repository (or clone it) and
open them in a browser. To regenerate them, run the commands in this section;
the reports above were produced from the same commit.

Uncovered code is defensive or wiring only: `main()` itself, logging when writing a
response fails, the fallback branch of the JSON error classifier, and in the frontend
the `?? value.length` fallback for an input's `selectionStart`, which is never `null`
on a text input.

## API reference

Base URL: `http://localhost:8080`. All responses are JSON
(`Content-Type: application/json; charset=utf-8`).

### Endpoints

| Method | Path | Body | Operands |
|---|---|---|---|
| `GET` | `/health` | — | — |
| `POST` | `/api/v1/evaluate` | `{"expression": "2 + 3 * 4"}` | any expression, up to 1000 characters |
| `POST` | `/api/v1/add` | `{"operands": [...]}` | 2 to 100 |
| `POST` | `/api/v1/subtract` | `{"operands": [...]}` | 2 to 100, left to right |
| `POST` | `/api/v1/multiply` | `{"operands": [...]}` | 2 to 100 |
| `POST` | `/api/v1/divide` | `{"operands": [...]}` | 2 to 100, left to right |
| `POST` | `/api/v1/power` | `{"operands": [base, exponent]}` | exactly 2 |
| `POST` | `/api/v1/percentage` | `{"operands": [percent, value]}` | exactly 2 (`a`% of `b`) |
| `POST` | `/api/v1/sqrt` | `{"operands": [x]}` | exactly 1 |

The frontend uses `/api/v1/evaluate`. The single-operation endpoints below it are
kept for API clients that already have their numbers in a list.

**Success (200):**

```json
{ "expression": "2 + 3 * 4", "result": 14 }
{ "operation": "subtract", "result": 12 }
```

### Expression syntax

| Syntax | Meaning | Example | Result |
|---|---|---|---|
| `+` `-` (or `−`) | add, subtract; also a sign | `10 - -2` | `12` |
| `*` `/` (or `×` `÷`) | multiply, divide | `2 + 3 * 4` | `14` |
| `^` | power, right-associative | `2 ^ 3 ^ 2` | `512` |
| `%` | percent: `x%` is `x / 100` | `50 * 10%` | `5` |
| `sqrt` (or `√`) | square root of what follows | `sqrt(16) + √9` | `7` |
| `( )` | grouping | `(2 + 3) * 4` | `20` |
| numbers | `42`, `2.75`, `.5`, `1e3` | `1e3 / 8` | `125` |

Precedence, highest first: parentheses → `sqrt` and `%` → `^` → sign → `*` `/` → `+` `-`.
So `-2 ^ 2` is `-(2^2) = -4`, as in mathematics, and `sqrt 16 + 9` is `(sqrt 16) + 9 = 13`.

**Error (every error has this shape):**

```json
{ "error": { "code": "DIVISION_BY_ZERO", "message": "division by zero is not allowed: operands[2] is zero" } }
```

### Error codes

| HTTP | Code | When |
|---|---|---|
| 400 | `INVALID_JSON` | Malformed JSON, unknown field, wrong body shape, trailing data, empty body, body over 1 MiB |
| 400 | `MISSING_EXPRESSION` | `expression` is missing or `null` |
| 400 | `INVALID_EXPRESSION` | The expression cannot be parsed (the message gives the position), is empty, longer than 1000 characters, or nested more than 100 levels |
| 400 | `MISSING_OPERANDS` | `operands` is missing or `null` |
| 400 | `INVALID_OPERAND` | An element is not a JSON number (`"5"`, `true`, `null`, or outside float64 range like `1e400`) |
| 400 | `INVALID_OPERAND_COUNT` | Too few or too many operands for the operation |
| 404 | `UNKNOWN_OPERATION` | e.g. `POST /api/v1/modulo` (names are case-sensitive) |
| 404 | `NOT_FOUND` | Any other unknown path |
| 405 | `METHOD_NOT_ALLOWED` | Wrong method on a known path; includes an `Allow` header |
| 422 | `DIVISION_BY_ZERO` | A divisor is 0 (including `-0`, or an expression such as `(3 - 3)`) |
| 422 | `NEGATIVE_SQRT` | Square root of a negative number |
| 422 | `NON_FINITE_RESULT` | The result (or an intermediate result) overflows to ±Inf or is NaN |
| 500 | `INTERNAL_ERROR` | Unexpected error; details are logged, never returned |

**400 vs 422:** 400 means the request could not be understood; 422 means it was
understood but the math is undefined.

### curl examples

These use bash quoting. In PowerShell, call `curl.exe` and escape the inner quotes:
`-d '{\"operands\": [2, 3]}'`.

```sh
curl -s http://localhost:8080/health
# {"status":"ok"}

curl -s -X POST http://localhost:8080/api/v1/evaluate \
  -H "Content-Type: application/json" -d '{"expression": "2 + 3 * (4 - 1)^2"}'
# {"expression":"2 + 3 * (4 - 1)^2","result":29}

curl -s -X POST http://localhost:8080/api/v1/evaluate \
  -H "Content-Type: application/json" -d '{"expression": "sqrt(16) + 50 * 10%"}'
# {"expression":"sqrt(16) + 50 * 10%","result":9}

curl -s -X POST http://localhost:8080/api/v1/add \
  -H "Content-Type: application/json" -d '{"operands": [1, 2, 3, 4]}'
# {"operation":"add","result":10}

curl -s -X POST http://localhost:8080/api/v1/subtract \
  -H "Content-Type: application/json" -d '{"operands": [20, 5, 3]}'
# {"operation":"subtract","result":12}

curl -s -X POST http://localhost:8080/api/v1/divide \
  -H "Content-Type: application/json" -d '{"operands": [100, 5, 2]}'
# {"operation":"divide","result":10}

curl -s -X POST http://localhost:8080/api/v1/power \
  -H "Content-Type: application/json" -d '{"operands": [2, 10]}'
# {"operation":"power","result":1024}

curl -s -X POST http://localhost:8080/api/v1/percentage \
  -H "Content-Type: application/json" -d '{"operands": [20, 50]}'
# {"operation":"percentage","result":10}

curl -s -X POST http://localhost:8080/api/v1/sqrt \
  -H "Content-Type: application/json" -d '{"operands": [16]}'
# {"operation":"sqrt","result":4}
```

Errors:

```sh
curl -s -X POST http://localhost:8080/api/v1/evaluate \
  -H "Content-Type: application/json" -d '{"expression": "2 + * 3"}'
# 400 {"error":{"code":"INVALID_EXPRESSION","message":"invalid expression: expected a number before \"*\" at position 5"}}

curl -s -X POST http://localhost:8080/api/v1/evaluate \
  -H "Content-Type: application/json" -d '{"expression": "5 / (3 - 3)"}'
# 422 {"error":{"code":"DIVISION_BY_ZERO","message":"division by zero is not allowed (at position 3)"}}

curl -s -X POST http://localhost:8080/api/v1/divide \
  -H "Content-Type: application/json" -d '{"operands": [8, 2, 0]}'
# 422 {"error":{"code":"DIVISION_BY_ZERO","message":"division by zero is not allowed: operands[2] is zero"}}

curl -s -X POST http://localhost:8080/api/v1/sqrt \
  -H "Content-Type: application/json" -d '{"operands": [-9]}'
# 422 {"error":{"code":"NEGATIVE_SQRT","message":"square root of a negative number is not allowed"}}

curl -s -X POST http://localhost:8080/api/v1/power \
  -H "Content-Type: application/json" -d '{"operands": [10, 400]}'
# 422 {"error":{"code":"NON_FINITE_RESULT","message":"result is not a finite number"}}

curl -s -X POST http://localhost:8080/api/v1/power \
  -H "Content-Type: application/json" -d '{"operands": [2, 3, 4]}'
# 400 {"error":{"code":"INVALID_OPERAND_COUNT","message":"operation \"power\" takes exactly 2 operands, got 3"}}

curl -s -X POST http://localhost:8080/api/v1/add \
  -H "Content-Type: application/json" -d '{"operands": [1, 2, "x"]}'
# 400 {"error":{"code":"INVALID_OPERAND","message":"operands[2] must be a valid number"}}

curl -s -X POST http://localhost:8080/api/v1/add \
  -H "Content-Type: application/json" -d '{}'
# 400 {"error":{"code":"MISSING_OPERANDS","message":"field \"operands\" is required"}}

curl -s -X POST http://localhost:8080/api/v1/modulo \
  -H "Content-Type: application/json" -d '{"operands": [1, 2]}'
# 404 {"error":{"code":"UNKNOWN_OPERATION","message":"unknown operation: \"modulo\""}}

curl -s -i http://localhost:8080/api/v1/add
# 405, Allow: POST, {"error":{"code":"METHOD_NOT_ALLOWED","message":"method not allowed"}}
```

## Design decisions

### Backend

- **Pure calculator package.** `internal/calculator` has no HTTP or I/O, so it is
  unit-tested on its own. Go's `internal/` directory rule stops any code outside
  `backend/` from importing it.
- **Hand-written expression parser.** `internal/expression` has a tokenizer and a
  **recursive-descent parser**: one function per grammar rule (`expression → term →
  unary → power → postfix → primary`), each calling the rule with the next-higher
  precedence. That structure *is* the order of operations, so it is easy to read
  and to defend. It evaluates while parsing, without a syntax tree, and delegates
  every operation to the `calculator` package, so both APIs share the same math and
  typed errors. A `*SyntaxError` carries the character position of the problem.
  Limits on length (1000 characters) and nesting (100 levels) stop hostile input
  from exhausting the stack.
- **Arity as data.** One table maps each operation to how many operands it accepts
  (`Arity{Min, Max}`). Adding an operation means adding its function and one row.
  The operand-count rule lives in the domain, not in the HTTP layer.
- **Variadic functions and a fold.** `Add(operands ...float64)` and its siblings share
  a `fold` helper. It checks the count, applies the step left to right, and checks
  that **every intermediate result** is finite, so overflow is reported where it happens.
- **Typed errors, mapped in one place.** Sentinel errors (`ErrDivisionByZero`,
  `ErrNegativeSqrt`, `ErrNonFiniteResult`, `ErrUnknownOperation`) are matched with
  `errors.Is`. They keep working when wrapped with context such as the operand index.
  `*OperandCountError` is a custom type because callers need its data, and it is
  matched with `errors.As`. `httpapi.toAPIError` is the **only** place that turns
  errors into HTTP status codes and API error codes.
- **Thin handlers.** `calculate` parses the operation, decodes the body, converts the
  operands, calls `calculator.Calculate`, and writes JSON. It does nothing else.
- **Strict decoding.** `DisallowUnknownFields`, a 1 MiB `MaxBytesReader`, and a
  check for trailing data. Each operand is kept as `json.RawMessage` and decoded into
  a `*float64`, so errors name the exact position (`operands[2]`) and `null` is not
  silently read as `0`.
- **Go 1.22 routing.** `POST /api/v1/evaluate` is a literal path, more specific than
  the `{operation}` wildcard, so it always wins. `POST /api/v1/{operation}` plus a method-less pattern for the
  same path turns wrong methods into a **JSON** 405 with an `Allow` header, instead
  of the mux's plain-text default. A catch-all `/` returns a JSON 404.
- **Hand-written CORS** (about 30 lines, no dependency). It allows a single configured
  origin, sends `Vary: Origin`, answers preflight requests with 204, and also adds the
  header to error responses so the browser can show the API's message.
- **Production basics.** Server timeouts (including `ReadHeaderTimeout` against
  slow-header clients), graceful shutdown on `SIGINT`/`SIGTERM`, and structured
  logging with `log/slog`.

### Frontend

- **Three separately testable layers.** `src/api` (HTTP only), `src/validation` (pure
  functions) and `src/components` (UI). `Calculator` **receives the client as a prop**
  (dependency inversion), so tests pass a fake client and the real one is a
  one-line change.
- **State as a discriminated union.** `Outcome` is `idle | loading | success | error`.
  Separate `isLoading`/`error`/`result` flags would allow impossible combinations.
- **Untrusted responses.** Response JSON is typed as `unknown` and checked by type
  guards before use. All failures (network, API error, malformed response) become a
  single `ApiError` type.
- **Expression input plus keypad.** One text input accepts the whole calculation,
  typed or pasted. An on-screen keypad inserts digits and `× ÷ − ^ √ %` at the
  caret, so it works with a mouse or on a phone. The caret position is kept in a
  `useRef` because keypad clicks take focus away from the input and storing it must
  not re-render. The editing logic (`insertText`, `deleteBackward`) is pure
  functions, unit-tested without a DOM.
- **Light client-side validation, one parser.** The browser checks only what gives
  instant feedback: empty input, length, characters that can never be valid, and
  unbalanced parentheses. It deliberately does **not** re-implement the grammar; the
  Go parser is the single source of truth and reports the exact position of any
  other mistake, which the UI shows.
- **Accessibility.** Keypad buttons have accessible names (`Divide`, `Square root`).
  The input is described by a hint about the order of operations and, when present,
  by its error (`aria-invalid`, `aria-describedby`). The result area is `aria-live`, and errors use `role="alert"`.
  A disabled `<fieldset>` locks all controls while a request is in flight, so the
  result always matches the input.
- **Strict tooling.** TypeScript `strict` plus `noUncheckedIndexedAccess`, and ESLint
  with `typescript-eslint` **strictTypeChecked** plus the React Hooks rules.
  TypeScript is pinned to 6.0 because `typescript-eslint` does not support 7.x yet.

### Testing

- **Go:** table-driven tests with named subtests (`t.Run`). HTTP tests drive the real
  router and CORS middleware through `httptest` with no network.
- **Frontend:** Testing Library queries by **role and accessible name**, the way a
  screen reader would, so tests check behaviour rather than implementation and also
  catch accessibility regressions. `fetch` is injected as a mock rather than patched
  globally. A deferred promise makes the loading state observable. Vitest fails
  `npm run coverage` below 90%.

### Docker

- **Multi-stage builds.** Compilers stay in the build stage. The backend runs as a
  static binary (`CGO_ENABLED=0`) on distroless with no shell, and the frontend is
  static files on unprivileged nginx. Both run as non-root.
- **Layer caching.** Dependency manifests are copied and installed before the source
  code, so code-only changes rebuild quickly.
- **nginx caching.** Hashed `/assets/*` files are cached for a year as `immutable`;
  `index.html` is `no-cache`.

## Assumptions

1. **Order of operations** follows standard mathematics, not a pocket calculator's
   left-to-right: `2 + 3 × 4 = 14`. `^` is right-associative (`2^3^2 = 512`), and a
   leading minus binds looser than `^` (`-2^2 = -4`).
2. In an expression, **`x%` means `x / 100`**, so `50 + 10%` is `50.1`, not `55` as on
   some pocket calculators; write `50 * 110%` for that. The `/api/v1/percentage`
   endpoint keeps its meaning, "*a* percent of *b*": `[20, 50]` → `10`.
3. **`sqrt` applies to what directly follows it:** `sqrt 16 + 9 = 13`; write
   `sqrt(16 + 9)` for 5. A negative argument needs parentheses: `sqrt(-4)`.
4. **No implicit multiplication:** `2(3)` and `2 sqrt 9` are syntax errors; write `2 * (3)`.
5. On the single-operation endpoints, add, subtract, multiply and divide take 2 to
   100 numbers, evaluated left to right; power and percentage take exactly 2, and
   sqrt exactly 1.
6. **Numbers** are IEEE-754 `float64`. The API returns raw values (e.g.
   `0.30000000000000004`); the UI rounds them to 12 significant digits for display (`0.3`).
7. **Only JSON numbers are accepted** as `operands`. Numeric strings such as `"5"`
   are rejected with 400. `.` is the only decimal separator, in expressions too.
8. **CORS** allows one configured origin; `*` is never used.
9. The **API base URL** is set when the frontend is built, and it is the URL the
   browser uses.
10. A body larger than 1 MiB returns **400** `INVALID_JSON` (413 would be the more
   specific status).
11. A wrong method is checked before the operation name, so `GET /api/v1/modulo`
   returns **405**, not 404.
12. **Percentage** is computed as `a*b/100`, so if `a*b` overflows before the
   division it returns `NON_FINITE_RESULT` (only near 1e308).
13. The **UI text** is in English, like the requirements.
14. The **API contract** changed during development from `{"a", "b"}` to
    `{"operands": [...]}`. The old shape is rejected, since the API had no users yet.
15. The **UI** was changed from "pick an operation, enter numbers" to a single
    expression input, at the user's request. The old UI was removed; its API endpoints remain.

## Possible future improvements

- **Same-origin deployment:** let nginx proxy `/api` to the backend. This removes
  CORS in production and allows changing the API URL without rebuilding the frontend.
- **Request timeout and cancellation** in the frontend client (`AbortController`).
- **Shared contract:** generate the TypeScript types and operation limits from an
  OpenAPI spec, so limits such as the 1000-character maximum and the error codes
  are not duplicated.
- **End-to-end tests** in a real browser (Playwright) against `docker compose`.
- **CI pipeline** that runs `gofmt`, `go vet`, the Go tests, lint, typecheck and the
  Vitest coverage gate on every push.
- **Observability:** request logging middleware with request IDs, and metrics.
- **Health checks** in compose, e.g. a `-healthcheck` flag on the Go binary, since
  distroless has no `curl`.
- **Decimal arithmetic** (e.g. `shopspring/decimal`) if exact base-10 results are
  required instead of float64.
- **Localisation** of the UI and of decimal separators.
- **Highlight the error position** in the input, using the position the parser
  already returns, and keep a short **history** of past calculations.
