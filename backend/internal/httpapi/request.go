package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// maxBodyBytes caps the request body. 100 operands need a few KB; 1 MiB
// leaves plenty of room while stopping clients from streaming huge bodies.
const maxBodyBytes = 1 << 20

// calcRequest is the JSON body of POST /api/v1/{operation}:
//
//	{"operands": [20, 5, 3]}
//
// Each element is kept as raw JSON so it can be checked one by one and an
// error can name the exact position, e.g. "operands[2] must be a valid number".
// A nil slice means the field was missing or null; [] is an empty list.
type calcRequest struct {
	Operands []json.RawMessage `json:"operands"`
}

// evalRequest is the JSON body of POST /api/v1/evaluate:
//
//	{"expression": "2 + 3 * 4"}
//
// A pointer tells a missing or null field (nil) apart from an empty string.
type evalRequest struct {
	Expression *string `json:"expression"`
}

// text returns the expression, or MISSING_EXPRESSION when the field is absent.
// An empty or blank string is left to the expression package, which reports it.
func (req evalRequest) text() (string, error) {
	if req.Expression == nil {
		return "", &requestError{codeMissingExpression, `field "expression" is required`}
	}
	return *req.Expression, nil
}

// decodeJSON reads exactly one JSON object from the body into dst, which must
// be a pointer. Any problem is returned as a *requestError (400).
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return decodeError(err)
	}
	// Reject trailing data such as `{...}{...}` or `{...} garbage`.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return &requestError{codeInvalidJSON, "request body must contain a single JSON object"}
	}
	return nil
}

// fieldTypes describes the expected JSON type of each request field, for
// error messages such as `field "operands" must be an array of numbers`.
var fieldTypes = map[string]string{
	"operands":   "an array of numbers",
	"expression": "a string",
}

// numbers converts the raw operands to float64, rejecting anything that is not
// a JSON number: strings (even "5"), booleans, null, objects, or numbers
// outside the float64 range such as 1e400. It does not check how many operands
// there are: that rule belongs to each operation, in the calculator package.
func (req calcRequest) numbers() ([]float64, error) {
	if req.Operands == nil {
		return nil, &requestError{codeMissingOperands, `field "operands" is required`}
	}
	values := make([]float64, len(req.Operands))
	for i, raw := range req.Operands {
		var v *float64 // a pointer, because JSON null leaves a plain float64 silently at 0
		if err := json.Unmarshal(raw, &v); err != nil || v == nil {
			return nil, &requestError{codeInvalidOperand, fmt.Sprintf("operands[%d] must be a valid number", i)}
		}
		values[i] = *v
	}
	return values, nil
}

// decodeError turns encoding/json errors into clear client-facing messages.
func decodeError(err error) *requestError {
	var (
		syntaxErr   *json.SyntaxError
		typeErr     *json.UnmarshalTypeError
		maxBytesErr *http.MaxBytesError
	)
	switch {
	case errors.As(err, &typeErr) && typeErr.Field != "":
		// e.g. {"operands": 5} or {"expression": 42}
		return &requestError{codeInvalidJSON, fmt.Sprintf("field %q must be %s", typeErr.Field, fieldTypes[typeErr.Field])}
	case errors.As(err, &typeErr):
		// Wrong type for the whole body, e.g. an array or a bare number.
		return &requestError{codeInvalidJSON, "request body must be a JSON object"}
	case errors.As(err, &syntaxErr):
		return &requestError{codeInvalidJSON, fmt.Sprintf("malformed JSON at position %d", syntaxErr.Offset)}
	case errors.Is(err, io.ErrUnexpectedEOF):
		return &requestError{codeInvalidJSON, "malformed JSON: unexpected end of input"}
	case errors.Is(err, io.EOF):
		return &requestError{codeInvalidJSON, "request body must not be empty"}
	case errors.As(err, &maxBytesErr):
		return &requestError{codeInvalidJSON, fmt.Sprintf("request body must not exceed %d bytes", maxBytesErr.Limit)}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		// encoding/json has no typed error for this case; the prefix is stable.
		field := strings.TrimPrefix(err.Error(), "json: unknown field ")
		return &requestError{codeInvalidJSON, "request body contains unknown field " + field}
	default:
		return &requestError{codeInvalidJSON, "request body is not valid JSON"}
	}
}
