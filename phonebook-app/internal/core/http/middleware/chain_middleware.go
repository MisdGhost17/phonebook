package core_http_middleware

import (
	"net/http"
)

func ChainMidlleware(
	handler http.Handler,
	middlewares ...Middleware,
) http.Handler {
	h := handler
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}
