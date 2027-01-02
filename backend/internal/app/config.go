package app

import (
	"errors"
	"net"
	"os"
	"time"
)

type Config struct {
	Address         string
	DatabaseURL     string
	ProbeTimeout    time.Duration
	ShutdownTimeout time.Duration
}

func LoadConfig() (Config, error) {
	cfg := Config{Address: os.Getenv("INTERNAL_ADDR"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if cfg.Address == "" {
		cfg.Address = "127.0.0.1:8080"
	}
	if _, _, err := net.SplitHostPort(cfg.Address); err != nil {
		return cfg, errors.New("invalid INTERNAL_ADDR")
	}
	var err error
	cfg.ProbeTimeout, err = duration("DB_PROBE_TIMEOUT", 2*time.Second)
	if err != nil {
		return cfg, err
	}
	cfg.ShutdownTimeout, err = duration("SHUTDOWN_TIMEOUT", 10*time.Second)
	return cfg, err
}

func duration(key string, fallback time.Duration) (time.Duration, error) {
	s := os.Getenv(key)
	if s == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, errors.New("invalid " + key)
	}
	return d, nil
}
