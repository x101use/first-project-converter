package middleware

import (
	"log"
	"net/http"
	"time"
)

type StatusWriter struct {
	http.ResponseWriter
	statusCode int
}

func (h *StatusWriter) WriteHeader(code int) {
	h.statusCode = code
	h.ResponseWriter.WriteHeader(code)


}
func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &StatusWriter{
			ResponseWriter: w,
			statusCode: http.StatusOK,
		}
		startedTime := time.Now()

		next.ServeHTTP(recorder, r)

		duration := time.Since(startedTime)

		log.Println(r.Method, r.URL.Path, recorder.statusCode, duration)
	})
}