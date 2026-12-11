package calculator

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// opCase is one row of a table-driven test: operands in, result or error out.
type opCase struct {
	name     string
	operands []float64
	want     float64
	wantErr  error
}

// nums is shorthand for building operand slices in tables.
func nums(v ...float64) []float64 { return v }

// runCases executes a table against fn. Each row runs as a named subtest, so
// a failure reports exactly which row broke.
func runCases(t *testing.T, fn func(...float64) (float64, error), cases []opCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(tc.operands...)
			assertResult(t, got, err, tc.want, tc.wantErr)
		})
	}
}

func assertResult(t *testing.T, got float64, err error, want float64, wantErr error) {
	t.Helper()
	if wantErr != nil {
		if !errors.Is(err, wantErr) {
			t.Fatalf("error = %v, want %v", err, wantErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("result = %v, want %v", got, want)
	}
}

// assertCountError checks err is an *OperandCountError with the given count.
func assertCountError(t *testing.T, err error, op Operation, got int) {
	t.Helper()
	var countErr *OperandCountError
	if !errors.As(err, &countErr) {
		t.Fatalf("error = %v, want *OperandCountError", err)
	}
	if countErr.Operation != op || countErr.Got != got {
		t.Fatalf("OperandCountError = %+v, want Operation=%s Got=%d", countErr, op, got)
	}
}

func TestAdd(t *testing.T) {
	runCases(t, Add, []opCase{
		{name: "two positives", operands: nums(2, 3), want: 5},
		{name: "three numbers", operands: nums(1, 2, 3), want: 6},
		{name: "many numbers", operands: nums(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), want: 55},
		{name: "negatives", operands: nums(-2, -3), want: -5},
		{name: "mixed signs", operands: nums(-2, 3, -1), want: 0},
		{name: "decimals", operands: nums(1.5, 2.25, 0.25), want: 4},
		{name: "overflow to +Inf", operands: nums(math.MaxFloat64, math.MaxFloat64), wantErr: ErrNonFiniteResult},
		{name: "NaN input", operands: nums(math.NaN(), 1), wantErr: ErrNonFiniteResult},
		{name: "Inf input", operands: nums(1, math.Inf(1)), wantErr: ErrNonFiniteResult},
	})
}

func TestSubtract(t *testing.T) {
	runCases(t, Subtract, []opCase{
		{name: "two numbers", operands: nums(10, 4), want: 6},
		{name: "left to right", operands: nums(20, 5, 3), want: 12}, // (20-5)-3, not 20-(5-3)
		{name: "negative result", operands: nums(4, 10), want: -6},
		{name: "subtract negative", operands: nums(4, -10), want: 14},
		{name: "decimals", operands: nums(5.5, 0.25, 0.25), want: 5},
		{name: "overflow to -Inf", operands: nums(-math.MaxFloat64, math.MaxFloat64), wantErr: ErrNonFiniteResult},
	})
}

func TestMultiply(t *testing.T) {
	runCases(t, Multiply, []opCase{
		{name: "two numbers", operands: nums(6, 7), want: 42},
		{name: "three numbers", operands: nums(2, 3, 4), want: 24},
		{name: "by zero", operands: nums(123, 0, 5), want: 0},
		{name: "negatives", operands: nums(-3, -4), want: 12},
		{name: "mixed signs", operands: nums(-3, 4, -1), want: 12},
		{name: "decimals", operands: nums(0.5, 0.5), want: 0.25},
		{name: "overflow to +Inf", operands: nums(1e308, 10), wantErr: ErrNonFiniteResult},
		{name: "intermediate overflow is caught", operands: nums(1e200, 1e200, 0), wantErr: ErrNonFiniteResult},
	})
}

func TestDivide(t *testing.T) {
	runCases(t, Divide, []opCase{
		{name: "exact", operands: nums(10, 2), want: 5},
		{name: "fraction", operands: nums(5, 2), want: 2.5},
		{name: "left to right", operands: nums(100, 5, 2), want: 10}, // (100/5)/2
		{name: "negative divisor", operands: nums(10, -4), want: -2.5},
		{name: "zero dividend", operands: nums(0, 5), want: 0},
		{name: "by zero", operands: nums(1, 0), wantErr: ErrDivisionByZero},
		{name: "zero by zero", operands: nums(0, 0), wantErr: ErrDivisionByZero},
		{name: "by negative zero", operands: nums(1, math.Copysign(0, -1)), wantErr: ErrDivisionByZero},
		{name: "zero in a later position", operands: nums(8, 2, 0), wantErr: ErrDivisionByZero},
		{name: "overflow to +Inf", operands: nums(math.MaxFloat64, 0.1), wantErr: ErrNonFiniteResult},
	})
}

func TestDivideByZeroReportsPosition(t *testing.T) {
	_, err := Divide(8, 2, 0, 4)
	if err == nil || !strings.Contains(err.Error(), "operands[2]") {
		t.Fatalf("error = %v, want it to name operands[2]", err)
	}
}

func TestVariadicOperandCount(t *testing.T) {
	fns := map[Operation]func(...float64) (float64, error){
		OpAdd: Add, OpSubtract: Subtract, OpMultiply: Multiply, OpDivide: Divide,
	}
	tooMany := make([]float64, MaxOperands+1)
	for i := range tooMany {
		tooMany[i] = 1
	}
	for op, fn := range fns {
		t.Run(string(op), func(t *testing.T) {
			for _, operands := range [][]float64{nil, nums(), nums(1), tooMany} {
				_, err := fn(operands...)
				assertCountError(t, err, op, len(operands))
			}
			// The maximum itself is allowed.
			if _, err := fn(tooMany[:MaxOperands]...); err != nil {
				t.Fatalf("%d operands: unexpected error %v", MaxOperands, err)
			}
		})
	}
}

func TestPower(t *testing.T) {
	cases := []opCase{
		{name: "integer exponent", operands: nums(2, 10), want: 1024},
		{name: "zero exponent", operands: nums(5, 0), want: 1},
		{name: "negative exponent", operands: nums(2, -2), want: 0.25},
		{name: "fractional exponent", operands: nums(9, 0.5), want: 3},
		{name: "negative base odd exponent", operands: nums(-2, 3), want: -8},
		{name: "overflow to +Inf", operands: nums(10, 400), wantErr: ErrNonFiniteResult},
		{name: "zero to negative power is Inf", operands: nums(0, -1), wantErr: ErrNonFiniteResult},
		{name: "negative base fractional exponent is NaN", operands: nums(-8, 0.5), wantErr: ErrNonFiniteResult},
	}
	runCases(t, func(o ...float64) (float64, error) { return Power(o[0], o[1]) }, cases)
}

func TestPercentage(t *testing.T) {
	cases := []opCase{
		{name: "20 percent of 50", operands: nums(20, 50), want: 10},
		{name: "100 percent", operands: nums(100, 42), want: 42},
		{name: "over 100 percent", operands: nums(150, 20), want: 30},
		{name: "zero percent", operands: nums(0, 99), want: 0},
		{name: "negative percent", operands: nums(-10, 50), want: -5},
		{name: "fractional percent", operands: nums(12.5, 80), want: 10},
		{name: "overflow to +Inf", operands: nums(math.MaxFloat64, math.MaxFloat64), wantErr: ErrNonFiniteResult},
	}
	runCases(t, func(o ...float64) (float64, error) { return Percentage(o[0], o[1]) }, cases)
}

func TestSqrt(t *testing.T) {
	cases := []opCase{
		{name: "perfect square", operands: nums(16), want: 4},
		{name: "zero", operands: nums(0), want: 0},
		{name: "non-perfect square", operands: nums(2), want: math.Sqrt2},
		{name: "fraction", operands: nums(0.25), want: 0.5},
		{name: "negative", operands: nums(-1), wantErr: ErrNegativeSqrt},
		{name: "negative infinity", operands: nums(math.Inf(-1)), wantErr: ErrNegativeSqrt},
		{name: "positive infinity", operands: nums(math.Inf(1)), wantErr: ErrNonFiniteResult},
		{name: "NaN", operands: nums(math.NaN()), wantErr: ErrNonFiniteResult},
	}
	runCases(t, func(o ...float64) (float64, error) { return Sqrt(o[0]) }, cases)
}

func TestCalculate(t *testing.T) {
	cases := []struct {
		name     string
		op       Operation
		operands []float64
		want     float64
		wantErr  error
	}{
		{name: "add many", op: OpAdd, operands: nums(1, 2, 3, 4), want: 10},
		{name: "subtract", op: OpSubtract, operands: nums(10, 3, 2), want: 5},
		{name: "multiply", op: OpMultiply, operands: nums(2, 3, 4), want: 24},
		{name: "divide", op: OpDivide, operands: nums(100, 5, 2), want: 10},
		{name: "divide by zero", op: OpDivide, operands: nums(9, 0), wantErr: ErrDivisionByZero},
		{name: "power", op: OpPower, operands: nums(3, 2), want: 9},
		{name: "percentage", op: OpPercentage, operands: nums(50, 8), want: 4},
		{name: "sqrt", op: OpSqrt, operands: nums(81), want: 9},
		{name: "sqrt negative", op: OpSqrt, operands: nums(-4), wantErr: ErrNegativeSqrt},
		{name: "unknown", op: Operation("modulo"), operands: nums(1, 1), wantErr: ErrUnknownOperation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Calculate(tc.op, tc.operands)
			assertResult(t, got, err, tc.want, tc.wantErr)
		})
	}
}

func TestCalculateRejectsWrongOperandCount(t *testing.T) {
	cases := []struct {
		op       Operation
		operands []float64
	}{
		{OpPower, nums(2)},
		{OpPower, nums(2, 3, 4)},
		{OpPercentage, nums(10)},
		{OpPercentage, nums(10, 20, 30)},
		{OpSqrt, nil},
		{OpSqrt, nums(4, 9)},
		{OpAdd, nums(1)},
	}
	for _, tc := range cases {
		t.Run(string(tc.op), func(t *testing.T) {
			_, err := Calculate(tc.op, tc.operands)
			assertCountError(t, err, tc.op, len(tc.operands))
		})
	}
}

func TestOperandCountErrorMessage(t *testing.T) {
	cases := []struct {
		err  *OperandCountError
		want string
	}{
		{&OperandCountError{OpSqrt, unary, 2}, `operation "sqrt" takes exactly 1 operand, got 2`},
		{&OperandCountError{OpPower, binary, 3}, `operation "power" takes exactly 2 operands, got 3`},
		{&OperandCountError{OpAdd, variadic, 1}, `operation "add" takes between 2 and 100 operands, got 1`},
	}
	for _, tc := range cases {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("Error() = %q, want %q", got, tc.want)
		}
	}
}

func TestParseOperation(t *testing.T) {
	cases := []struct {
		in      string
		want    Operation
		wantErr error
	}{
		{in: "add", want: OpAdd},
		{in: "subtract", want: OpSubtract},
		{in: "multiply", want: OpMultiply},
		{in: "divide", want: OpDivide},
		{in: "power", want: OpPower},
		{in: "sqrt", want: OpSqrt},
		{in: "percentage", want: OpPercentage},
		{in: "modulo", wantErr: ErrUnknownOperation},
		{in: "ADD", wantErr: ErrUnknownOperation}, // names are case-sensitive
		{in: "", wantErr: ErrUnknownOperation},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseOperation(tc.in)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("ParseOperation(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestArity(t *testing.T) {
	cases := map[Operation]Arity{
		OpAdd: {2, MaxOperands}, OpSubtract: {2, MaxOperands}, OpMultiply: {2, MaxOperands}, OpDivide: {2, MaxOperands},
		OpPower: {2, 2}, OpPercentage: {2, 2}, OpSqrt: {1, 1}, Operation("modulo"): {0, 0},
	}
	for op, want := range cases {
		if got := op.Arity(); got != want {
			t.Errorf("%s.Arity() = %+v, want %+v", op, got, want)
		}
	}
}

func TestOperationsListsEveryOperationOnce(t *testing.T) {
	ops := Operations()
	if len(ops) != len(arities) {
		t.Fatalf("len(Operations()) = %d, want %d", len(ops), len(arities))
	}
	seen := make(map[Operation]bool)
	for _, op := range ops {
		if seen[op] {
			t.Fatalf("duplicate operation %q", op)
		}
		seen[op] = true
		if _, err := ParseOperation(string(op)); err != nil {
			t.Fatalf("Operations() returned %q, which ParseOperation rejects", op)
		}
	}
}

func TestOperationsReturnsACopy(t *testing.T) {
	ops := Operations()
	ops[0] = "tampered"
	if Operations()[0] == "tampered" {
		t.Fatal("Operations() must return a copy so callers cannot mutate package state")
	}
}
