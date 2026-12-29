package apis

import (
	"net/http"
	"slices"
	"strings"
)

type Route struct {
	mux         *http.ServeMux
	prefix      string
	middlewares []func(http.Handler) http.Handler
}

func NewRoute(
	mux *http.ServeMux,
	prefix string,
	middlewares ...func(http.Handler) http.Handler,
) Route {
	return Route{
		mux:         mux,
		prefix:      prefix,
		middlewares: middlewares,
	}
}

func (r Route) Handle(
	pattern string,
	handler func(http.ResponseWriter, *http.Request),
	middlewares ...func(http.Handler) http.Handler,
) {
	method := ""
	route := ""
	patternFields := strings.Fields(pattern)
	if len(patternFields) < 1 || len(patternFields) > 2 {
		panic("Invalid pattern: " + pattern)
	} else if len(patternFields) == 2 {
		method = patternFields[0] + " "
		route = patternFields[1]
	} else {
		route = patternFields[0]
	}

	next := http.Handler(http.HandlerFunc(handler))

	for _, v := range slices.Backward(append(r.middlewares, middlewares...)) {
		next = v(next)
	}

	r.mux.HandleFunc(method+r.prefix+route, next.ServeHTTP)
}

func (r Route) Base(
	method string,
	handler func(http.ResponseWriter, *http.Request),
	middlewares ...func(http.Handler) http.Handler,
) {
	next := http.Handler(http.HandlerFunc(handler))

	for _, v := range slices.Backward(append(r.middlewares, middlewares...)) {
		next = v(next)
	}

	r.mux.HandleFunc(method+" "+r.prefix, next.ServeHTTP)
}

func (r Route) Sub(
	prefix string,
	middlewares ...func(http.Handler) http.Handler,
) Route {
	return Route{
		mux:         r.mux,
		prefix:      r.prefix + prefix,
		middlewares: append(r.middlewares, middlewares...),
	}
}
