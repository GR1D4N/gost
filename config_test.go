package main

import (
	"strings"
	"testing"
)

func withGeneratedSecret(t *testing.T, secret string) {
	t.Helper()
	old := generatedSessionSecret
	generatedSessionSecret = secret
	t.Cleanup(func() { generatedSessionSecret = old })
}

func TestLoadStartupConfigProductionRequiresSecret(t *testing.T) {
	withGeneratedSecret(t, "")
	t.Setenv("GOST_ENV", "production")
	t.Setenv("GOST_SESSION_SECRET", "")
	t.Setenv("GOST_PLAYGROUND_URL", "https://sandbox.internal.example.com")
	t.Setenv("GOST_REDIS_ADDR", "")
	if _, err := loadStartupConfig(); err == nil || !strings.Contains(err.Error(), "GOST_SESSION_SECRET is required") {
		t.Fatalf("ожидалась ошибка о секрете, получено %v", err)
	}
}

func TestLoadStartupConfigProductionAcceptsGeneratedSecret(t *testing.T) {
	withGeneratedSecret(t, strings.Repeat("g", 64))
	t.Setenv("GOST_ENV", "production")
	t.Setenv("GOST_SESSION_SECRET", "")
	t.Setenv("GOST_PLAYGROUND_URL", "https://sandbox.internal.example.com")
	t.Setenv("GOST_REDIS_ADDR", "")
	cfg, err := loadStartupConfig()
	if err != nil {
		t.Fatalf("сгенерированный при сборке секрет должен приниматься: %v", err)
	}
	if cfg.sessionSecret != strings.Repeat("g", 64) {
		t.Fatal("effective secret должен быть сгенерированным")
	}
}

func TestLoadStartupConfigProductionRejectsShortEnvSecret(t *testing.T) {
	withGeneratedSecret(t, strings.Repeat("g", 64))
	t.Setenv("GOST_ENV", "production")
	t.Setenv("GOST_SESSION_SECRET", "short")
	t.Setenv("GOST_PLAYGROUND_URL", "https://sandbox.internal.example.com")
	t.Setenv("GOST_REDIS_ADDR", "")
	if _, err := loadStartupConfig(); err == nil || !strings.Contains(err.Error(), "too short") {
		t.Fatalf("короткий env-секрет должен отвергаться даже при валидном generated, получено %v", err)
	}
}

func TestLoadStartupConfigProductionPlaygroundPolicy(t *testing.T) {
	withGeneratedSecret(t, "")
	t.Setenv("GOST_ENV", "production")
	t.Setenv("GOST_SESSION_SECRET", strings.Repeat("s", 64))
	t.Setenv("GOST_REDIS_ADDR", "")
	t.Setenv("GOST_PLAYGROUND_URL", "https://play.golang.org")
	t.Setenv("GOST_ALLOW_PUBLIC_PLAYGROUND", "false")
	if _, err := loadStartupConfig(); err == nil || !strings.Contains(err.Error(), "play.golang.org is not allowed") {
		t.Fatalf("публичный Playground без opt-in должен отвергаться, получено %v", err)
	}
	t.Setenv("GOST_ALLOW_PUBLIC_PLAYGROUND", "true")
	if _, err := loadStartupConfig(); err != nil {
		t.Fatalf("публичный Playground с явным opt-in должен приниматься: %v", err)
	}
}
