package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

// requestState is per-request data that the middleware and the router share
// through the request context.
type requestState struct {
	id    string
	route string // route pattern for the access log, never the raw path
}

type stateKey struct{}

// routeUnmatched is the access log route of requests that matched no route.
const routeUnmatched = "unmatched"

func stateFrom(ctx context.Context) *requestState {
	st, _ := ctx.Value(stateKey{}).(*requestState)
	return st
}

// requestID returns the ID of the request that ctx belongs to.
func requestID(ctx context.Context) string {
	if st := stateFrom(ctx); st != nil {
		return st.id
	}
	return ""
}

// setRoute records the pattern that matched r, for the access log.
func setRoute(r *http.Request, route string) {
	if st := stateFrom(r.Context()); st != nil {
		st.route = route
	}
}

// newRequestID returns 16 random bytes in hex.
func newRequestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // never returns an error; it crashes the program instead
	return hex.EncodeToString(b[:])
}

// observe gives every request a fresh ID, recovers from panics with
// 500 internal, and writes one access log line per request.
//
// The ID is sent back in X-Request-Id. A client-supplied X-Request-Id is
// ignored, so clients cannot forge or collide IDs in the log.
//
// The access log records the time, method, route pattern, status, duration
// and request ID, and nothing else: no client IP addresses, headers, query
// strings, bodies or tokens.
func observe(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		st := &requestState{id: newRequestID(), route: routeUnmatched}
		w.Header().Set("X-Request-Id", st.id)
		r = r.WithContext(context.WithValue(r.Context(), stateKey{}, st))
		sw := &statusWriter{ResponseWriter: w}

		defer func() {
			v := recover()
			abort := v == http.ErrAbortHandler
			if v != nil && !abort {
				log.LogAttrs(r.Context(), slog.LevelError, "panic",
					slog.String("request_id", st.id),
					slog.String("panic", fmt.Sprint(v)),
					slog.String("stack", string(debug.Stack())),
				)
				if sw.status == 0 {
					writeError(sw, r, errInternal)
				} else {
					// The response has started and cannot become a 500 any
					// more. Abort it rather than let it end as if complete.
					abort = true
				}
			}
			status := sw.status
			if status == 0 {
				status = http.StatusOK // nothing written: net/http sends 200
			}
			log.LogAttrs(r.Context(), slog.LevelInfo, "request",
				slog.String("method", logMethod(r.Method)),
				slog.String("route", st.route),
				slog.Int("status", status),
				slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
				slog.String("request_id", st.id),
			)
			if abort {
				// net/http closes the connection without logging.
				panic(http.ErrAbortHandler)
			}
		}()
		next.ServeHTTP(sw, r)
	})
}

// logMethod returns the method for the access log. The method is client
// input, so anything but a standard method is logged as "OTHER".
func logMethod(m string) string {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodOptions, http.MethodConnect, http.MethodTrace:
		return m
	}
	return "OTHER"
}

// statusWriter records the status code of the response.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 && code >= 200 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// secureHeaders sets the headers that every response carries. The API only
// sends JSON, and nothing it sends may be cached, sniffed as another type,
// or rendered in a frame.
func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Type", contentTypeJSON)
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// maxBody limits request bodies to limit bytes. A request that declares a
// larger Content-Length gets 413 too_large at once. A longer body without a
// declared length makes reads fail with *http.MaxBytesError, which
// decodeJSON turns into 413 too_large as well.
func maxBody(limit int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > limit {
			writeError(w, r, errTooLarge)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

// requireDevice passes on only requests with a valid device session.
func requireDevice(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !validDeviceSession(r) {
			denyUnauthenticated(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// validDeviceSession reports whether r carries a valid device session token.
// Device sessions are not implemented yet, so no request does: the device
// API is deny-by-default until they are.
func validDeviceSession(*http.Request) bool {
	return false
}

// requireRoot passes on only requests with a valid root (administration)
// session. It is separate from requireDevice: a device token must never
// open the root API, and a root token must never open the device API.
func requireRoot(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !validRootSession(r) {
			denyUnauthenticated(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// validRootSession reports whether r carries a valid root session token.
// Root sessions are not implemented yet, so no request does: the root API
// is deny-by-default until they are.
func validRootSession(*http.Request) bool {
	return false
}

func denyUnauthenticated(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, r, errAuthRequired)
}
