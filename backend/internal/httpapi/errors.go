package httpapi

import (
	"errors"
	"net/http"

	"calculator/backend/internal/calculator"
	"calculator/backend/internal/expression"
)

// Machine-readable error codes returned in the "code" field of every error
// response. The frontend can branch on these; the message is for humans.
const (
	codeInvalidJSON         = "INVALID_JSON"
	codeMissingOperands     = "MISSING_OPERANDS"
	codeInvalidOperand      = "INVALID_OPERAND"
	codeInvalidOperandCount = "INVALID_OPERAND_COUNT"
	codeMissingExpression   = "MISSING_EXPRESSION"
	codeInvalidExpression   = "INVALID_EXPRESSION"
	codeUnknownOperation    = "UNKNOWN_OPERATION"
	codeNotFound            = "NOT_FOUND"
	codeMethodNotAllowed    = "METHOD_NOT_ALLOWED"
	codeDivisionByZero      = "DIVISION_BY_ZERO"
	codeNegativeSqrt        = "NEGATIVE_SQRT"
	codeNonFiniteResult     = "NON_FINITE_RESULT"
	codeInternalError       = "INTERNAL_ERROR"
)

const internalErrorMessage = "internal server error"

// Routing errors raised by the HTTP layer itself.
var (
	errNotFound         = errors.New("resource not found")
	errMethodNotAllowed = errors.New("method not allowed")
)

// requestError is a client error found while parsing or validating a request.
// It always maps to 400 Bad Request with its own code.
type requestError struct {
	code    string
	message string
}

func (e *requestError) Error() string { return e.message }

// apiError is what an error becomes on the wire.
type apiError struct {
	status  int
	code    string
	message string
}

// toAPIError is the ONE place where Go errors are translated into HTTP status
// codes and API error codes. Handlers never pick a status code for an error.
func toAPIError(err error) apiError {
	var (
		reqErr    *requestError
		countErr  *calculator.OperandCountError
		syntaxErr *expression.SyntaxError
	)
	switch {
	case errors.As(err, &reqErr):
		return apiError{http.StatusBadRequest, reqErr.code, reqErr.message}
	case errors.As(err, &countErr):
		return apiError{http.StatusBadRequest, codeInvalidOperandCount, countErr.Error()}
	case errors.As(err, &syntaxErr):
		return apiError{http.StatusBadRequest, codeInvalidExpression, syntaxErr.Error()}
	case errors.Is(err, calculator.ErrUnknownOperation):
		return apiError{http.StatusNotFound, codeUnknownOperation, err.Error()}
	case errors.Is(err, errNotFound):
		return apiError{http.StatusNotFound, codeNotFound, err.Error()}
	case errors.Is(err, errMethodNotAllowed):
		return apiError{http.StatusMethodNotAllowed, codeMethodNotAllowed, err.Error()}
	case errors.Is(err, calculator.ErrDivisionByZero):
		return apiError{http.StatusUnprocessableEntity, codeDivisionByZero, err.Error()}
	case errors.Is(err, calculator.ErrNegativeSqrt):
		return apiError{http.StatusUnprocessableEntity, codeNegativeSqrt, err.Error()}
	case errors.Is(err, calculator.ErrNonFiniteResult):
		return apiError{http.StatusUnprocessableEntity, codeNonFiniteResult, err.Error()}
	default:
		// Never leak internal details to the client; they are logged instead.
		return apiError{http.StatusInternalServerError, codeInternalError, internalErrorMessage}
	}
}
