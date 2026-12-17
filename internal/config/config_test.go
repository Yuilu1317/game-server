package config

import (
	"testing"
	"time"
)

// TestLoad verifies default values, environment overrides,
// and invalid configuration handling.
func TestLoad(t *testing.T) {
	tests := []struct {
		name            string
		addr            string
		shutdownTimeout string
		expectedConfig  Config
		wantErr         bool
	}{
		{
			name: "default configuration",
			expectedConfig: Config{
				Addr:            "127.0.0.1:8080",
				ShutdownTimeout: 5 * time.Second,
			},
		},
		{
			name: "custom address",
			addr: "127.0.0.1:9090",
			expectedConfig: Config{
				Addr:            "127.0.0.1:9090",
				ShutdownTimeout: 5 * time.Second,
			},
		},
		{
			name:            "custom timeout",
			shutdownTimeout: "10s",
			expectedConfig: Config{
				Addr:            "127.0.0.1:8080",
				ShutdownTimeout: 10 * time.Second,
			},
		},
		{
			name:            "custom configuration",
			addr:            "127.0.0.1:9090",
			shutdownTimeout: "30s",
			expectedConfig: Config{
				Addr:            "127.0.0.1:9090",
				ShutdownTimeout: 30 * time.Second,
			},
		},
		{
			name:            "invalid timeout format",
			shutdownTimeout: "abc",
			wantErr:         true,
		},
		{
			name:            "zero timeout",
			shutdownTimeout: "0s",
			wantErr:         true,
		},
		{
			name:            "negative timeout",
			shutdownTimeout: "-5s",
			wantErr:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Isolate each test case from the local environment.
			t.Setenv("SERVER_ADDR", tt.addr)
			t.Setenv("SERVER_SHUTDOWN_TIMEOUT", tt.shutdownTimeout)

			cfg, err := Load()

			// Verify whether configuration loading should fail.
			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error: %t, got: %v",
					tt.wantErr, err)
			}

			// Verify the returned configuration, including zero
			// values when loading fails.
			if cfg != tt.expectedConfig {
				t.Errorf("expected config %+v, got %+v",
					tt.expectedConfig, cfg)
			}
		})
	}
}
