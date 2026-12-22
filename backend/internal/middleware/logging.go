package middleware

import (
	"net/http"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/tracer"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := newStatusRecorder(w)

		next.ServeHTTP(recorder, r)

		if r.URL.Path == "/health" && recorder.StatusCode < http.StatusBadRequest {
			return
		}

		ctx := r.Context()
		duration := time.Since(start).Round(time.Millisecond)
		switch {
		case recorder.StatusCode >= http.StatusInternalServerError:
			tracer.Errorf(ctx, "%s %s -> %d (%s)", r.Method, r.URL.Path, recorder.StatusCode, duration)
		case recorder.StatusCode >= http.StatusBadRequest:
			tracer.Warnf(ctx, "%s %s -> %d (%s)", r.Method, r.URL.Path, recorder.StatusCode, duration)
		default:
			tracer.Infof(ctx, "%s %s -> %d (%s)", r.Method, r.URL.Path, recorder.StatusCode, duration)
		}
	})
}
