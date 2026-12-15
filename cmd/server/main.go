package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(`{"status":"ok"}`))
	if err != nil {
		log.Printf("Failed to write health response: %v", err)
	}
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(`{"name":"game-server","version":"0.0.2"}`))
	if err != nil {
		log.Printf("Failed to write version response: %v", err)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	mux.HandleFunc("GET /version", versionHandler)

	server := &http.Server{
		Addr:    "127.0.0.1:8080",
		Handler: mux,
	}

	log.Println("Starting HTTP server on 127.0.0.1:8080")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-stop

	log.Println("Shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	err := server.Shutdown(ctx)
	//在可能调用os.Exit(1)之前释放资源，因为调用os.Exit(1)会立即结束程序，跳过延迟执行函数。
	cancel()

	if err != nil {
		log.Printf("Failed to gracefully shut down server: %v", err)

		//如果有序关闭失败，则强行关闭剩余http连接
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Failed to force close server: %v", closeErr)
		}

		os.Exit(1)
	}

	log.Println("HTTP server stopped gracefully")
}
