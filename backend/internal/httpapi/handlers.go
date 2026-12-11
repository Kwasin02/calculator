package httpapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"calculator/backend/internal/calculator"
	"calculator/backend/internal/expression"
)

// handler holds the dependencies shared by all HTTP handlers.
type handler struct {
	logger *slog.Logger
}

type healthResponse struct {
	Status string `json:"status"`
}

type calcResponse struct {
	Operation string  `json:"operation"`
	Result    float64 `json:"result"`
}

type evalResponse struct {
	Expression string  `json:"expression"`
	Result     float64 `json:"result"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

// health handles GET /health.
func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	h.writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

// calculate handles POST /api/v1/{operation}. It stays thin on purpose:
// parse → validate → calculate → respond. All the math lives in the
// calculator package and all error-to-status logic lives in toAPIError.
func (h *handler) calculate(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("operation")
	op, err := calculator.ParseOperation(name)
	if err != nil {
		h.writeError(w, fmt.Errorf("%w: %q", err, name))
		return
	}

	var req calcRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, err)
		return
	}

	operands, err := req.numbers()
	if err != nil {
		h.writeError(w, err)
		return
	}

	result, err := calculator.Calculate(op, operands)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, calcResponse{Operation: string(op), Result: result})
}

// evaluate handles POST /api/v1/evaluate: decode → evaluate → respond.
// Parsing and the math live in the expression package.
func (h *handler) evaluate(w http.ResponseWriter, r *http.Request) {
	var req evalRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, err)
		return
	}

	input, err := req.text()
	if err != nil {
		h.writeError(w, err)
		return
	}

	result, err := expression.Evaluate(input)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, evalResponse{Expression: input, Result: result})
}

// notFound is the catch-all for paths that match no route.
func (h *handler) notFound(w http.ResponseWriter, _ *http.Request) {
	h.writeError(w, errNotFound)
}

// methodNotAllowed returns a handler for a known path called with the wrong
// method. The Allow header is required by RFC 9110 for 405 responses.
func (h *handler) methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		h.writeError(w, errMethodNotAllowed)
	}
}

func (h *handler) writeError(w http.ResponseWriter, err error) {
	apiErr := toAPIError(err)
	if apiErr.status >= http.StatusInternalServerError {
		h.logger.Error("unhandled error", "error", err)
	}
	h.writeJSON(w, apiErr.status, errorResponse{Error: errorDetail{Code: apiErr.code, Message: apiErr.message}})
}

func (h *handler) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		// The status line is already sent, so the best we can do is log it.
		h.logger.Error("writing JSON response", "error", err)
	}
}
