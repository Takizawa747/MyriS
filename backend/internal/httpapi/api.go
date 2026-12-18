// Package httpapi implements the MyriS HTTP API: routing, middleware, JSON
// helpers and error responses.
//
// Every path of the API is under /myris/api/:
//
//	/myris/api/v1/health     public
//	/myris/api/v1/...        device API: every other path under /myris/api/v1/
//	/myris/api/root/v1/...   root (administration) API
//
// Public routes are matched first. Every other request under /myris/api/v1/
// goes through device authentication, and every request under
// /myris/api/root/v1/ through root authentication, before any routing
// happens, so unauthenticated clients cannot probe which routes exist. Both
// deny every request for now (401 auth_required). Any other path, including
// one that is not in canonical form, gets 404 not_found.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"
)

const (
	devicePrefix = "/myris/api/v1/"
	rootPrefix   = "/myris/api/root/v1/"
	healthPath   = "/myris/api/v1/health"
)

// healthTimeout bounds the database check of the health endpoint.
const healthTimeout = time.Second

// Pinger reports whether the database answers.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Options configures the API handler.
type Options struct {
	Version string       // reported by the health endpoint
	Logger  *slog.Logger // access and error log; nil discards
	DB      Pinger       // required
}

type api struct {
	version string
	log     *slog.Logger
	db      Pinger

	public *router      // routes that need no authentication
	device http.Handler // device API behind requireDevice
	root   http.Handler // root API behind requireRoot
}

// New returns the handler for the whole API.
func New(opts Options) http.Handler {
	if opts.DB == nil {
		panic("httpapi: Options.DB is required")
	}
	a := &api{version: opts.Version, log: opts.Logger, db: opts.DB}
	if a.log == nil {
		a.log = slog.New(slog.DiscardHandler)
	}

	a.public = newRouter()
	a.public.handle(http.MethodGet, healthPath, http.HandlerFunc(a.health))

	// No device or root routes exist yet; the routers are where they will go.
	a.device = requireDevice(newRouter())
	a.root = requireRoot(newRouter())

	return observe(a.log, secureHeaders(http.HandlerFunc(a.dispatch)))
}

func (a *api) dispatch(w http.ResponseWriter, r *http.Request) {
	if !canonicalPath(r) {
		writeError(w, r, errNotFound)
		return
	}
	if a.public.serve(w, r) {
		return
	}
	switch p := r.URL.Path; {
	case strings.HasPrefix(p, rootPrefix):
		setRoute(r, rootPrefix)
		a.root.ServeHTTP(w, r)
	case strings.HasPrefix(p, devicePrefix):
		setRoute(r, devicePrefix)
		a.device.ServeHTTP(w, r)
	default:
		writeError(w, r, errNotFound)
	}
}

// canonicalPath reports whether the path of r is in canonical form: rooted,
// without "." or ".." elements, repeated or trailing slashes, and without
// percent-escapes that decode to something else (such as %2F). Requests
// with other paths are answered with 404 instead of being cleaned or
// redirected, so the authentication checks and the routers always look at
// the same path.
func canonicalPath(r *http.Request) bool {
	p := r.URL.Path
	return strings.HasPrefix(p, "/") && path.Clean(p) == p && r.URL.RawPath == ""
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
	defer cancel()
	if err := a.db.Ping(ctx); err != nil {
		a.log.LogAttrs(r.Context(), slog.LevelWarn, "health check: database did not answer",
			slog.String("request_id", requestID(r.Context())),
			slog.String("error", err.Error()),
		)
		writeError(w, r, errUnavailable)
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok", Version: a.version})
}
