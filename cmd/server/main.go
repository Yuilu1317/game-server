package main

import (
	"context"
	"game-server/internal/router"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := router.New()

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
