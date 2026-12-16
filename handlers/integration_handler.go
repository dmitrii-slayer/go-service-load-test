package handlers

import (
	"net/http"
)

// HealthHandler отдаёт простой ответ для проверки, что сервис жив.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

// IntegrationHandler показывает, куда сервис пишет аудит.
func IntegrationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"storage":"s3","bucket":"audit-logs"}`))
}
