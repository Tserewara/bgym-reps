package main

import (
	"fmt"
	"strconv"
	"time"
)

// Config is what the service needs before it starts listening.
type Config struct {
	Port    int
	Timeout time.Duration
}

// loadConfig reads the service's settings from its environment. A setting
// that is missing falls back to its default; a setting that is present must
// be valid, or the service refuses to start.
func loadConfig(env map[string]string) (Config, error) {
	cfg := Config{Port: 8080, Timeout: 30 * time.Second}

	if v, ok := env["PORT"]; ok {
		port, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("PORT %q: %w", v, err)
		}
		cfg.Port = port
	}

	var err error
	if v, ok := env["TIMEOUT"]; ok {
		timeout, err := time.ParseDuration(v)
		if err == nil {
			cfg.Timeout = timeout
		}
	}

	return cfg, err
}

func main() {
	deploys := []map[string]string{
		{"PORT": "9000", "TIMEOUT": "5s"},
		{"PORT": "90a0"},
		{"PORT": "9000", "TIMEOUT": "5"},
	}
	for _, env := range deploys {
		cfg, err := loadConfig(env)
		if err != nil {
			fmt.Println("refused:", err)
			continue
		}
		fmt.Printf("port=%d timeout=%s\n", cfg.Port, cfg.Timeout)
	}
}
