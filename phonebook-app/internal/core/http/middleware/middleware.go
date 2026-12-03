package core_http_middleware

import (
	"net/http"
	"time"

	core_logger "phonebook-app/phonebook-app/internal/core/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Middleware func(http.Handler) http.Handler

func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			reqId := r.Header.Get("X-Request-Id")
			if reqId == "" {
				reqId = uuid.New().String()
				r.Header.Set("X-Request-Id", reqId)
			}

			rw.Header().Set("X-Request-Id", reqId)
			next.ServeHTTP(rw, r)
		})
	}
}

func Logger(log *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			requestLog := &core_logger.Logger{Logger: log.With(
				zap.String("request_id", r.Header.Get("X-Request-Id")),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)}

			r = r.WithContext(requestLog.ToContext(r.Context()))
			start := time.Now()
			defer func() {
				requestLog.Info("HTTP request completed", zap.Duration("duration", time.Since(start)))
			}()

			next.ServeHTTP(rw, r)
		})
	}
}
