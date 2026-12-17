package main

import (
	"context"
	"errors"
	"game-server/internal/config"
	"game-server/internal/router"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Validate configuration before initializing the server.
	// 在初始化服务器之前验证配置。
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	mux := router.New()

	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: mux,
	}

	log.Printf(
		"Starting HTTP server on %s, shutdown timeout: %s",
		cfg.Addr,
		cfg.ShutdownTimeout,
	)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		// Ignore the expected error during server shutdown.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-stop

	log.Println("Shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)

	err = server.Shutdown(ctx)
	// 在可能调用 os.Exit(1) 之前释放资源，因为它会跳过 defer。
	cancel()

	if err != nil {
		log.Printf("Failed to gracefully shut down server: %v", err)

		// 优雅关闭失败时，强制关闭剩余的 HTTP 连接。
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Failed to force close server: %v", closeErr)
		}

		os.Exit(1)
	}

	log.Println("HTTP server stopped gracefully")
}
