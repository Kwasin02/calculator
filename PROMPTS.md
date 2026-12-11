# Prompts

The prompts used to build this project with an AI coding assistant, in order and
verbatim (typos included). Short notes in *italics* give the context for each one.

---

## 1. Initial prompt

*Defines the goal, the tech stack, the requirements and the phase-by-phase
process with approval gates.*

```text
The goal is to build a full-stack calculator application: a React frontend that consumes a backend REST microservice to perform basic and advanced arithmetic operations.
Focus on correctness, clarity, maintainability, and testability over extra features
As you work, briefly explain the key Go and React concepts and the reasoning behind each decision, so I can understand and defend every design choice.

Tech stack (required)
•	Backend: Go, using only the standard library (net/http, encoding/json, testing) unless a dependency is clearly justified. Use Go 1.22+ routing patterns.
•	Frontend: React + TypeScript, scaffolded with Vite.
•	Frontend testing: Vitest + React Testing Library, with coverage enabled.
•	Backend testing: Go's testing package with table-driven tests and go test -cover.
•	Deployment (optional deliverable): a Dockerfile per service plus a docker-compose.yml to run both together.
Functional requirements
Operations
•	Required: addition, subtraction, multiplication, division.
•	Optional (include them): exponentiation, square root, percentage.
Backend (REST API)
•	Expose endpoints for every operation.
•	Validate input and handle edge cases: division by zero, square root of a negative number, missing or non-numeric values, unknown operations, results that overflow to Inf/NaN.
•	Return all results and errors in JSON with appropriate HTTP status codes (200, 400, 404/405, 422 where it applies).
•	Enable CORS for the frontend origin.
•	Include a GET /health endpoint.
Frontend (React)
•	An intuitive UI for entering operands, choosing an operation, and displaying the result.
•	Client-side input validation, with clear error messages (also show the errors the API returns).
•	Loading and error states for API calls.
•	Responsive layout with basic mobile support.
•	The API base URL must be configurable through an environment variable.
Architecture guidelines
•	Keep the calculation logic in its own pure Go package (for example internal/calculator), fully separated from the HTTP layer, so it can be unit-tested on its own.
•	Keep the HTTP handlers thin: parse the request, validate it, call the calculator, write the response.
•	Use typed errors (sentinel errors or custom error types) and map them to HTTP responses in one place.
•	On the frontend, separate the API client (src/api/), the UI components (src/components/), and the validation logic, so that each one can be tested on its own.
•	Write idiomatic code: run gofmt and go vet for Go, and use strict TypeScript with ESLint for the frontend.
Working process — MANDATORY approval gates
Work one phase at a time. At the end of each phase you must:
1.	Summarize what you did and list the files you created or changed.
2.	Show me how to verify it myself (the exact commands to run and the expected output).
3.	Explain the key decisions you made and any trade-offs.
4.	STOP and wait for my explicit approval ("APPROVED" or "aprobado") before you start the next phase.
If I ask for changes, apply them and present the same phase again for approval.
Other rules:
•	Do not run git commit or git push without my approval. When I approve a phase, propose a commit message using Conventional Commits (for example feat(backend): add calculator core logic).
•	Do not install global packages or change system settings without asking me first.
•	If a requirement is ambiguous, ask me instead of assuming. If you must assume something, list it so it can go into the README.
•	Do not add features beyond the scope described here.
Phases
Phase 0 — Planning and setup
•	Review these requirements and point out any gaps or risks.
•	Propose the API contract (endpoints, request/response format, error codes) and the repository structure.
•	Check that Go, Node.js, and Docker are installed, and report their versions.
•	Initialize the Git repository and add a .gitignore.
Phase 1 — Backend core logic
•	Implement the calculator package with all operations and typed errors.
•	Write table-driven unit tests covering normal cases and edge cases.
•	Target ≥ 90% coverage for this package.
Phase 2 — Backend HTTP API
•	Implement the server, routing, JSON handling, validation, error mapping, CORS, and the health endpoint.
•	Write handler tests with httptest.
•	Show example curl calls and their responses.
Phase 3 — Frontend UI
•	Scaffold React + TypeScript with Vite.
•	Build the API client, the calculator UI, the validation, the loading and error states, and the responsive styles.
•	Connect the frontend to the running backend and show me how to test it in the browser.
Phase 4 — Frontend tests
•	Write unit tests for the validation logic, the API client (mock fetch), and the main component's behavior.
•	Generate a coverage report.
Phase 5 — Docker (optional deliverable)
•	Write a multi-stage Dockerfile for each service and a docker-compose.yml.
•	Verify that docker compose up --build runs the full application.
Phase 6 — Documentation and deliverables
•	Write README.md with: an overview, the prerequisites, the setup instructions, how to run the backend, the frontend, and Docker, how to run the tests and coverage, API examples with curl, the design decisions and assumptions, and possible future improvements.
•	Write PROMPTS.md with the prompts I used during the project (starting with this one).
•	Add a short coverage summary to the README for both layers.
Phase 7 — Final review
•	Review the whole repository against the original requirements and give me a checklist marked as done / not done
•	Run every test and linter one last time.
•	Suggest any final cleanup.
•	Wait for approval before the final push to GitHub.
Start with Phase 0 only. Do not write any application code until I approve the plan.
```

## 2. Permission to install tools

*Phase 0 found that Go and Docker were not installed. This prompt granted permission
to install them; the assistant installed Go 1.27.4 and Docker Desktop with `winget`.*

```text
sientete en la libeertad de instalar lo que necesites en el computador
```

## 3–6. Phase approvals

*Each of these approved the phase presented just before it.*

| # | Prompt | Approved |
|---|---|---|
| 3 | `aprobado` | Phase 0: plan, API contract, repository structure |
| 4 | `aprobado` | Phase 1: backend core logic |
| 5 | `aprobado` | Phase 2: backend HTTP API |
| 6 | `aprobado` | Phase 3: frontend UI |

## 7. Question about more than two numbers

*Asked after Phase 4 was presented. The assistant explained the options (a list of
operands for add/subtract/multiply/divide, chaining results in the UI, or full
expression parsing) and did not change any code.*

```text
see pueden agregar mas de 2 numeros para las operaciones?
```

## 8. Scope change: variable number of operands

*Approved the change and left the design to the assistant. The assistant replaced
the `{"a", "b"}` contract with `{"operands": [...]}`. Add, subtract, multiply and divide
now take 2 to 100 numbers; power and percentage take exactly 2; sqrt takes exactly 1.
Phases 1–4 were updated and presented again for approval.*

```text
si quiero añadirlo de la forma que te parezca  mucho mas practica, y escalable, y luego de eso da inicio a la fase 4
```

## 9–10. Further approvals

| # | Prompt | Approved |
|---|---|---|
| 9 | `aprobado` | Phases 1–4 updated for a variable number of operands |
| 10 | `aprobado` | Phase 5: Docker |
| 11 | `aprobado` | Phase 6: README.md and PROMPTS.md |

## 12. Create the GitHub repository

*Sent after the Phase 7 review. The message quoted the assistant's two notes on
pushing: there was no remote and the GitHub CLI was not installed, and the user
would handle authentication. The user's own request was:*

```text
Crea el rpositorio por favor
```

*The assistant then asked three questions, and the user picked:*

| Question | Answer |
|---|---|
| Repository visibility | Private |
| Repository name | `calculator` |
| Cleanup and commits | Apply the suggested cleanup and make the 7 commits by area |

*The assistant installed the GitHub CLI with `winget`. The user signed in to GitHub
in the browser, and the assistant created the private repository and pushed `main`.*

## 13–14. Signing in to GitHub

*The `gh auth login` prompt in the terminal tab was easy to miss. The assistant
closed that tab and printed the one-time device code in the chat instead. The user
then shared a screenshot of the GitHub device page, which waits for the code to be
typed; nothing is sent to the user.*

```text
no aun no, no me sale para iniciarsesion
```

```text
no me llega nada
```

## 15–16. Running the app

*The assistant explained how to clone and run the app with Docker or in development
mode, then started it with `docker compose up --build -d` and opened it in the
browser pane.*

```text
como la corro o instalo-
```

```text
puedes abrirlo pormi_
```

## 17. Scope change: whole expressions

*The user noticed that one calculation could use only one operation. The assistant
asked three questions, and the user picked:*

```text
no admite varias operaciones al tiempo
```

| Question | Answer |
|---|---|
| How to combine operations | Type the expression; the backend parses it |
| Order of operations | Standard mathematics (`2 + 3 × 4 = 14`) |
| Keep the old "operation + numbers" UI | No, replace it |

*The assistant added a Go expression parser (`internal/expression`) and the
`POST /api/v1/evaluate` endpoint, and replaced the frontend with an expression input
and an on-screen keypad. The single-operation endpoints were kept in the API.*

## 18. Approval

| # | Prompt | Approved |
|---|---|---|
| 18 | `aprobado` | Expression evaluator: commit and push to GitHub |

## 19. Check against the assignment

*The user pasted the assignment as sent by the company and asked whether the
project meets it. The assistant compared every requirement and found two gaps: the
repository was private, and the coverage report was not committed as a file.*

```text
en  funcion de lo quee hicimos, esto cumplecon eestos requerimientos:
```

## 20. Publish

*The assistant committed the generated coverage reports in `docs/coverage/`, linked
them from the README, and made the GitHub repository public.*

```text
haz el repo publico y añade lo necesario para los requerimientos
```
