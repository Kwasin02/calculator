package expression

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

type tokenKind int

const (
	tokNumber tokenKind = iota
	tokPlus
	tokMinus
	tokTimes
	tokDivide
	tokPower
	tokPercent
	tokSqrt
	tokLParen
	tokRParen
	tokEOF
)

// token is one lexical unit. pos is the 1-based position (in characters, not
// bytes) of its first character, so error messages match what the user sees.
type token struct {
	kind  tokenKind
	pos   int
	text  string
	value float64 // only for tokNumber
}

// symbols maps single characters to tokens. Besides the ASCII operators it
// accepts the symbols a user may type or paste: × ÷ − (U+2212 minus) and √.
var symbols = map[rune]tokenKind{
	'+': tokPlus,
	'-': tokMinus,
	'−': tokMinus,
	'*': tokTimes,
	'×': tokTimes,
	'/': tokDivide,
	'÷': tokDivide,
	'^': tokPower,
	'%': tokPercent,
	'√': tokSqrt,
	'(': tokLParen,
	')': tokRParen,
}

// tokenize splits the input into tokens. It works on runes so positions count
// characters, and so multi-byte symbols such as × are handled correctly.
func tokenize(input string) ([]token, error) {
	runes := []rune(input)
	var tokens []token

	for i := 0; i < len(runes); {
		r := runes[i]
		pos := i + 1

		switch {
		case unicode.IsSpace(r):
			i++
		case isDigit(r) || r == '.':
			tok, next, err := lexNumber(runes, i)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, tok)
			i = next
		case unicode.IsLetter(r):
			start := i
			for i < len(runes) && unicode.IsLetter(runes[i]) {
				i++
			}
			word := string(runes[start:i])
			if !strings.EqualFold(word, "sqrt") {
				return nil, &SyntaxError{Pos: pos, Msg: "unknown name " + strconv.Quote(word)}
			}
			tokens = append(tokens, token{kind: tokSqrt, pos: pos, text: word})
		default:
			kind, ok := symbols[r]
			if !ok {
				return nil, &SyntaxError{Pos: pos, Msg: "unexpected character " + strconv.QuoteRune(r)}
			}
			tokens = append(tokens, token{kind: kind, pos: pos, text: string(r)})
			i++
		}
	}

	return append(tokens, token{kind: tokEOF, pos: len(runes) + 1}), nil
}

// lexNumber reads a decimal number starting at runes[start]: digits with an
// optional decimal point ("5", "5.", ".5", "2.75") and an optional exponent
// ("1e3", "2.5E-4"). It returns the token and the index just past it.
func lexNumber(runes []rune, start int) (token, int, error) {
	i := start
	digits := 0
	for i < len(runes) && isDigit(runes[i]) {
		i++
		digits++
	}
	if i < len(runes) && runes[i] == '.' {
		i++
		for i < len(runes) && isDigit(runes[i]) {
			i++
			digits++
		}
	}
	if digits == 0 {
		return token{}, 0, &SyntaxError{Pos: start + 1, Msg: `expected a digit after "."`}
	}

	// An exponent only counts if digits follow: "2e3" is 2000, but "2e" is an error.
	if i < len(runes) && (runes[i] == 'e' || runes[i] == 'E') {
		j := i + 1
		if j < len(runes) && (runes[j] == '+' || runes[j] == '-') {
			j++
		}
		if j >= len(runes) || !isDigit(runes[j]) {
			return token{}, 0, &SyntaxError{Pos: i + 1, Msg: "expected digits in the exponent"}
		}
		for j < len(runes) && isDigit(runes[j]) {
			j++
		}
		i = j
	}

	text := string(runes[start:i])
	value, err := strconv.ParseFloat(text, 64)
	// The text is always well-formed here, so the only possible error is a
	// value outside the float64 range, which ParseFloat returns as ±Inf.
	if err != nil || math.IsInf(value, 0) {
		return token{}, 0, &SyntaxError{Pos: start + 1, Msg: "number " + text + " is too large"}
	}
	return token{kind: tokNumber, pos: start + 1, text: text, value: value}, i, nil
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }
