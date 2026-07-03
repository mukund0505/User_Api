package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"user-api/internal/response"
)

// Recovery catches panics anywhere downstream (handler, service, repository)
// so one bad request can't crash the whole server. Without this, a nil pointer
// in any module takes down every other module's in-flight requests too.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v\n%s", err, debug.Stack())
				response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
