package gokit

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"
)

type requestLogKey struct{}

var jsonLogger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// RequestLogger includes the request ID written to the response and access log.
func RequestLogger(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(requestLogKey{}).(*slog.Logger); ok {
		return logger
	}
	return jsonLogger
}

type accessResponse struct {
	http.ResponseWriter
	status int
}

func (w *accessResponse) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}
func (w *accessResponse) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}
func observeHTTP(service string, next http.Handler) http.Handler {
	var mu sync.Mutex
	var counts [6]uint64
	var elapsed [6]float64
	logger := jsonLogger.With("service", service)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" && r.Method == "GET" {
			mu.Lock()
			c, d := counts, elapsed
			mu.Unlock()
			w.Header().Set("Content-Type", "text/plain; version=0.0.4")
			fmt.Fprintln(w, "# TYPE billiards_http_requests_total counter\n# TYPE billiards_http_duration_seconds_total counter")
			for i := 1; i <= 5; i++ {
				fmt.Fprintf(w, "billiards_http_requests_total{status_class=\"%dxx\"} %d\n", i, c[i])
				fmt.Fprintf(w, "billiards_http_duration_seconds_total{status_class=\"%dxx\"} %g\n", i, d[i])
			}
			return
		}
		if r.URL.Path == "/health" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		out := &accessResponse{ResponseWriter: w}
		requestID := UUID()
		requestLog := logger.With("request_id", requestID)
		w.Header().Set("X-Request-ID", requestID)
		next.ServeHTTP(out, r.WithContext(context.WithValue(r.Context(), requestLogKey{}, requestLog)))
		status := out.status
		if status == 0 {
			status = http.StatusOK
		}
		duration := time.Since(start).Seconds()
		mu.Lock()
		counts[status/100]++
		elapsed[status/100] += duration
		mu.Unlock()
		requestLog.Info("HTTP request", "event", "http_request", "method", r.Method, "status", status, "duration_ms", duration*1000)
	})
}
