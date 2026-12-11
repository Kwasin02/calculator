package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

type evalBody struct {
	Expression string  `json:"expression"`
	Result     float64 `json:"result"`
}

func TestEvaluateSuccess(t *testing.T) {
	cases := []struct {
		name string
		body string
		want float64
	}{
		{"order of operations", `{"expression": "2 + 3 * 4"}`, 14},
		{"parentheses", `{"expression": "(2 + 3) * 4"}`, 20},
		{"every operator", `{"expression": "sqrt(16) + 2^3 - 10 / 4 * 50%"}`, 10.75},
		{"unicode symbols", `{"expression": "6 × 4 ÷ 3 − √9"}`, 5},
		{"single number", `{"expression": "42"}`, 42},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, http.MethodPost, "/api/v1/evaluate", tc.body, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
			}
			body := decode[evalBody](t, rec)
			if body.Result != tc.want {
				t.Errorf("result = %v, want %v", body.Result, tc.want)
			}
		})
	}
}

func TestEvaluateEchoesExpression(t *testing.T) {
	rec := serve(t, http.MethodPost, "/api/v1/evaluate", `{"expression": " 1 + 1 "}`, nil)
	body := decode[evalBody](t, rec)
	if body.Expression != " 1 + 1 " || body.Result != 2 {
		t.Errorf("body = %+v, want the expression unchanged and result 2", body)
	}
}

func TestEvaluateErrors(t *testing.T) {
	cases := []struct {
		name        string
		method      string
		body        string
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		// 400: the request is malformed.
		{"missing field", "POST", `{}`, 400, "MISSING_EXPRESSION", `field "expression" is required`},
		{"null field", "POST", `{"expression": null}`, 400, "MISSING_EXPRESSION", `field "expression" is required`},
		{"number instead of string", "POST", `{"expression": 42}`, 400, "INVALID_JSON", `field "expression" must be a string`},
		{"unknown field", "POST", `{"expression": "1", "x": 1}`, 400, "INVALID_JSON", `request body contains unknown field "x"`},
		{"operands are not accepted here", "POST", `{"operands": [1, 2]}`, 400, "INVALID_JSON", `request body contains unknown field "operands"`},
		{"malformed JSON", "POST", `{"expression": `, 400, "INVALID_JSON", "malformed JSON: unexpected end of input"},
		{"empty expression", "POST", `{"expression": ""}`, 400, "INVALID_EXPRESSION", "invalid expression: expression is empty"},
		{"syntax error", "POST", `{"expression": "2 + * 3"}`, 400, "INVALID_EXPRESSION",
			`invalid expression: expected a number before "*" at position 5`},
		{"unbalanced parentheses", "POST", `{"expression": "(1 + 2"}`, 400, "INVALID_EXPRESSION",
			`invalid expression: missing ")" for the "(" opened at position 1`},

		// 422: well-formed, but the math is undefined.
		{"division by zero", "POST", `{"expression": "5 / (3 - 3)"}`, 422, "DIVISION_BY_ZERO",
			"division by zero is not allowed (at position 3)"},
		{"negative sqrt", "POST", `{"expression": "sqrt(2 - 6)"}`, 422, "NEGATIVE_SQRT",
			"square root of a negative number is not allowed (at position 1)"},
		{"overflow", "POST", `{"expression": "10 ^ 400"}`, 422, "NON_FINITE_RESULT",
			"result is not a finite number (at position 4)"},

		// 405: wrong method on a known path.
		{"GET", "GET", "", 405, "METHOD_NOT_ALLOWED", "method not allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, tc.method, "/api/v1/evaluate", tc.body, nil)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			body := decode[errorBody](t, rec)
			if body.Error.Code != tc.wantCode || body.Error.Message != tc.wantMessage {
				t.Errorf("error = %+v\nwant code %q, message %q", body.Error, tc.wantCode, tc.wantMessage)
			}
		})
	}
}

func TestEvaluateMethodNotAllowedSetsAllow(t *testing.T) {
	rec := serve(t, http.MethodPut, "/api/v1/evaluate", "", nil)
	if got := rec.Header().Get("Allow"); got != "POST" {
		t.Errorf("Allow = %q, want POST", got)
	}
}

func TestEvaluateRejectsTooLongExpression(t *testing.T) {
	body := `{"expression": "` + strings.Repeat("1", 1001) + `"}`
	rec := serve(t, http.MethodPost, "/api/v1/evaluate", body, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := decode[errorBody](t, rec).Error.Code; got != "INVALID_EXPRESSION" {
		t.Errorf("code = %q, want INVALID_EXPRESSION", got)
	}
}

func TestEvaluateCORS(t *testing.T) {
	rec := serve(t, http.MethodPost, "/api/v1/evaluate", `{"expression": "1"}`, map[string]string{"Origin": testOrigin})
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != testOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, testOrigin)
	}
}
