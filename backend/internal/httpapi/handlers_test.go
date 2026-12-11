package httpapi_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calculator/backend/internal/httpapi"
)

const testOrigin = "http://localhost:5173"

// These tests drive the real handler (routes + CORS) through httptest, with no
// network: httptest.NewRecorder captures the status, headers and body.

func newHandler() http.Handler {
	return httpapi.NewHandler(testOrigin, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func serve(t *testing.T, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, req)
	return rec
}

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type successBody struct {
	Operation string  `json:"operation"`
	Result    float64 `json:"result"`
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want application/json; charset=utf-8", ct)
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("response is not valid JSON: %v; body=%s", err, rec.Body.String())
	}
	return v
}

func TestHealth(t *testing.T) {
	rec := serve(t, http.MethodGet, "/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := decode[map[string]string](t, rec)
	if body["status"] != "ok" {
		t.Fatalf(`status field = %q, want "ok"`, body["status"])
	}
}

func TestCalculateSuccess(t *testing.T) {
	cases := []struct {
		op   string
		body string
		want float64
	}{
		{op: "add", body: `{"operands": [2, 3]}`, want: 5},
		{op: "add", body: `{"operands": [1, 2, 3, 4]}`, want: 10},
		{op: "add", body: `{"operands": [-1.5, 0.25]}`, want: -1.25},
		{op: "subtract", body: `{"operands": [20, 5, 3]}`, want: 12},
		{op: "multiply", body: `{"operands": [2, 3, 4]}`, want: 24},
		{op: "divide", body: `{"operands": [5, 2]}`, want: 2.5},
		{op: "divide", body: `{"operands": [100, 5, 2]}`, want: 10},
		{op: "divide", body: `{"operands": [0, 5]}`, want: 0},
		{op: "power", body: `{"operands": [2, 10]}`, want: 1024},
		{op: "sqrt", body: `{"operands": [16]}`, want: 4},
		{op: "percentage", body: `{"operands": [20, 50]}`, want: 10},
		{op: "add", body: `{"operands": [1e2, 0]}`, want: 100}, // exponent notation is valid JSON
	}
	for _, tc := range cases {
		t.Run(tc.op+" "+tc.body, func(t *testing.T) {
			rec := serve(t, http.MethodPost, "/api/v1/"+tc.op, tc.body, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
			}
			got := decode[successBody](t, rec)
			if got.Operation != tc.op || got.Result != tc.want {
				t.Fatalf("body = %+v, want {Operation:%s Result:%v}", got, tc.op, tc.want)
			}
		})
	}
}

func TestAcceptsMaximumOperandCount(t *testing.T) {
	body := `{"operands": [` + strings.TrimSuffix(strings.Repeat("1,", 100), ",") + `]}`
	rec := serve(t, http.MethodPost, "/api/v1/add", body, nil)
	if rec.Code != http.StatusOK || decode[successBody](t, rec).Result != 100 {
		t.Fatalf("status = %d body=%s, want 200 with result 100", rec.Code, rec.Body.String())
	}
}

func TestErrors(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantCode   string
		wantAllow  string
	}{
		// 422: valid request, undefined math
		{"division by zero", "POST", "/api/v1/divide", `{"operands": [1, 0]}`, 422, "DIVISION_BY_ZERO", ""},
		{"division by zero later", "POST", "/api/v1/divide", `{"operands": [8, 2, 0]}`, 422, "DIVISION_BY_ZERO", ""},
		{"sqrt of negative", "POST", "/api/v1/sqrt", `{"operands": [-9]}`, 422, "NEGATIVE_SQRT", ""},
		{"multiply overflow", "POST", "/api/v1/multiply", `{"operands": [1e308, 10]}`, 422, "NON_FINITE_RESULT", ""},
		{"power NaN", "POST", "/api/v1/power", `{"operands": [-8, 0.5]}`, 422, "NON_FINITE_RESULT", ""},

		// 400: operands field missing
		{"missing operands", "POST", "/api/v1/add", `{}`, 400, "MISSING_OPERANDS", ""},
		{"null operands", "POST", "/api/v1/add", `{"operands": null}`, 400, "MISSING_OPERANDS", ""},

		// 400: wrong number of operands
		{"empty list", "POST", "/api/v1/add", `{"operands": []}`, 400, "INVALID_OPERAND_COUNT", ""},
		{"one operand for add", "POST", "/api/v1/add", `{"operands": [1]}`, 400, "INVALID_OPERAND_COUNT", ""},
		{"three operands for power", "POST", "/api/v1/power", `{"operands": [2, 3, 4]}`, 400, "INVALID_OPERAND_COUNT", ""},
		{"two operands for sqrt", "POST", "/api/v1/sqrt", `{"operands": [4, 2]}`, 400, "INVALID_OPERAND_COUNT", ""},
		{"one operand for percentage", "POST", "/api/v1/percentage", `{"operands": [10]}`, 400, "INVALID_OPERAND_COUNT", ""},

		// 400: an element is not a number
		{"string operand", "POST", "/api/v1/add", `{"operands": ["abc", 1]}`, 400, "INVALID_OPERAND", ""},
		{"numeric string", "POST", "/api/v1/add", `{"operands": [1, "5"]}`, 400, "INVALID_OPERAND", ""},
		{"boolean operand", "POST", "/api/v1/add", `{"operands": [true, 1]}`, 400, "INVALID_OPERAND", ""},
		{"null operand", "POST", "/api/v1/add", `{"operands": [1, null]}`, 400, "INVALID_OPERAND", ""},
		{"nested array", "POST", "/api/v1/add", `{"operands": [1, [2]]}`, 400, "INVALID_OPERAND", ""},
		{"out of float64 range", "POST", "/api/v1/add", `{"operands": [1e400, 1]}`, 400, "INVALID_OPERAND", ""},

		// 400: malformed body
		{"operands not an array", "POST", "/api/v1/add", `{"operands": 5}`, 400, "INVALID_JSON", ""},
		{"old a/b format", "POST", "/api/v1/add", `{"a": 1, "b": 2}`, 400, "INVALID_JSON", ""},
		{"empty body", "POST", "/api/v1/add", ``, 400, "INVALID_JSON", ""},
		{"truncated JSON", "POST", "/api/v1/add", `{"operands": [1,`, 400, "INVALID_JSON", ""},
		{"syntax error", "POST", "/api/v1/add", `{"operands": [1 2]}`, 400, "INVALID_JSON", ""},
		{"unknown field", "POST", "/api/v1/add", `{"operands": [1, 2], "c": 3}`, 400, "INVALID_JSON", ""},
		{"array body", "POST", "/api/v1/add", `[1, 2]`, 400, "INVALID_JSON", ""},
		{"trailing data", "POST", "/api/v1/add", `{"operands": [1, 2]}{}`, 400, "INVALID_JSON", ""},
		{"not JSON at all", "POST", "/api/v1/add", `a=1&b=2`, 400, "INVALID_JSON", ""},

		// 404: unknown operation / route
		{"unknown operation", "POST", "/api/v1/modulo", `{"operands": [1, 2]}`, 404, "UNKNOWN_OPERATION", ""},
		{"operation is case-sensitive", "POST", "/api/v1/ADD", `{"operands": [1, 2]}`, 404, "UNKNOWN_OPERATION", ""},
		{"unknown path", "GET", "/nope", ``, 404, "NOT_FOUND", ""},
		{"extra path segment", "POST", "/api/v1/add/extra", `{"operands": [1, 2]}`, 404, "NOT_FOUND", ""},
		{"root", "GET", "/", ``, 404, "NOT_FOUND", ""},

		// 405: wrong method on a known path
		{"GET on operation", "GET", "/api/v1/add", ``, 405, "METHOD_NOT_ALLOWED", "POST"},
		{"DELETE on operation", "DELETE", "/api/v1/add", ``, 405, "METHOD_NOT_ALLOWED", "POST"},
		{"POST on health", "POST", "/health", ``, 405, "METHOD_NOT_ALLOWED", "GET, HEAD"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, tc.method, tc.path, tc.body, nil)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			got := decode[errorBody](t, rec)
			if got.Error.Code != tc.wantCode {
				t.Fatalf("code = %q, want %q", got.Error.Code, tc.wantCode)
			}
			if got.Error.Message == "" {
				t.Fatal("error message must not be empty")
			}
			if allow := rec.Header().Get("Allow"); allow != tc.wantAllow {
				t.Fatalf("Allow = %q, want %q", allow, tc.wantAllow)
			}
		})
	}
}

func TestRejectsTooManyOperands(t *testing.T) {
	body := `{"operands": [` + strings.TrimSuffix(strings.Repeat("1,", 101), ",") + `]}`
	rec := serve(t, http.MethodPost, "/api/v1/add", body, nil)
	got := decode[errorBody](t, rec)
	if rec.Code != http.StatusBadRequest || got.Error.Code != "INVALID_OPERAND_COUNT" {
		t.Fatalf("status = %d code = %q, want 400 INVALID_OPERAND_COUNT", rec.Code, got.Error.Code)
	}
}

func TestErrorMessagesAreHelpful(t *testing.T) {
	cases := []struct {
		path, body, wantSubstring string
	}{
		{"/api/v1/add", `{}`, `"operands" is required`},
		{"/api/v1/add", `{"operands": [1, 2, "x"]}`, `operands[2] must be a valid number`},
		{"/api/v1/add", `{"operands": 5}`, `"operands" must be an array of numbers`},
		{"/api/v1/add", `{"operands": [1]}`, `takes between 2 and 100 operands, got 1`},
		{"/api/v1/sqrt", `{"operands": [4, 9]}`, `takes exactly 1 operand, got 2`},
		{"/api/v1/add", `{"operands": [1, 2], "c": 3}`, `unknown field "c"`},
		{"/api/v1/modulo", `{"operands": [1, 2]}`, `"modulo"`},
		{"/api/v1/divide", `{"operands": [8, 2, 0]}`, "operands[2] is zero"},
	}
	for _, tc := range cases {
		t.Run(tc.wantSubstring, func(t *testing.T) {
			got := decode[errorBody](t, serve(t, http.MethodPost, tc.path, tc.body, nil))
			if !strings.Contains(got.Error.Message, tc.wantSubstring) {
				t.Fatalf("message = %q, want it to contain %q", got.Error.Message, tc.wantSubstring)
			}
		})
	}
}

func TestBodyTooLarge(t *testing.T) {
	body := `{"operands": [1, 2` + strings.Repeat(" ", 1<<20) + `]}`
	rec := serve(t, http.MethodPost, "/api/v1/add", body, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	got := decode[errorBody](t, rec)
	if got.Error.Code != "INVALID_JSON" || !strings.Contains(got.Error.Message, "must not exceed") {
		t.Fatalf("error = %+v, want INVALID_JSON about body size", got.Error)
	}
}

func TestCORS(t *testing.T) {
	const okBody = `{"operands": [1, 2]}`
	preflight := func(origin string) map[string]string {
		return map[string]string{"Origin": origin, "Access-Control-Request-Method": "POST", "Access-Control-Request-Headers": "content-type"}
	}
	cases := []struct {
		name        string
		method      string
		path        string
		body        string
		headers     map[string]string
		wantStatus  int
		wantOrigin  string
		wantMethods string
	}{
		{"preflight from allowed origin", "OPTIONS", "/api/v1/add", "", preflight(testOrigin), 204, testOrigin, "GET, POST, OPTIONS"},
		{"preflight from other origin", "OPTIONS", "/api/v1/add", "", preflight("http://evil.example"), 204, "", ""},
		{"POST from allowed origin", "POST", "/api/v1/add", okBody, map[string]string{"Origin": testOrigin}, 200, testOrigin, ""},
		{"error response keeps CORS header", "POST", "/api/v1/divide", `{"operands": [1, 0]}`, map[string]string{"Origin": testOrigin}, 422, testOrigin, ""},
		{"POST from other origin", "POST", "/api/v1/add", okBody, map[string]string{"Origin": "http://evil.example"}, 200, "", ""},
		{"no Origin header (curl)", "POST", "/api/v1/add", okBody, nil, 200, "", ""},
		{"plain OPTIONS is not a preflight", "OPTIONS", "/api/v1/add", "", nil, 405, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, tc.method, tc.path, tc.body, tc.headers)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.wantOrigin {
				t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, tc.wantOrigin)
			}
			if got := rec.Header().Get("Access-Control-Allow-Methods"); got != tc.wantMethods {
				t.Fatalf("Access-Control-Allow-Methods = %q, want %q", got, tc.wantMethods)
			}
			if tc.headers["Origin"] != "" && rec.Header().Get("Vary") != "Origin" {
				t.Fatalf("Vary = %q, want Origin", rec.Header().Get("Vary"))
			}
		})
	}
}
