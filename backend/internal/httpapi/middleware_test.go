package httpapi

import (
	"bufio"
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// logLines parses the JSON log lines in buf.
func logLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var lines []map[string]any
	sc := bufio.NewScanner(bytes.NewReader(buf.Bytes()))
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("log line %q is not JSON: %v", sc.Text(), err)
		}
		lines = append(lines, m)
	}
	return lines
}

func accessLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range logLines(t, buf) {
		if l["msg"] == "request" {
			out = append(out, l)
		}
	}
	return out
}

func TestRequestIDsAreUniqueAndFresh(t *testing.T) {
	h, _ := newTestAPI(t, fakeDB{})
	seen := make(map[string]bool)
	for i := range 1000 {
		target := "/myris/api/v1/health"
		if i%2 == 1 {
			target = "/nowhere"
		}
		req := httptest.NewRequest(http.MethodGet, target, nil)
		// Never trusted: the server always makes its own ID.
		req.Header.Set("X-Request-Id", "client-chosen-id")
		rec := serve(h, req)
		id := rec.Header().Get("X-Request-Id")
		if !requestIDPattern.MatchString(id) {
			t.Fatalf("X-Request-Id = %q, want 32 lowercase hex digits", id)
		}
		if seen[id] {
			t.Fatalf("request ID %s was issued twice", id)
		}
		seen[id] = true
	}
}

func TestErrorRequestIDMatchesHeaderAndLog(t *testing.T) {
	h, logs := newTestAPI(t, fakeDB{})
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/nowhere", nil))
	checkError(t, rec, http.StatusNotFound, "not_found")
	lines := accessLines(t, logs)
	if len(lines) != 1 || lines[0]["request_id"] != rec.Header().Get("X-Request-Id") {
		t.Fatalf("access log %v does not carry the request ID %s", lines, rec.Header().Get("X-Request-Id"))
	}
}

func TestAccessLogFields(t *testing.T) {
	h, logs := newTestAPI(t, fakeDB{})
	cases := []struct {
		method, target string
		status         float64
		route          string
	}{
		{http.MethodGet, "/myris/api/v1/health", 200, "GET /myris/api/v1/health"},
		{http.MethodHead, "/myris/api/v1/health", 200, "GET /myris/api/v1/health"},
		{http.MethodPost, "/myris/api/v1/health", 405, "/myris/api/v1/health"},
		{http.MethodGet, "/myris/api/v1/device", 401, "/myris/api/v1/"},
		{http.MethodPost, "/myris/api/root/v1/keys", 401, "/myris/api/root/v1/"},
		{http.MethodGet, "/admin", 404, "unmatched"},
		{"BREW", "/myris/api/v1/device", 401, "/myris/api/v1/"},
	}
	for _, tc := range cases {
		serve(h, httptest.NewRequest(tc.method, tc.target, nil))
	}
	lines := accessLines(t, logs)
	if len(lines) != len(cases) {
		t.Fatalf("%d access log lines, want %d", len(lines), len(cases))
	}
	wantKeys := []string{"duration_ms", "level", "method", "msg", "request_id", "route", "status", "time"}
	for i, tc := range cases {
		l := lines[i]
		var keys []string
		for k := range l {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		if !slices.Equal(keys, wantKeys) {
			t.Errorf("%s %s: log keys = %v, want exactly %v", tc.method, tc.target, keys, wantKeys)
		}
		wantMethod := tc.method
		if tc.method == "BREW" {
			wantMethod = "OTHER"
		}
		if l["method"] != wantMethod || l["route"] != tc.route || l["status"] != tc.status || l["level"] != "INFO" {
			t.Errorf("%s %s: log = %v, want method %s, route %q, status %v", tc.method, tc.target, l, wantMethod, tc.route, tc.status)
		}
		if d, ok := l["duration_ms"].(float64); !ok || d < 0 {
			t.Errorf("%s %s: duration_ms = %v", tc.method, tc.target, l["duration_ms"])
		}
	}
}

// The log must never contain client IP addresses, headers, query strings,
// request bodies, tokens or raw paths.
func TestAccessLogKeepsNoClientData(t *testing.T) {
	h, logs := newTestAPI(t, fakeDB{})
	targets := []string{
		"/myris/api/v1/health?canaryquery=canaryvalue",
		"/myris/api/v1/devices/canarypathsegment?canaryquery=canaryvalue",
		"/myris/api/root/v1/keys/canarypathsegment",
		"/canarypathsegment/admin",
		"/myris/api/v1/health/canarypathsegment/",
	}
	for _, target := range targets {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			req := httptest.NewRequest(method, target, strings.NewReader(`{"canarybody":"canaryvalue"}`))
			req.RemoteAddr = "203.0.113.77:49152"
			req.Header.Set("Authorization", "Bearer canarytoken")
			req.Header.Set("X-Forwarded-For", "198.51.100.23")
			req.Header.Set("X-Real-Ip", "198.51.100.24")
			req.Header.Set("Forwarded", "for=198.51.100.25")
			req.Header.Set("User-Agent", "canaryagent/1.0")
			req.Header.Set("Cookie", "canarycookie=canaryvalue")
			serve(h, req)
		}
	}
	out := logs.String()
	if len(accessLines(t, logs)) != 2*len(targets) {
		t.Fatalf("missing access log lines:\n%s", out)
	}
	for _, leak := range []string{"canary", "203.0.113.77", "49152", "198.51.100", "Bearer", "?"} {
		if strings.Contains(out, leak) {
			t.Errorf("log contains %q:\n%s", leak, out)
		}
	}
}

func TestPanicBecomesInternalError(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	h := observe(logger, secureHeaders(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("something broke")
	})))
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/myris/api/v1/health", nil))
	checkError(t, rec, http.StatusInternalServerError, "internal")
	if strings.Contains(rec.Body.String(), "something broke") || strings.Contains(rec.Body.String(), "goroutine") {
		t.Errorf("response leaks the panic: %s", rec.Body)
	}

	var panicLogged bool
	for _, l := range logLines(t, &buf) {
		if l["msg"] == "panic" && l["level"] == "ERROR" && l["panic"] == "something broke" &&
			strings.Contains(l["stack"].(string), "goroutine") && l["request_id"] == rec.Header().Get("X-Request-Id") {
			panicLogged = true
		}
	}
	if !panicLogged {
		t.Errorf("panic not logged with stack and request ID:\n%s", buf.String())
	}
	lines := accessLines(t, &buf)
	if len(lines) != 1 || lines[0]["status"] != float64(500) {
		t.Errorf("access log = %v, want one line with status 500", lines)
	}
}

func TestPanicAfterResponseStartedAborts(t *testing.T) {
	h := observe(slog.New(slog.DiscardHandler), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		panic("half way")
	}))
	defer func() {
		if v := recover(); v != http.ErrAbortHandler {
			t.Fatalf("recovered %v, want http.ErrAbortHandler", v)
		}
	}()
	serve(h, httptest.NewRequest(http.MethodGet, "/", nil))
	t.Fatal("no panic reached net/http")
}

func TestAbortHandlerPanicPassesThrough(t *testing.T) {
	var buf bytes.Buffer
	h := observe(slog.New(slog.NewJSONHandler(&buf, nil)), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))
	defer func() {
		if v := recover(); v != http.ErrAbortHandler {
			t.Fatalf("recovered %v, want http.ErrAbortHandler", v)
		}
		if strings.Contains(buf.String(), `"msg":"panic"`) {
			t.Error("an intentional abort was logged as a panic")
		}
	}()
	serve(h, httptest.NewRequest(http.MethodGet, "/", nil))
	t.Fatal("http.ErrAbortHandler was swallowed")
}

func TestLogMethod(t *testing.T) {
	for _, m := range []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE"} {
		if got := logMethod(m); got != m {
			t.Errorf("logMethod(%q) = %q", m, got)
		}
	}
	for _, m := range []string{"get", "BREW", "X-SECRET", ""} {
		if got := logMethod(m); got != "OTHER" {
			t.Errorf("logMethod(%q) = %q, want OTHER", m, got)
		}
	}
}

func TestStatusWriterUnwraps(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &statusWriter{ResponseWriter: rec}
	if err := http.NewResponseController(sw).Flush(); err != nil {
		t.Fatalf("Flush through statusWriter: %v", err)
	}
	if !rec.Flushed {
		t.Fatal("Flush did not reach the underlying writer")
	}
}
