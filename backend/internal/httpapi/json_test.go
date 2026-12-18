package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sample struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// decodeTestAPI serves two POST routes that decode a sample and echo it:
// /small with the default body limit and /large with the large one.
func decodeTestAPI() http.Handler {
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var s sample
		if !decodeJSON(w, r, &s) {
			return
		}
		writeJSON(w, http.StatusOK, s)
	})
	rt := newRouter()
	rt.handle(http.MethodPost, "/small", echo)
	rt.handleLarge(http.MethodPost, "/large", echo)
	return observe(slog.New(slog.DiscardHandler), secureHeaders(rt))
}

// padded returns a valid sample document of exactly n bytes.
func padded(n int) string {
	doc := `{"name":"","count":1}`
	return `{"name":"` + strings.Repeat("a", n-len(doc)) + `","count":1}`
}

func post(h http.Handler, target, body string, knownLength bool) *httptest.ResponseRecorder {
	var r io.Reader = strings.NewReader(body)
	if !knownLength {
		r = io.MultiReader(r) // hides the length: sent as chunked
	}
	req := httptest.NewRequest(http.MethodPost, target, r)
	if !knownLength {
		req.ContentLength = -1
	}
	return serve(h, req)
}

func TestDecodeJSONAccepts(t *testing.T) {
	h := decodeTestAPI()
	for _, body := range []string{
		`{"name":"x","count":2}`,
		`{"name":"x"}`,
		`{}`,
		" \n\t{\"count\":3}\r\n ",
		padded(defaultBodyLimit),
	} {
		rec := post(h, "/small", body, true)
		if rec.Code != http.StatusOK {
			t.Errorf("body %.40q: status = %d, want 200; response %s", body, rec.Code, rec.Body)
		}
	}
}

func TestDecodeJSONRejectsBadRequests(t *testing.T) {
	h := decodeTestAPI()
	for _, body := range []string{
		``,
		` `,
		`{`,
		`{"name":"x",}`,
		`{"name":"x","extra":1}`,
		`{"name":"x","nested":{"a":1}}`,
		`{"name":1}`,
		`{"count":"2"}`,
		`{"count":1.5}`,
		`[]`,
		`"text"`,
		`{"name":"x"}{"name":"y"}`,
		`{"name":"x"} {}`,
		`{"name":"x"}}`,
		`{"name":"x"}]`,
		`{"name":"x"} trailing`,
		`{"name":"x"}x`,
	} {
		rec := post(h, "/small", body, true)
		checkError(t, rec, http.StatusBadRequest, "bad_request")
	}
}

func TestBodyLimitDeclaredLength(t *testing.T) {
	h := decodeTestAPI()
	checkError(t, post(h, "/small", padded(defaultBodyLimit+1), true), http.StatusRequestEntityTooLarge, "too_large")
	if rec := post(h, "/large", padded(defaultBodyLimit+1), true); rec.Code != http.StatusOK {
		t.Errorf("large route, %d bytes: status = %d, want 200", defaultBodyLimit+1, rec.Code)
	}
	if rec := post(h, "/large", padded(largeBodyLimit), true); rec.Code != http.StatusOK {
		t.Errorf("large route, %d bytes: status = %d, want 200", largeBodyLimit, rec.Code)
	}
	checkError(t, post(h, "/large", padded(largeBodyLimit+1), true), http.StatusRequestEntityTooLarge, "too_large")
}

// Without a declared length the limit applies while the body is read.
func TestBodyLimitStreamed(t *testing.T) {
	h := decodeTestAPI()
	if rec := post(h, "/small", padded(defaultBodyLimit), false); rec.Code != http.StatusOK {
		t.Errorf("small route, %d bytes streamed: status = %d, want 200", defaultBodyLimit, rec.Code)
	}
	checkError(t, post(h, "/small", padded(defaultBodyLimit+1), false), http.StatusRequestEntityTooLarge, "too_large")
	// Trailing white space counts towards the limit too.
	checkError(t, post(h, "/small", `{"name":"x"}`+strings.Repeat(" ", defaultBodyLimit), false), http.StatusRequestEntityTooLarge, "too_large")
	checkError(t, post(h, "/large", padded(largeBodyLimit+1), false), http.StatusRequestEntityTooLarge, "too_large")
}

// decodeJSON caps the body on its own when a handler is mounted outside the
// router.
func TestDecodeJSONBackstop(t *testing.T) {
	h := observe(slog.New(slog.DiscardHandler), secureHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var s sample
		if decodeJSON(w, r, &s) {
			writeJSON(w, http.StatusOK, s)
		}
	})))
	checkError(t, post(h, "/", padded(largeBodyLimit+1), false), http.StatusRequestEntityTooLarge, "too_large")
}

func TestRouterRejectsSubtreePatterns(t *testing.T) {
	for _, p := range []string{"/myris/api/v1/", "/files/{path...}", "relative"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("handle(%q) did not panic", p)
				}
			}()
			newRouter().handle(http.MethodGet, p, http.NotFoundHandler())
		}()
	}
}

func TestRouterAllowHeaderListsEveryMethod(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, struct{}{}) })
	rt := newRouter()
	rt.handle(http.MethodPut, "/policy", ok)
	rt.handle(http.MethodGet, "/policy", ok)
	rt.handle(http.MethodPost, "/items/{id}", ok)
	h := observe(slog.New(slog.DiscardHandler), secureHeaders(rt))

	rec := serve(h, httptest.NewRequest(http.MethodDelete, "/policy", nil))
	checkError(t, rec, http.StatusMethodNotAllowed, "method_not_allowed")
	if got := rec.Header().Get("Allow"); got != "GET, HEAD, PUT" {
		t.Errorf("Allow = %q, want %q", got, "GET, HEAD, PUT")
	}
	rec = serve(h, httptest.NewRequest(http.MethodGet, "/items/7", nil))
	checkError(t, rec, http.StatusMethodNotAllowed, "method_not_allowed")
	if got := rec.Header().Get("Allow"); got != "POST" {
		t.Errorf("Allow = %q, want POST", got)
	}
	if rec := serve(h, httptest.NewRequest(http.MethodPost, "/items/7", nil)); rec.Code != http.StatusOK {
		t.Errorf("POST /items/7: status = %d, want 200", rec.Code)
	}
	checkError(t, serve(h, httptest.NewRequest(http.MethodGet, "/items", nil)), http.StatusNotFound, "not_found")
}
