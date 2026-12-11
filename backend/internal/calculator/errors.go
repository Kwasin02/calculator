package calculator

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by this package. Callers should compare them with
// errors.Is, never by message text, so messages can change without breaking
// the HTTP layer that maps them to status codes.
var (
	// ErrDivisionByZero is returned when a divisor is zero (including -0).
	// It is wrapped with the position of the zero operand.
	ErrDivisionByZero = errors.New("division by zero is not allowed")

	// ErrNegativeSqrt is returned when taking the square root of a negative number.
	ErrNegativeSqrt = errors.New("square root of a negative number is not allowed")

	// ErrNonFiniteResult is returned when a result is +Inf, -Inf or NaN,
	// e.g. on overflow or for (-8)^0.5. JSON cannot represent these values.
	ErrNonFiniteResult = errors.New("result is not a finite number")

	// ErrUnknownOperation is returned when an operation name is not supported.
	ErrUnknownOperation = errors.New("unknown operation")
)

// OperandCountError is returned when an operation receives too few or too
// many operands. It is a custom error type (not a sentinel) because callers
// need its data: the HTTP layer reports the allowed range to the client.
// Match it with errors.As.
type OperandCountError struct {
	Operation Operation
	Arity     Arity
	Got       int
}

func (e *OperandCountError) Error() string {
	if e.Arity.Min == e.Arity.Max {
		noun := "operands"
		if e.Arity.Min == 1 {
			noun = "operand"
		}
		return fmt.Sprintf("operation %q takes exactly %d %s, got %d", e.Operation, e.Arity.Min, noun, e.Got)
	}
	return fmt.Sprintf("operation %q takes between %d and %d operands, got %d",
		e.Operation, e.Arity.Min, e.Arity.Max, e.Got)
}
