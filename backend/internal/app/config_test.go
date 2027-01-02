package app

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Setenv("INTERNAL_ADDR", "")
	t.Setenv("DB_PROBE_TIMEOUT", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")
	t.Setenv("DATABASE_URL", "")
	if _, err := LoadConfig(); err == nil {
		t.Fatal("missing DATABASE_URL accepted")
	}
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	cfg, err := LoadConfig()
	if err != nil || cfg.Address != "127.0.0.1:8080" {
		t.Fatal(cfg.Address, err)
	}
	t.Setenv("DB_PROBE_TIMEOUT", "0s")
	if _, err := LoadConfig(); err == nil {
		t.Fatal("zero probe timeout accepted")
	}
}
