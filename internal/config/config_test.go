package config

import "testing"

func TestLoadDefaultsToLoopbackWithoutProviderCredentials(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("GOOGLE_API_KEY", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != "127.0.0.1:8080" {
		t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, "127.0.0.1:8080")
	}
}

func TestLoadAcceptsLoopbackAddresses(t *testing.T) {
	for _, address := range []string{"127.0.0.1:9090", "[::1]:9090"} {
		t.Run(address, func(t *testing.T) {
			t.Setenv("HTTP_ADDR", address)
			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.HTTPAddr != address {
				t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, address)
			}
		})
	}
}

func TestLoadRejectsInvalidOrNonLoopbackAddresses(t *testing.T) {
	for _, address := range []string{
		"0.0.0.0:8080",
		"192.0.2.1:8080",
		"[::]:8080",
		"127.0.0.1:0",
		"127.0.0.1:65536",
		"127.0.0.1:not-a-port",
		"127.0.0.1:+18081",
		"missing-port",
	} {
		t.Run(address, func(t *testing.T) {
			t.Setenv("HTTP_ADDR", address)
			if _, err := Load(); err == nil {
				t.Fatalf("Load() accepted unsafe/invalid address %q", address)
			}
		})
	}
}
