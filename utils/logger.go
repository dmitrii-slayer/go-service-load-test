package utils

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"go-microservice/metrics"
)

// statusRecorder запоминает код ответа, чтобы отдать его в метрику.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// MetricsMiddleware считает запросы и время обработки.
func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		endpoint := mux.CurrentRoute(r)
		name := r.URL.Path
		if endpoint != nil {
			if tpl, err := endpoint.GetPathTemplate(); err == nil {
				name = tpl
			}
		}

		metrics.TotalRequests.WithLabelValues(r.Method, name, strconv.Itoa(rec.status)).Inc()
		metrics.RequestDuration.WithLabelValues(r.Method, name).Observe(time.Since(start).Seconds())
	})
}

// LogUserAction пишет в лог действие над пользователем. Вызывается из горутины.
func LogUserAction(action string, userID int) {
	// небольшая задержка имитирует запись во внешнее хранилище
	time.Sleep(2 * time.Millisecond)
	log.Printf("audit: %s user_id=%d", action, userID)
}
