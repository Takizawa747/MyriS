package httpapi

import (
	"net/http"
	"slices"
	"strings"
)

// Request body limits. Every route gets defaultBodyLimit unless it is
// registered with handleLarge.
const (
	defaultBodyLimit = 4 << 10  // 4 KiB
	largeBodyLimit   = 16 << 10 // 16 KiB
)

// router dispatches requests with http.ServeMux patterns ("GET /path",
// "/path/{name}"), but answers in JSON: a path that is not registered gets
// 404 not_found, and a registered path with the wrong method gets
// 405 method_not_allowed with an Allow header.
//
// Only exact paths can be registered. A pattern that ends in "/" or in a
// {name...} wildcard would match a whole subtree, and ServeMux would answer
// some requests with redirects.
type router struct {
	mux     *http.ServeMux
	methods map[string][]string // path -> registered methods
}

func newRouter() *router {
	return &router{mux: http.NewServeMux(), methods: make(map[string][]string)}
}

// handle registers h for method and path. Request bodies are limited to
// defaultBodyLimit.
func (rt *router) handle(method, path string, h http.Handler) {
	rt.register(method, path, defaultBodyLimit, h)
}

// handleLarge registers h like handle, but allows bodies up to
// largeBodyLimit. Use it only for routes that accept larger documents.
func (rt *router) handleLarge(method, path string, h http.Handler) {
	rt.register(method, path, largeBodyLimit, h)
}

func (rt *router) register(method, path string, limit int64, h http.Handler) {
	if !strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") || strings.HasSuffix(path, "...}") {
		panic("httpapi: route path must be exact: " + path)
	}
	rt.mux.Handle(method+" "+path, maxBody(limit, h))
	if _, ok := rt.methods[path]; !ok {
		// Without a method, this pattern matches every request for path
		// that the method-specific patterns do not.
		rt.mux.Handle(path, rt.methodNotAllowed(path))
	}
	rt.methods[path] = append(rt.methods[path], method)
}

func (rt *router) methodNotAllowed(path string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods := slices.Clone(rt.methods[path])
		// ServeMux serves HEAD with the GET handler.
		if slices.Contains(methods, http.MethodGet) && !slices.Contains(methods, http.MethodHead) {
			methods = append(methods, http.MethodHead)
		}
		slices.Sort(methods)
		w.Header().Set("Allow", strings.Join(methods, ", "))
		writeError(w, r, errMethodNotAllowed)
	})
}

// serve handles r if one of the router's paths matches it, and reports
// whether it did.
func (rt *router) serve(w http.ResponseWriter, r *http.Request) bool {
	_, pattern := rt.mux.Handler(r)
	if pattern == "" {
		return false
	}
	setRoute(r, pattern)
	rt.mux.ServeHTTP(w, r)
	return true
}

// ServeHTTP serves r, or answers 404 not_found if no path matches.
func (rt *router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !rt.serve(w, r) {
		writeError(w, r, errNotFound)
	}
}
