package handler

import (
	"log"
	"net/http"
)

// HealthHandler返回http服务的健康状态
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(`{"status":"ok"}`))
	if err != nil {
		log.Printf("Failed to write health response: %v", err)
	}
}
