package config

import (
	"os"
	"testing"
)

func TestUsesDefaultsWhenNothingIsSet(t *testing.T) {
	t.Setenv("HOST", "")
	t.Setenv("PORT", "")
	_ = os.Unsetenv("HOST")
	_ = os.Unsetenv("PORT")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %q", cfg.Host)
	}
	if cfg.Port != 8081 {
		t.Errorf("expected port 8081, got %d", cfg.Port)
	}
}

func TestReadsHostAndPort(t *testing.T) {
	t.Setenv("HOST", "127.0.0.1")
	t.Setenv("PORT", "3000")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %q", cfg.Host)
	}
	if cfg.Port != 3000 {
		t.Errorf("expected port 3000, got %d", cfg.Port)
	}
	if cfg.Address() != "127.0.0.1:3000" {
		t.Errorf("expected address 127.0.0.1:3000, got %q", cfg.Address())
	}
}

func TestRejectsPortThatIsNotANumber(t *testing.T) {
	t.Setenv("PORT", "abc")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected an error for non-numeric PORT, got nil")
	}

	want := "PORT must be a number between 0 and 65535, got 'abc'"
	if err.Error() != want {
		t.Errorf("expected error %q, got %q", want, err.Error())
	}
}
