package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Takizawa747/MyriS/backend/internal/store"
)

type fakeDB struct {
	err error
}

func (f fakeDB) Ping(context.Context) error { return f.err }

var requestIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// newTestAPI returns the API handler and the buffer its log goes to.
func newTestAPI(t *testing.T, db Pinger) (http.Handler, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return New(Options{Version: "1.2.3-test", Logger: logger, DB: db}), &buf
}

func serve(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// checkCommonHeaders checks the headers every response must carry.
func checkCommonHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	want := map[string]string{
		"Content-Type":            "application/json; charset=utf-8",
		"Cache-Control":           "no-store",
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
	}
	for name, value := range want {
		if got := rec.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if id := rec.Header().Get("X-Request-Id"); !requestIDPattern.MatchString(id) {
		t.Errorf("X-Request-Id = %q, want 32 lowercase hex digits", id)
	}
}

// checkError checks that rec is the error response {"error": code,
// "request_id": ...} with the given status, and nothing more.
func checkError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	checkCommonHeaders(t, rec)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q is not JSON: %v", rec.Body.String(), err)
	}
	if len(body) != 2 || body["error"] != code || body["request_id"] != rec.Header().Get("X-Request-Id") {
		t.Errorf("body = %s, want exactly {\"error\":%q,\"request_id\":<X-Request-Id>}", rec.Body.String(), code)
	}
}

func TestHealth(t *testing.T) {
	h, _ := newTestAPI(t, fakeDB{})
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/myris/api/v1/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}
	checkCommonHeaders(t, rec)
	if got, want := rec.Body.String(), `{"status":"ok","version":"1.2.3-test"}`+"\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestHealthIgnoresQuery(t *testing.T) {
	h, _ := newTestAPI(t, fakeDB{})
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/myris/api/v1/health?verbose=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestHealthHead(t *testing.T) {
	h, _ := newTestAPI(t, fakeDB{})
	rec := serve(h, httptest.NewRequest(http.MethodHead, "/myris/api/v1/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	checkCommonHeaders(t, rec)
}

func TestHealthDatabaseDown(t *testing.T) {
	h, logs := newTestAPI(t, fakeDB{err: errors.New("disk on fire")})
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/myris/api/v1/health", nil))
	checkError(t, rec, http.StatusServiceUnavailable, "unavailable")
	if strings.Contains(rec.Body.String(), "disk on fire") {
		t.Error("response leaks the internal error")
	}
	if !strings.Contains(logs.String(), "disk on fire") {
		t.Error("the internal error is not logged")
	}
}

func TestHealthClosedStore(t *testing.T) {
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "myris.db"))
	if err != nil {
		t.Fatal(err)
	}
	h, _ := newTestAPI(t, st)
	if rec := serve(h, httptest.NewRequest(http.MethodGet, "/myris/api/v1/health", nil)); rec.Code != http.StatusOK {
		t.Fatalf("open store: status = %d, want 200", rec.Code)
	}
	st.Close()
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/myris/api/v1/health", nil))
	checkError(t, rec, http.StatusServiceUnavailable, "unavailable")
}

type deadlineDB struct {
	deadline time.Duration
}

func (d *deadlineDB) Ping(ctx context.Context) error {
	if dl, ok := ctx.Deadline(); ok {
		d.deadline = time.Until(dl)
	}
	return context.DeadlineExceeded
}

func TestHealthPingHasDeadline(t *testing.T) {
	db := &deadlineDB{}
	h, _ := newTestAPI(t, db)
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/myris/api/v1/health", nil))
	checkError(t, rec, http.StatusServiceUnavailable, "unavailable")
	if db.deadline <= 0 || db.deadline > time.Second {
		t.Errorf("ping deadline = %v, want at most 1s", db.deadline)
	}
}

func TestUnknownPathsAreNotFound(t *testing.T) {
	h, _ := newTestAPI(t, fakeDB{})
	paths := []string{
		"/",
		"/admin",
		"/admin/",
		"/admin/login",
		"/favicon.ico",
		"/myris",
		"/myris/",
		"/myris/api",
		"/myris/api/",
		"/myris/api/admin",
		"/myris/api/v1",
		"/myris/api/v2/health",
		"/myris/api/root",
		"/myris/api/root/v1",
		"/myris/api/root/v2/keys",
		"/MYRIS/api/v1/health",
		// Not in canonical form: never cleaned or redirected.
		"/myris/api/v1/",
		"/myris/api/root/v1/",
		"/myris/api/v1/health/",
		"/myris/api/v1//health",
		"/myris/api/v1/./health",
		"/myris/api/v1/x/../health",
		"/myris/api/v1/../root/v1/keys",
		"//myris/api/v1/health",
		"/myris/api/v1/he%6Clth",
		"/myris/api/v1%2Fhealth",
		"/myris/api/root%2Fv1/keys",
	}
	for _, p := range paths {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			rec := serve(h, httptest.NewRequest(method, p, nil))
			if rec.Code != http.StatusNotFound {
				t.Errorf("%s %s: status = %d, want 404", method, p, rec.Code)
				continue
			}
			checkError(t, rec, http.StatusNotFound, "not_found")
		}
	}
}

func TestWrongMethodIsNotAllowed(t *testing.T) {
	h, _ := newTestAPI(t, fakeDB{})
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions, http.MethodTrace, "PROPFIND"} {
		rec := serve(h, httptest.NewRequest(method, "/myris/api/v1/health", nil))
		checkError(t, rec, http.StatusMethodNotAllowed, "method_not_allowed")
		if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
			t.Errorf("%s: Allow = %q, want %q", method, got, "GET, HEAD")
		}
	}
}

func TestAuthPlaceholdersDenyEverything(t *testing.T) {
	h, _ := newTestAPI(t, fakeDB{})
	paths := []string{
		"/myris/api/v1/device",
		"/myris/api/v1/device/deactivate",
		"/myris/api/v1/activation/redeem",
		"/myris/api/v1/manifests/modules",
		"/myris/api/v1/healthz",
		"/myris/api/v1/admin",
		"/myris/api/root/v1/keys",
		"/myris/api/root/v1/devices/123/revoke",
		"/myris/api/root/v1/health",
		"/myris/api/root/v1/admin",
	}
	headers := []map[string]string{
		nil,
		{"Authorization": "Bearer placeholder"},
		{"Authorization": "Basic placeholder"},
		{"Cookie": "session=placeholder"},
	}
	for _, p := range paths {
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions} {
			for _, hdr := range headers {
				req := httptest.NewRequest(method, p, strings.NewReader(`{}`))
				for k, v := range hdr {
					req.Header.Set(k, v)
				}
				rec := serve(h, req)
				if rec.Code != http.StatusUnauthorized {
					t.Errorf("%s %s %v: status = %d, want 401", method, p, hdr, rec.Code)
					continue
				}
				checkError(t, rec, http.StatusUnauthorized, "auth_required")
				if got := rec.Header().Get("WWW-Authenticate"); got != "Bearer" {
					t.Errorf("%s %s: WWW-Authenticate = %q, want Bearer", method, p, got)
				}
			}
		}
	}
}

// The guards are placeholders that deny everything: they must never call
// the handler behind them.
func TestGuardsNeverCallNext(t *testing.T) {
	var deviceCalled, rootCalled bool
	device := requireDevice(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { deviceCalled = true }))
	root := requireRoot(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { rootCalled = true }))
	for _, h := range []http.Handler{device, root} {
		rec := serve(observe(slog.New(slog.DiscardHandler), secureHeaders(h)), httptest.NewRequest(http.MethodGet, "/myris/api/v1/device", nil))
		checkError(t, rec, http.StatusUnauthorized, "auth_required")
	}
	if deviceCalled || rootCalled {
		t.Fatal("a placeholder guard let a request through")
	}
}

func TestNewRequiresDB(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New without a DB did not panic")
		}
	}()
	New(Options{})
}

func TestNilLoggerDiscards(t *testing.T) {
	h := New(Options{Version: "dev", DB: fakeDB{}})
	if rec := serve(h, httptest.NewRequest(http.MethodGet, "/myris/api/v1/health", nil)); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestErrorCodes(t *testing.T) {
	// The codes are part of the API contract; changing one breaks clients.
	want := map[apiError][2]any{
		errBadRequest:        {400, "bad_request"},
		errAuthRequired:      {401, "auth_required"},
		errTokenExpired:      {401, "token_expired"},
		errDeviceRevoked:     {401, "device_revoked"},
		errActivationFailed:  {403, "activation_failed"},
		errForbidden:         {403, "forbidden"},
		errFreshAuthRequired: {403, "fresh_auth_required"},
		errNotFound:          {404, "not_found"},
		errMethodNotAllowed:  {405, "method_not_allowed"},
		errTooLarge:          {413, "too_large"},
		errRateLimited:       {429, "rate_limited"},
		errQuotaExceeded:     {429, "quota_exceeded"},
		errInternal:          {500, "internal"},
		errUnavailable:       {503, "unavailable"},
		errMaintenance:       {503, "maintenance"},
		errAIUnavailable:     {503, "ai_unavailable"},
	}
	if len(want) != 16 {
		t.Fatalf("%d distinct error values, want 16", len(want))
	}
	for e, w := range want {
		if e.status != w[0] || e.code != w[1] {
			t.Errorf("error %+v, want status %v and code %v", e, w[0], w[1])
		}
	}
}

func TestErrorBodyShape(t *testing.T) {
	h, _ := newTestAPI(t, fakeDB{})
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/nowhere", nil))
	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"error":"not_found","request_id":"` + rec.Header().Get("X-Request-Id") + `"}` + "\n"
	if string(body) != want {
		t.Fatalf("body = %q, want %q", body, want)
	}
}
