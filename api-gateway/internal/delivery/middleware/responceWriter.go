// // internal/middleware/response_writer.go
package middleware

import (
	"context"
	"net/http"
)

// мидлвар для записи токена в куку
func ResponseWriterMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), ResponseWriterKey, w)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetResponseWriter(ctx context.Context) (http.ResponseWriter, bool) {
	w, ok := ctx.Value(ResponseWriterKey).(http.ResponseWriter)
	return w, ok
}
