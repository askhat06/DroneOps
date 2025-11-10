package mux

import (
	"context"
	"net/http"
	"strings"
)

type ctxKey int

const (
	routeCtxKey ctxKey = iota
	varsCtxKey
)

// MiddlewareFunc defines a request middleware.
type MiddlewareFunc func(http.Handler) http.Handler

// Router dispatches requests to registered routes.
type Router struct {
	basePath    string
	parent      *Router
	root        *Router
	middlewares []MiddlewareFunc
	routes      []*Route
	notFound    http.Handler
}

// Route represents a single route definition.
type Route struct {
	router    *Router
	pattern   string
	segments  []segment
	methods   map[string]struct{}
	handler   http.Handler
	name      string
	subrouter *Router
}

type segment struct {
	literal string
	varName string
	isVar   bool
}

// NewRouter constructs a root router.
func NewRouter() *Router {
	r := &Router{notFound: http.NotFoundHandler()}
	r.root = r
	return r
}

// Use registers middlewares on the router.
func (r *Router) Use(mw ...MiddlewareFunc) {
	r.middlewares = append(r.middlewares, mw...)
}

// Handle registers a handler for the supplied path.
func (r *Router) Handle(path string, handler http.Handler) *Route {
	fullPath := joinPath(r.basePath, path)
	route := &Route{
		router:   r,
		pattern:  normalizePath(fullPath),
		handler:  handler,
		methods:  make(map[string]struct{}),
		segments: parsePattern(fullPath),
	}
	root := r.root
	if root == nil {
		root = r
	}
	root.routes = append(root.routes, route)
	return route
}

// HandleFunc registers a handler function for the supplied path.
func (r *Router) HandleFunc(path string, fn func(http.ResponseWriter, *http.Request)) *Route {
	return r.Handle(path, http.HandlerFunc(fn))
}

// PathPrefix creates a subrouter with the provided path prefix.
func (r *Router) PathPrefix(prefix string) *Route {
	sub := &Router{
		basePath: joinPath(r.basePath, prefix),
		parent:   r,
		root:     r.root,
		notFound: r.notFound,
	}
	route := &Route{router: r, subrouter: sub, pattern: normalizePath(joinPath(r.basePath, prefix))}
	return route
}

// Subrouter returns the nested router associated with the route.
func (r *Route) Subrouter() *Router {
	return r.subrouter
}

// Methods restricts the route to the specified HTTP methods.
func (r *Route) Methods(methods ...string) *Route {
	for _, m := range methods {
		r.methods[strings.ToUpper(m)] = struct{}{}
	}
	return r
}

// Name assigns a descriptive name to the route.
func (r *Route) Name(name string) *Route {
	r.name = name
	return r
}

// GetName returns the route name.
func (r *Route) GetName() string {
	return r.name
}

// GetPathTemplate returns the original route template.
func (r *Route) GetPathTemplate() (string, error) {
	return r.pattern, nil
}

func (r *Router) collectMiddlewares() []MiddlewareFunc {
	var chain []MiddlewareFunc
	if r.parent != nil {
		chain = append(chain, r.parent.collectMiddlewares()...)
	}
	chain = append(chain, r.middlewares...)
	return chain
}

// ServeHTTP dispatches the incoming request to the first matching route.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	root := r.root
	if root == nil {
		root = r
	}

	path := normalizePath(req.URL.Path)
	var allowed []string

	for _, route := range root.routes {
		matched, vars := route.match(path)
		if !matched {
			continue
		}
		if len(route.methods) > 0 {
			if _, ok := route.methods[strings.ToUpper(req.Method)]; !ok {
				allowed = append(allowed, route.allowedMethods()...)
				continue
			}
		}

		ctx := context.WithValue(req.Context(), varsCtxKey, vars)
		ctx = context.WithValue(ctx, routeCtxKey, route)
		wrapped := route.handler
		chain := route.router.collectMiddlewares()
		for i := len(chain) - 1; i >= 0; i-- {
			wrapped = chain[i](wrapped)
		}
		wrapped.ServeHTTP(w, req.WithContext(ctx))
		return
	}

	if len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(unique(allowed), ", "))
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	root.notFound.ServeHTTP(w, req)
}

// Vars returns the path variables extracted during routing.
func Vars(r *http.Request) map[string]string {
	if vars, ok := r.Context().Value(varsCtxKey).(map[string]string); ok {
		return vars
	}
	return map[string]string{}
}

// CurrentRoute fetches the matched route from the request context.
func CurrentRoute(r *http.Request) *Route {
	if rt, ok := r.Context().Value(routeCtxKey).(*Route); ok {
		return rt
	}
	return nil
}

func (r *Route) match(path string) (bool, map[string]string) {
	if len(r.segments) == 0 {
		return path == "/", map[string]string{}
	}
	parts := splitPath(path)
	if len(parts) != len(r.segments) {
		return false, nil
	}
	vars := make(map[string]string)
	for i, seg := range r.segments {
		if seg.isVar {
			vars[seg.varName] = parts[i]
			continue
		}
		if seg.literal != parts[i] {
			return false, nil
		}
	}
	return true, vars
}

func (r *Route) allowedMethods() []string {
	out := make([]string, 0, len(r.methods))
	for m := range r.methods {
		out = append(out, m)
	}
	return out
}

func normalizePath(path string) string {
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if len(path) > 1 && strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}
	return path
}

func joinPath(base, path string) string {
	if base == "" {
		base = "/"
	}
	if path == "" {
		return base
	}
	if !strings.HasPrefix(base, "/") {
		base = "/" + base
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if base == "/" {
		return normalizePath(path)
	}
	return normalizePath(base + path)
}

func parsePattern(pattern string) []segment {
	path := normalizePath(pattern)
	if path == "/" {
		return nil
	}
	parts := splitPath(path)
	segments := make([]segment, 0, len(parts))
	for _, p := range parts {
		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			name := strings.TrimSuffix(strings.TrimPrefix(p, "{"), "}")
			segments = append(segments, segment{isVar: true, varName: name})
			continue
		}
		segments = append(segments, segment{literal: p})
	}
	return segments
}

func splitPath(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

func unique(in []string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(in))
	for _, v := range in {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
