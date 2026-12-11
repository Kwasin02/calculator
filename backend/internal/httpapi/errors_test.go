package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"calculator/backend/internal/calculator"
	"calculator/backend/internal/expression"
)

// Internal test (same package) so we can reach toAPIError directly, including
// the 500 branch that no real request can trigger today.
func TestToAPIError(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{"request error", &requestError{codeMissingOperands, "x"}, 400, codeMissingOperands, "x"},
		{"operand count error", &calculator.OperandCountError{Operation: calculator.OpSqrt, Arity: calculator.Arity{Min: 1, Max: 1}, Got: 2},
			400, codeInvalidOperandCount, `operation "sqrt" takes exactly 1 operand, got 2`},
		{"wrapped request error", fmt.Errorf("ctx: %w", &requestError{codeInvalidJSON, "y"}), 400, codeInvalidJSON, "y"},
		{"expression syntax error", fmt.Errorf("ctx: %w", &expression.SyntaxError{Pos: 3, Msg: "bad"}), 400, codeInvalidExpression,
			"invalid expression: bad at position 3"},
		{"unknown operation", calculator.ErrUnknownOperation, 404, codeUnknownOperation, calculator.ErrUnknownOperation.Error()},
		{"not found", errNotFound, 404, codeNotFound, errNotFound.Error()},
		{"method not allowed", errMethodNotAllowed, 405, codeMethodNotAllowed, errMethodNotAllowed.Error()},
		{"division by zero", calculator.ErrDivisionByZero, 422, codeDivisionByZero, calculator.ErrDivisionByZero.Error()},
		{"negative sqrt", calculator.ErrNegativeSqrt, 422, codeNegativeSqrt, calculator.ErrNegativeSqrt.Error()},
		{"non-finite", calculator.ErrNonFiniteResult, 422, codeNonFiniteResult, calculator.ErrNonFiniteResult.Error()},
		{"unexpected error is hidden", errors.New("database connection refused at 10.0.0.5:5432"), http.StatusInternalServerError, codeInternalError, internalErrorMessage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := toAPIError(tc.err)
			if got.status != tc.wantStatus || got.code != tc.wantCode || got.message != tc.wantMsg {
				t.Fatalf("toAPIError() = %+v, want {%d %s %q}", got, tc.wantStatus, tc.wantCode, tc.wantMsg)
			}
		})
	}
}
