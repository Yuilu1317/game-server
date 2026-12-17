package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds the runtime configuration of the server.
// Config 保存服务器的运行时配置。
type Config struct {
	Addr            string
	ShutdownTimeout time.Duration
}

// Load reads configuration from environment variables
// and applies defaults when values are not provided.
// 从环境变量中读取配置，若未提供具体值，则应用默认值。
func Load() (Config, error) {
	cfg := Config{
		Addr:            "127.0.0.1:8080",
		ShutdownTimeout: 5 * time.Second,
	}

	// Override the default address when configured.
	// 当用户提供了地址配置时，覆盖默认地址。
	if addr := os.Getenv("SERVER_ADDR"); addr != "" {
		cfg.Addr = addr
	}

	// Parse and validate the configured shutdown timeout.
	// 解析并验证配置的关机超时时间。
	if value := os.Getenv("SERVER_SHUTDOWN_TIMEOUT"); value != "" {
		timeout, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf(
				"invalid SERVER_SHUTDOWN_TIMEOUT %q: %w", value, err,
			)
		}

		if timeout <= 0 {
			return Config{}, fmt.Errorf(
				"SERVER_SHUTDOWN_TIMEOUT must be positive",
			)
		}

		cfg.ShutdownTimeout = timeout
	}

	return cfg, nil
}
