package web

import (
	"context"
	"net/http"
	"strings"
)

// Router — роутер поверх net/http с path-параметрами и middleware.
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

// NewRouter создаёт новый роутер. 100% совместим с http.Handler.
func NewRouter() *Router {
	return &Router{
		middleware: nil,
		routes:     nil,
		prefix:     "",
		notFound:   http.NotFoundHandler(),
	}
}

// Use добавляет middleware для всех маршрутов этого роутера.
func (r *Router) Use(m ...func(http.Handler) http.Handler) {
	r.middleware = append(r.middleware, m...)
}

// Group создаёт группу с общим префиксом и опциональными middleware.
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

// Route монтирует подроутер по префиксу.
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

// match проверяет path против parts шаблона и возвращает параметры.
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

// Param возвращает path-параметр по имени (из контекста запроса).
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

// Handle регистрирует handler для любого метода.
func (r *Router) Handle(pattern string, h http.Handler) {
	r.addRoute("", pattern, h)
}

// HandleFunc регистрирует handler для любого метода.
func (r *Router) HandleFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	r.Handle(pattern, http.HandlerFunc(fn))
}

// Get регистрирует GET handler.
func (r *Router) Get(pattern string, h http.Handler) {
	r.addRoute(http.MethodGet, pattern, h)
}

// GetFunc регистрирует GET handler из функции.
func (r *Router) GetFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	r.Get(pattern, http.HandlerFunc(fn))
}

// Post регистрирует POST handler.
func (r *Router) Post(pattern string, h http.Handler) {
	r.addRoute(http.MethodPost, pattern, h)
}

// PostFunc регистрирует POST handler из функции.
func (r *Router) PostFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	r.Post(pattern, http.HandlerFunc(fn))
}

// Put регистрирует PUT handler.
func (r *Router) Put(pattern string, h http.Handler) {
	r.addRoute(http.MethodPut, pattern, h)
}

// Delete регистрирует DELETE handler.
func (r *Router) Delete(pattern string, h http.Handler) {
	r.addRoute(http.MethodDelete, pattern, h)
}

// Patch регистрирует PATCH handler.
func (r *Router) Patch(pattern string, h http.Handler) {
	r.addRoute(http.MethodPatch, pattern, h)
}

// ServeHTTP реализует http.Handler.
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

// NotFound задаёт handler для 404.
func (r *Router) NotFound(h http.Handler) {
	r.notFound = h
}
