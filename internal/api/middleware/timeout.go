package middleware

import (
	"context"
	"log"
	"net/http"
	"time"
)

func TimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			r = r.WithContext(ctx)

			done := make(chan struct{})

			go func() {
				next.ServeHTTP(w, r)
				close(done)
			}()

			select {
			case <-done:
				return
			case <-ctx.Done():
				log.Printf("[timeout] request timed out: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusGatewayTimeout)
				w.Write([]byte(`{"error": "request timeout"}`))
				return
			}
		})
	}
}
