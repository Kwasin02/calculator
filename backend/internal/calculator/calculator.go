// Package calculator implements the arithmetic operations of the service.
//
// It is pure: no I/O, no HTTP, no global mutable state. Every operation takes
// a list of float64 operands and returns either a finite float64 result or an
// error from errors.go.
package calculator

import (
	"fmt"
	"math"
)

// Operation is the name of a supported operation, as used in the API path
// (e.g. POST /api/v1/add).
type Operation string

// Supported operations.
const (
	OpAdd        Operation = "add"
	OpSubtract   Operation = "subtract"
	OpMultiply   Operation = "multiply"
	OpDivide     Operation = "divide"
	OpPower      Operation = "power"
	OpSqrt       Operation = "sqrt"
	OpPercentage Operation = "percentage"
)

// MaxOperands caps the variadic operations (add, subtract, multiply, divide).
// It keeps requests and error messages bounded; 100 is far beyond any
// practical use of a calculator form.
const MaxOperands = 100

// Arity is the inclusive range of operand counts an operation accepts.
type Arity struct {
	Min, Max int
}

var (
	variadic = Arity{Min: 2, Max: MaxOperands}
	binary   = Arity{Min: 2, Max: 2}
	unary    = Arity{Min: 1, Max: 1}
)

// arities is the single source of truth for which operations exist and how
// many operands each takes. Adding an operation starts here.
var arities = map[Operation]Arity{
	OpAdd:        variadic,
	OpSubtract:   variadic,
	OpMultiply:   variadic,
	OpDivide:     variadic,
	OpPower:      binary, // a^b^c is ambiguous (left vs right associative), so exactly 2
	OpSqrt:       unary,
	OpPercentage: binary, // "a percent of b"
}

// allOperations fixes a stable order for Operations() (map order is random).
var allOperations = []Operation{
	OpAdd, OpSubtract, OpMultiply, OpDivide, OpPower, OpSqrt, OpPercentage,
}

// Operations returns every supported operation. It returns a copy so callers
// cannot modify the package's list.
func Operations() []Operation {
	out := make([]Operation, len(allOperations))
	copy(out, allOperations)
	return out
}

// ParseOperation converts a name into an Operation. Names are case-sensitive.
// It returns ErrUnknownOperation for any unsupported name.
func ParseOperation(name string) (Operation, error) {
	op := Operation(name)
	if _, ok := arities[op]; !ok {
		return "", ErrUnknownOperation
	}
	return op, nil
}

// Arity reports how many operands op accepts. Unknown operations return the
// zero Arity.
func (op Operation) Arity() Arity {
	return arities[op]
}

// Calculate runs op on its operands. It is the entry point used by the HTTP
// layer; each operation also validates its own operand count.
func Calculate(op Operation, operands []float64) (float64, error) {
	switch op {
	case OpAdd:
		return Add(operands...)
	case OpSubtract:
		return Subtract(operands...)
	case OpMultiply:
		return Multiply(operands...)
	case OpDivide:
		return Divide(operands...)
	case OpPower:
		return fixed(op, operands, func() (float64, error) { return Power(operands[0], operands[1]) })
	case OpSqrt:
		return fixed(op, operands, func() (float64, error) { return Sqrt(operands[0]) })
	case OpPercentage:
		return fixed(op, operands, func() (float64, error) { return Percentage(operands[0], operands[1]) })
	default:
		return 0, ErrUnknownOperation
	}
}

// Add returns the sum of 2 to MaxOperands operands.
func Add(operands ...float64) (float64, error) {
	return fold(OpAdd, operands, func(acc, x float64, _ int) (float64, error) { return acc + x, nil })
}

// Subtract returns operands[0] - operands[1] - … evaluated left to right.
func Subtract(operands ...float64) (float64, error) {
	return fold(OpSubtract, operands, func(acc, x float64, _ int) (float64, error) { return acc - x, nil })
}

// Multiply returns the product of 2 to MaxOperands operands.
func Multiply(operands ...float64) (float64, error) {
	return fold(OpMultiply, operands, func(acc, x float64, _ int) (float64, error) { return acc * x, nil })
}

// Divide returns operands[0] / operands[1] / … evaluated left to right. It
// returns ErrDivisionByZero, wrapped with the zero operand's index, when any
// divisor is zero. IEEE-754 would otherwise return ±Inf or NaN, which is valid
// float math but not a useful answer for a calculator user.
func Divide(operands ...float64) (float64, error) {
	return fold(OpDivide, operands, func(acc, x float64, i int) (float64, error) {
		if x == 0 { // also true for -0
			return 0, fmt.Errorf("%w: operands[%d] is zero", ErrDivisionByZero, i)
		}
		return acc / x, nil
	})
}

// Power returns base raised to exponent.
func Power(base, exponent float64) (float64, error) {
	return finite(math.Pow(base, exponent))
}

// Sqrt returns the square root of x, or ErrNegativeSqrt when x < 0.
func Sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, ErrNegativeSqrt
	}
	return finite(math.Sqrt(x))
}

// Percentage returns percent % of value, e.g. Percentage(20, 50) == 10.
func Percentage(percent, value float64) (float64, error) {
	return finite(percent * value / 100)
}

// fold applies step left to right over the operands after checking their
// count. Every intermediate result must be finite, so an overflow is reported
// as soon as it happens.
func fold(op Operation, operands []float64, step func(acc, x float64, index int) (float64, error)) (float64, error) {
	if err := checkCount(op, operands); err != nil {
		return 0, err
	}
	acc, err := finite(operands[0])
	if err != nil {
		return 0, err
	}
	for i := 1; i < len(operands); i++ {
		next, err := step(acc, operands[i], i)
		if err != nil {
			return 0, err
		}
		if acc, err = finite(next); err != nil {
			return 0, err
		}
	}
	return acc, nil
}

// fixed checks the operand count of a fixed-arity operation before running it,
// so run can index operands safely.
func fixed(op Operation, operands []float64, run func() (float64, error)) (float64, error) {
	if err := checkCount(op, operands); err != nil {
		return 0, err
	}
	return run()
}

func checkCount(op Operation, operands []float64) error {
	arity := op.Arity()
	if n := len(operands); n < arity.Min || n > arity.Max {
		return &OperandCountError{Operation: op, Arity: arity, Got: n}
	}
	return nil
}

// finite returns ErrNonFiniteResult if v is ±Inf or NaN.
func finite(v float64) (float64, error) {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, ErrNonFiniteResult
	}
	return v, nil
}
