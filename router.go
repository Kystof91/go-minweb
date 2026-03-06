package web

import (
	"context"
	"net/http"
	"strings"
)

// Router is an HTTP router on top of net/http with path params and middleware.
type Router struct {
	middleware []func(http.Handler) http.Handler
	routes     []*route
	prefix     string
	notFound   http.Handler
}

type route struct {
	method  string
	pattern string
	parts   []string // split by /
	handler http.Handler
}

// NewRouter returns a new router. Implements http.Handler.
func NewRouter() *Router {
	return &Router{
		middleware: nil,
		routes:     nil,
		prefix:     "",
		notFound:   http.NotFoundHandler(),
	}
}

// Use appends middleware for all routes on this router.
func (r *Router) Use(m ...func(http.Handler) http.Handler) {
	r.middleware = append(r.middleware, m...)
}

// Group defines a group with a path prefix and optional middleware.
func (r *Router) Group(prefix string, fn func(*Router), mw ...func(http.Handler) http.Handler) {
	sub := &Router{
		middleware: append([]func(http.Handler) http.Handler{}, r.middleware...),
		routes:     r.routes,
		prefix:     r.prefix + strings.TrimSuffix(prefix, "/"),
		notFound:   r.notFound,
	}
	sub.middleware = append(sub.middleware, mw...)
	fn(sub)
	r.routes = sub.routes
}

// Route mounts a sub-router under the given path prefix.
func (r *Router) Route(pattern string, fn func(*Router)) {
	sub := &Router{
		middleware: append([]func(http.Handler) http.Handler{}, r.middleware...),
		routes:     nil,
		prefix:     r.prefix + strings.TrimSuffix(pattern, "/"),
		notFound:   r.notFound,
	}
	fn(sub)
	r.routes = append(r.routes, sub.routes...)
}

func (r *Router) addRoute(method, pattern string, h http.Handler) {
	full := r.prefix + pattern
	if full == "" {
		full = "/"
	}
	parts := strings.Split(strings.Trim(full, "/"), "/")
	if full == "/" {
		parts = nil
	}
	r.routes = append(r.routes, &route{
		method:  method,
		pattern: full,
		parts:   parts,
		handler: h,
	})
}

type paramKey struct{}

func paramsFromContext(ctx context.Context) map[string]string {
	m, _ := ctx.Value(paramKey{}).(map[string]string)
	return m
}

func contextWithParams(ctx context.Context, params map[string]string) context.Context {
	return context.WithValue(ctx, paramKey{}, params)
}

// matchRoute checks path against pattern parts and returns params.
func matchRoute(patternParts []string, path string) map[string]string {
	pathParts := strings.Split(strings.Trim(path, "/"), "/")
	if path == "/" || path == "" {
		pathParts = nil
	}
	if len(patternParts) != len(pathParts) {
		return nil
	}
	params := make(map[string]string)
	for i, p := range patternParts {
		if len(p) > 0 && p[0] == ':' {
			params[p[1:]] = pathParts[i]
		} else if p != pathParts[i] {
			return nil
		}
	}
	return params
}

// Param returns the path parameter by name from the request context.
func Param(r *http.Request, name string) string {
	params := paramsFromContext(r.Context())
	return params[name]
}

func (r *Router) findHandler(method, path string) (http.Handler, map[string]string) {
	for _, route := range r.routes {
		if route.method != "" && route.method != method {
			continue
		}
		params := matchRoute(route.parts, path)
		if params != nil {
			return route.handler, params
		}
	}
	return nil, nil
}

// Handle registers a handler for any HTTP method.
func (r *Router) Handle(pattern string, h http.Handler) {
	r.addRoute("", pattern, h)
}

// HandleFunc registers a handler function for any method.
func (r *Router) HandleFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	r.Handle(pattern, http.HandlerFunc(fn))
}

// Get registers a GET handler.
func (r *Router) Get(pattern string, h http.Handler) {
	r.addRoute(http.MethodGet, pattern, h)
}

// GetFunc registers a GET handler from a function.
func (r *Router) GetFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	r.Get(pattern, http.HandlerFunc(fn))
}

// Post registers a POST handler.
func (r *Router) Post(pattern string, h http.Handler) {
	r.addRoute(http.MethodPost, pattern, h)
}

// PostFunc registers a POST handler from a function.
func (r *Router) PostFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	r.Post(pattern, http.HandlerFunc(fn))
}

// Put registers a PUT handler.
func (r *Router) Put(pattern string, h http.Handler) {
	r.addRoute(http.MethodPut, pattern, h)
}

// Delete registers a DELETE handler.
func (r *Router) Delete(pattern string, h http.Handler) {
	r.addRoute(http.MethodDelete, pattern, h)
}

// Patch registers a PATCH handler.
func (r *Router) Patch(pattern string, h http.Handler) {
	r.addRoute(http.MethodPatch, pattern, h)
}

// ServeHTTP implements http.Handler.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	h, params := r.findHandler(req.Method, req.URL.Path)
	if h == nil {
		r.notFound.ServeHTTP(w, req)
		return
	}
	if len(params) > 0 {
		req = req.WithContext(contextWithParams(req.Context(), params))
	}
	chain := h
	for i := len(r.middleware) - 1; i >= 0; i-- {
		chain = r.middleware[i](chain)
	}
	chain.ServeHTTP(w, req)
}

// NotFound sets the handler for 404 responses.
func (r *Router) NotFound(h http.Handler) {
	r.notFound = h
}
