package core_http_middleware

import (
	"context"
	"net/http"
	"time"
	"uuid"

	core_logger "github.com/Andrew1996-la/cue/interanl/core/logger"
	core_http_response "github.com/Andrew1996-la/cue/interanl/core/transport/http/response"
	"go.uber.org/zap"
)

const (
	requestIdHeader = "X-Request-ID"
)

func RequestID() Middleware {

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get(requestIdHeader)
			if requestId == "" {
				requestId = uuid.New().String()
			}

			r.Header.Set(requestIdHeader, requestId)
			w.Header().Set(requestIdHeader, requestId)

			next.ServeHTTP(w, r)
		})
	}
}

func Logger(log *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get(requestIdHeader)

			l := log.With(
				zap.String("request_id", requestId),
				zap.String("request_url", r.URL.String()),
			)

			ctx := context.WithValue(r.Context(), "log", l)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)
			responseHandler := core_http_response.NewHTTPHandlerResponse(log, w)

			defer func() {
				if p := recover(); p != nil {
					responseHandler.PanicResponse(
						p,
						"during handle http response got unexpected panic",
					)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)
			wrappedWriter := core_http_response.NewResponseWriter(rw)

			start := time.Now()

			log.Debug(
				">>> incoming HTTP request",
				zap.Time("time", start.UTC()),
				zap.String("http method", r.Method),
			)

			next.ServeHTTP(wrappedWriter, r)

			log.Debug(
				"<<< done HTTP request",
				zap.Duration("duration", time.Since(start)),
				zap.String("http method", r.Method),
				zap.Int("status code", wrappedWriter.GetStatusCodeOrPanic()),
			)
		})
	}
}
