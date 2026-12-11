package expression_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"calculator/backend/internal/calculator"
	"calculator/backend/internal/expression"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  float64
	}{
		// Numbers
		{"integer", "42", 42},
		{"decimal", "2.75", 2.75},
		{"leading dot", ".5", 0.5},
		{"trailing dot", "5.", 5},
		{"exponent", "1e3", 1000},
		{"signed exponent", "2.5E-2", 0.025},
		{"surrounding spaces", "  7  ", 7},

		// The four basic operations
		{"addition", "2 + 3", 5},
		{"subtraction", "10 - 4", 6},
		{"multiplication", "6 * 7", 42},
		{"division", "10 / 4", 2.5},
		{"no spaces", "2+3*4", 14},

		// Order of operations
		{"* before +", "2 + 3 * 4", 14},
		{"/ before -", "20 - 10 / 2", 15},
		{"^ before *", "2 * 3 ^ 2", 18},
		{"parentheses first", "(2 + 3) * 4", 20},
		{"nested parentheses", "((1 + 2) * (3 + 4))", 21},
		{"- is left-associative", "10 - 4 - 3", 3},
		{"/ is left-associative", "100 / 5 / 2", 10},
		{"^ is right-associative", "2 ^ 3 ^ 2", 512},
		{"mixed", "2 + 3 * (4 - 1) ^ 2 / 9", 5},

		// Signs
		{"negative number", "-5", -5},
		{"plus sign", "+5", 5},
		{"double negative", "--5", 5},
		{"sign after operator", "3 * -2", -6},
		{"sign binds looser than ^", "-2 ^ 2", -4},
		{"negative base in parentheses", "(-2) ^ 2", 4},
		{"negative exponent", "2 ^ -1", 0.5},
		{"negated group", "-(2 + 3)", -5},

		// Percentage
		{"percent", "50%", 0.5},
		{"percent of a number", "50 * 10%", 5},
		{"percent of a group", "(10 + 10)%", 0.2},
		{"double percent", "50%%", 0.005},

		// Square root
		{"sqrt with parentheses", "sqrt(16)", 4},
		{"sqrt binds tightly", "sqrt 16 + 9", 13},
		{"sqrt of a group", "sqrt(16 + 9)", 5},
		{"sqrt case-insensitive", "SQRT(9)", 3},
		{"nested sqrt", "sqrt sqrt 16", 2},
		{"sqrt then power", "sqrt(4) ^ 3", 8},

		// Unicode symbols a user may type or paste
		{"unicode times and divide", "6 × 4 ÷ 3", 8},
		{"unicode minus", "10 − 3", 7},
		{"unicode root", "√9 + √(16)", 7},

		// Floating point and zero
		{"float noise is kept", "0.1 + 0.2", 0.30000000000000004},
		{"zero divided", "0 / 5", 0},
		{"large but finite", "1e308 * 1", 1e308},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := expression.Evaluate(tt.input)
			if err != nil {
				t.Fatalf("Evaluate(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Evaluate(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestEvaluateSyntaxErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantPos int
		wantMsg string
	}{
		{"empty", "", 0, "invalid expression: expression is empty"},
		{"only spaces", "   ", 0, "invalid expression: expression is empty"},
		{"missing right operand", "2 +", 4, "invalid expression: expected a number at the end of the expression at position 4"},
		{"missing left operand", "* 2", 1, `invalid expression: expected a number before "*" at position 1`},
		{"two operators", "2 * / 3", 5, `invalid expression: expected a number before "/" at position 5`},
		{"missing operator", "2 3", 3, `invalid expression: expected an operator before "3" at position 3`},
		{"implicit multiplication", "2(3)", 2, `invalid expression: expected an operator before "(" at position 2`},
		{"unclosed parenthesis", "(2 + 3", 1, `invalid expression: missing ")" for the "(" opened at position 1`},
		{"unclosed inner parenthesis", "(1 + (2 * 3)", 1, `invalid expression: missing ")" for the "(" opened at position 1`},
		{"unexpected token inside group", "(2 3)", 4, `invalid expression: expected an operator before "3" at position 4`},
		{"extra closing parenthesis", "2 + 3)", 6, `invalid expression: ")" has no matching "(" at position 6`},
		{"empty parentheses", "()", 2, `invalid expression: expected a number before ")" at position 2`},
		{"unknown character", "2 & 3", 3, `invalid expression: unexpected character '&' at position 3`},
		{"comma decimal", "1,5", 2, `invalid expression: unexpected character ',' at position 2`},
		{"unknown name", "2 + pi", 5, `invalid expression: unknown name "pi" at position 5`},
		{"sqrt without operand", "sqrt", 5, "invalid expression: expected a number at the end of the expression at position 5"},
		{"sign under sqrt needs parentheses", "√-4", 2, `invalid expression: expected a number before "-" at position 2`},
		{"lone dot", "2 + .", 5, `invalid expression: expected a digit after "." at position 5`},
		{"two dots", "1.2.3", 4, `invalid expression: expected an operator before ".3" at position 4`},
		{"exponent without digits", "2e", 2, "invalid expression: expected digits in the exponent at position 2"},
		{"exponent sign without digits", "2e+", 2, "invalid expression: expected digits in the exponent at position 2"},
		{"number out of range", "1 + 1e400", 5, "invalid expression: number 1e400 is too large at position 5"},
		{"position counts characters, not bytes", "× 2", 1, `invalid expression: expected a number before "×" at position 1`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := expression.Evaluate(tt.input)
			var syntaxErr *expression.SyntaxError
			if !errors.As(err, &syntaxErr) {
				t.Fatalf("Evaluate(%q) error = %v, want *SyntaxError", tt.input, err)
			}
			if syntaxErr.Pos != tt.wantPos {
				t.Errorf("Pos = %d, want %d", syntaxErr.Pos, tt.wantPos)
			}
			if err.Error() != tt.wantMsg {
				t.Errorf("message = %q\n               want %q", err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestEvaluateMathErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
		wantMsg string
	}{
		{"division by zero", "1 / 0", calculator.ErrDivisionByZero,
			"division by zero is not allowed (at position 3)"},
		{"division by an expression equal to zero", "8 / (2 - 2)", calculator.ErrDivisionByZero,
			"division by zero is not allowed (at position 3)"},
		{"division by negative zero", "1 / -0", calculator.ErrDivisionByZero,
			"division by zero is not allowed (at position 3)"},
		{"square root of a negative", "sqrt(-9)", calculator.ErrNegativeSqrt,
			"square root of a negative number is not allowed (at position 1)"},
		{"square root of a negative expression", "1 + √(1 - 5)", calculator.ErrNegativeSqrt,
			"square root of a negative number is not allowed (at position 5)"},
		{"power overflow", "10 ^ 400", calculator.ErrNonFiniteResult,
			"result is not a finite number (at position 4)"},
		{"multiplication overflow", "1e308 * 10", calculator.ErrNonFiniteResult,
			"result is not a finite number (at position 7)"},
		{"addition overflow", "1e308 + 1e308", calculator.ErrNonFiniteResult,
			"result is not a finite number (at position 7)"},
		{"subtraction overflow", "-1e308 - 1e308", calculator.ErrNonFiniteResult,
			"result is not a finite number (at position 8)"},
		{"division overflow", "1e308 / 0.1", calculator.ErrNonFiniteResult,
			"result is not a finite number (at position 7)"},
		{"even root of a negative base", "(-8) ^ 0.5", calculator.ErrNonFiniteResult,
			"result is not a finite number (at position 6)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := expression.Evaluate(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Evaluate(%q) = %v, %v; want error %v", tt.input, got, err, tt.wantErr)
			}
			if err.Error() != tt.wantMsg {
				t.Errorf("message = %q, want %q", err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestEvaluateLimits(t *testing.T) {
	t.Run("maximum length is accepted", func(t *testing.T) {
		input := "1" + strings.Repeat("+1", (expression.MaxLength-1)/2)
		if n := len(input); n > expression.MaxLength {
			t.Fatalf("test input has %d characters", n)
		}
		got, err := expression.Evaluate(input)
		if err != nil || got != float64((expression.MaxLength+1)/2) {
			t.Errorf("Evaluate(long input) = %v, %v", got, err)
		}
	})

	t.Run("longer input is rejected", func(t *testing.T) {
		input := strings.Repeat("1", expression.MaxLength+1)
		_, err := expression.Evaluate(input)
		want := "invalid expression: expression must not exceed 1000 characters, got 1001"
		if err == nil || err.Error() != want {
			t.Errorf("error = %v, want %q", err, want)
		}
	})

	t.Run("length counts characters, not bytes", func(t *testing.T) {
		// "×" is 2 bytes in UTF-8, so this input is ~1500 bytes but 999 characters.
		input := "1" + strings.Repeat("×1", (expression.MaxLength-1)/2)
		if _, err := expression.Evaluate(input); err != nil {
			t.Errorf("error = %v", err)
		}
	})

	t.Run("maximum nesting is accepted", func(t *testing.T) {
		input := strings.Repeat("(", expression.MaxDepth) + "1" + strings.Repeat(")", expression.MaxDepth)
		if got, err := expression.Evaluate(input); err != nil || got != 1 {
			t.Errorf("Evaluate(deep input) = %v, %v", got, err)
		}
	})

	deeper := []struct{ name, input string }{
		{"parentheses", strings.Repeat("(", expression.MaxDepth+1) + "1" + strings.Repeat(")", expression.MaxDepth+1)},
		{"signs", strings.Repeat("-", expression.MaxDepth+1) + "1"},
		{"square roots", strings.Repeat("√", expression.MaxDepth+1) + "1"},
	}
	for _, tt := range deeper {
		t.Run("deeper nesting of "+tt.name+" is rejected", func(t *testing.T) {
			_, err := expression.Evaluate(tt.input)
			var syntaxErr *expression.SyntaxError
			if !errors.As(err, &syntaxErr) || !strings.Contains(err.Error(), "nested more than 100 levels") {
				t.Errorf("error = %v, want nesting SyntaxError", err)
			}
		})
	}
}

func TestEvaluateResultIsFinite(t *testing.T) {
	// Whatever succeeds must be representable in JSON.
	for _, input := range []string{"1e308", "-1e308", "2^1023", "1e-320"} {
		got, err := expression.Evaluate(input)
		if err != nil || math.IsInf(got, 0) || math.IsNaN(got) {
			t.Errorf("Evaluate(%q) = %v, %v", input, got, err)
		}
	}
}
