package core_http_server

import (
	"context"
	"fmt"
	"net/http"

	core_http_middleware "phonebook-app/phonebook-app/internal/core/http/middleware"
	core_logger "phonebook-app/phonebook-app/internal/core/logger"
)

type HTTPRouter struct {
	*http.ServeMux
	apiVersion  int
	middlewares []core_http_middleware.Middleware
}

func NewHTTPRouter() *HTTPRouter {
	return &HTTPRouter{
		ServeMux: http.NewServeMux(),
	}
}

func (r *HTTPRouter) RegisterRoutes(ctx context.Context, routes ...Route) {
	log := core_logger.FromContext(ctx)
	for _, route := range routes {
		r.ServeMux.Handle(
			fmt.Sprintf("%s %s", route.Method, route.Path),
			core_http_middleware.ChainMidlleware(
				route.Handler,
				core_http_middleware.RequestID(),
				core_http_middleware.Logger(log),
			),
		)
	}
}
