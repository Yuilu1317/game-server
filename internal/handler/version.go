package handler

import (
	"log"
	"net/http"
)

// VersionHandler返回当前版本号
func VersionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(`{"name":"game-server","version":"0.0.2"}`))
	if err != nil {
		log.Printf("Failed to write version response: %v", err)
	}
}
