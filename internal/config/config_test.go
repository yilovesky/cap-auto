package config

import "testing"

func TestDefaultPortIs8800(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Port != "8800" {
		t.Fatalf("expected default port 8800, got %s", cfg.Port)
	}
}
