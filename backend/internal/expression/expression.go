// Package expression evaluates arithmetic expressions such as
// "2 + 3 * (4 - 1)^2" with the usual order of operations.
//
// Grammar, from lowest to highest precedence (EBNF):
//
//	expression = term { ("+" | "-") term } .
//	term       = unary { ("*" | "/") unary } .
//	unary      = ("+" | "-") unary | power .
//	power      = postfix [ "^" unary ] .          (right-associative)
//	postfix    = primary { "%" } .                (x% means x / 100)
//	primary    = number | "(" expression ")" | "sqrt" primary .
//
// So 2 + 3 * 4 = 14, 2^3^2 = 2^9 = 512, -2^2 = -(2^2) = -4, 2^-1 = 0.5,
// 50 * 10% = 5 and sqrt 16 + 9 = (sqrt 16) + 9 = 13. "√", "×", "÷" and "−"
// are accepted as alternatives to "sqrt", "*", "/" and "-".
//
// The parser is a hand-written recursive-descent parser: one function per
// grammar rule, each calling the rule with the next-higher precedence. It
// evaluates while parsing, so it needs no syntax tree.
//
// The math itself is delegated to the calculator package, so both APIs share
// one implementation and the same typed errors (division by zero, square root
// of a negative number, non-finite result).
package expression

import (
	"fmt"
	"strconv"

	"calculator/backend/internal/calculator"
)

const (
	// MaxLength is the longest accepted expression, in characters.
	MaxLength = 1000

	// MaxDepth limits nesting (parentheses, signs, square roots) so a hostile
	// input like "((((…" cannot exhaust the stack.
	MaxDepth = 100
)

// SyntaxError reports an expression that cannot be parsed. Pos is the 1-based
// character position of the problem, or 0 when it is not tied to a position.
// Match it with errors.As.
type SyntaxError struct {
	Pos int
	Msg string
}

func (e *SyntaxError) Error() string {
	if e.Pos == 0 {
		return "invalid expression: " + e.Msg
	}
	return fmt.Sprintf("invalid expression: %s at position %d", e.Msg, e.Pos)
}

// Evaluate parses and evaluates input. It returns a *SyntaxError for malformed
// input, or one of the calculator package's sentinel errors (wrapped with the
// position of the operator that failed) when the math is undefined.
func Evaluate(input string) (float64, error) {
	length := len([]rune(input))
	if length > MaxLength {
		return 0, &SyntaxError{Msg: fmt.Sprintf("expression must not exceed %d characters, got %d", MaxLength, length)}
	}

	tokens, err := tokenize(input)
	if err != nil {
		return 0, err
	}
	if tokens[0].kind == tokEOF {
		return 0, &SyntaxError{Msg: "expression is empty"}
	}

	p := &parser{tokens: tokens}
	value, err := p.expression()
	if err != nil {
		return 0, err
	}
	if tok := p.peek(); tok.kind != tokEOF {
		return 0, p.unexpected(tok)
	}
	return value, nil
}

type parser struct {
	tokens []token
	next   int // index of the next unread token
	depth  int // current nesting depth
}

func (p *parser) peek() token { return p.tokens[p.next] }

func (p *parser) advance() token {
	tok := p.tokens[p.next]
	p.next++
	return tok
}

// enter and leave track nesting depth around every recursive rule.
func (p *parser) enter(tok token) error {
	p.depth++
	if p.depth > MaxDepth {
		return &SyntaxError{Pos: tok.pos, Msg: fmt.Sprintf("expression is nested more than %d levels deep", MaxDepth)}
	}
	return nil
}

func (p *parser) leave() { p.depth-- }

// expression = term { ("+" | "-") term } .
func (p *parser) expression() (float64, error) {
	left, err := p.term()
	if err != nil {
		return 0, err
	}
	for {
		op := p.peek()
		if op.kind != tokPlus && op.kind != tokMinus {
			return left, nil
		}
		p.advance()
		right, err := p.term()
		if err != nil {
			return 0, err
		}
		if op.kind == tokPlus {
			left, err = calculator.Add(left, right)
		} else {
			left, err = calculator.Subtract(left, right)
		}
		if err != nil {
			return 0, at(err, op)
		}
	}
}

// term = unary { ("*" | "/") unary } .
func (p *parser) term() (float64, error) {
	left, err := p.unary()
	if err != nil {
		return 0, err
	}
	for {
		op := p.peek()
		if op.kind != tokTimes && op.kind != tokDivide {
			return left, nil
		}
		p.advance()
		right, err := p.unary()
		if err != nil {
			return 0, err
		}
		if op.kind == tokTimes {
			left, err = calculator.Multiply(left, right)
		} else {
			if right == 0 {
				// Checked here rather than through calculator.Divide, whose
				// error names an operand index that means nothing in an expression.
				return 0, at(calculator.ErrDivisionByZero, op)
			}
			left, err = calculator.Divide(left, right)
		}
		if err != nil {
			return 0, at(err, op)
		}
	}
}

// unary = ("+" | "-") unary | power .
//
// A sign binds looser than "^", so -2^2 = -(2^2) = -4, as in mathematics.
func (p *parser) unary() (float64, error) {
	tok := p.peek()
	if tok.kind != tokPlus && tok.kind != tokMinus {
		return p.power()
	}
	p.advance()
	if err := p.enter(tok); err != nil {
		return 0, err
	}
	defer p.leave()

	value, err := p.unary()
	if err != nil {
		return 0, err
	}
	if tok.kind == tokMinus {
		return -value, nil
	}
	return value, nil
}

// power = postfix [ "^" unary ] .
//
// The exponent is parsed with unary, which leads back to power, so "^" is
// right-associative (2^3^2 = 2^(3^2)) and allows a signed exponent (2^-1).
func (p *parser) power() (float64, error) {
	base, err := p.postfix()
	if err != nil {
		return 0, err
	}
	op := p.peek()
	if op.kind != tokPower {
		return base, nil
	}
	p.advance()
	exponent, err := p.unary()
	if err != nil {
		return 0, err
	}
	result, err := calculator.Power(base, exponent)
	if err != nil {
		return 0, at(err, op)
	}
	return result, nil
}

// postfix = primary { "%" } .
func (p *parser) postfix() (float64, error) {
	value, err := p.primary()
	if err != nil {
		return 0, err
	}
	for p.peek().kind == tokPercent {
		op := p.advance()
		// x% is x percent of 1, i.e. x / 100.
		if value, err = calculator.Percentage(value, 1); err != nil {
			return 0, at(err, op)
		}
	}
	return value, nil
}

// primary = number | "(" expression ")" | "sqrt" primary .
func (p *parser) primary() (float64, error) {
	tok := p.advance()
	switch tok.kind {
	case tokNumber:
		return tok.value, nil

	case tokLParen:
		if err := p.enter(tok); err != nil {
			return 0, err
		}
		defer p.leave()
		value, err := p.expression()
		if err != nil {
			return 0, err
		}
		if closing := p.peek(); closing.kind != tokRParen {
			if closing.kind == tokEOF {
				return 0, &SyntaxError{Pos: tok.pos, Msg: `missing ")" for the "(" opened`}
			}
			return 0, p.unexpected(closing)
		}
		p.advance()
		return value, nil

	case tokSqrt:
		if err := p.enter(tok); err != nil {
			return 0, err
		}
		defer p.leave()
		value, err := p.primary()
		if err != nil {
			return 0, err
		}
		result, err := calculator.Sqrt(value)
		if err != nil {
			return 0, at(err, tok)
		}
		return result, nil

	default:
		return 0, p.expectedOperand(tok)
	}
}

// expectedOperand reports a token found where a number, "(" or sqrt belonged.
func (p *parser) expectedOperand(tok token) error {
	if tok.kind == tokEOF {
		return &SyntaxError{Pos: tok.pos, Msg: "expected a number at the end of the expression"}
	}
	return &SyntaxError{Pos: tok.pos, Msg: "expected a number before " + strconv.Quote(tok.text)}
}

// unexpected reports a token that cannot follow what came before it.
func (p *parser) unexpected(tok token) error {
	if tok.kind == tokRParen {
		return &SyntaxError{Pos: tok.pos, Msg: `")" has no matching "("`}
	}
	// e.g. "2 3", "2(3)" or "2 sqrt 9": a missing operator between operands.
	return &SyntaxError{Pos: tok.pos, Msg: "expected an operator before " + strconv.Quote(tok.text)}
}

// at adds the position of the operator that failed to a calculator error.
// %w keeps the sentinel, so errors.Is still matches it.
func at(err error, op token) error {
	return fmt.Errorf("%w (at position %d)", err, op.pos)
}
