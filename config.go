package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

const appVersion = "2.1.0"

type startupConfig struct {
	env           string
	production    bool
	playgroundURL string
	allowPublicPG bool
	redisAddr     string
	sessionSecret string
}

// loadStartupConfig валидирует окружение до поднятия сервера. В production
// требования жёсткие: секрет сессии только из env и длиной от 32 символов,
// исполнение — только в приватной песочнице (публичный play.golang.org
// допустим лишь при явном GOST_ALLOW_PUBLIC_PLAYGROUND=true).
func loadStartupConfig() (startupConfig, error) {
	env := strings.TrimSpace(os.Getenv("GOST_ENV"))
	if env == "" {
		env = "development"
	}
	switch strings.ToLower(env) {
	case "development", "production", "test":
	default:
		return startupConfig{}, fmt.Errorf("GOST_ENV must be development, production or test, got %q", env)
	}
	production := strings.EqualFold(env, "production")

	secret := strings.TrimSpace(os.Getenv("GOST_SESSION_SECRET"))
	if secret != "" && len(secret) < minSessionSecretLen {
		return startupConfig{}, fmt.Errorf("GOST_SESSION_SECRET is too short: need at least %d characters (openssl rand -hex 32)", minSessionSecretLen)
	}
	// В проде годится секрет из env ИЛИ сгенерированный при сборке образа
	// (так работает zero-config деплой на Vercel: один секрет на деплой,
	// общий для всех его инстансов). Обычный Dockerfile секрет не встраивает,
	// поэтому там обязателен env-вариант. Явный env всегда в приоритете.
	effectiveSecret := secret
	if effectiveSecret == "" {
		effectiveSecret = strings.TrimSpace(generatedSessionSecret)
	}
	if production && len(effectiveSecret) < minSessionSecretLen {
		return startupConfig{}, fmt.Errorf("GOST_SESSION_SECRET is required in production (openssl rand -hex 32)")
	}

	pgURL := envString("GOST_PLAYGROUND_URL", defaultPlaygroundURL)
	parsed, err := url.Parse(pgURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return startupConfig{}, fmt.Errorf("GOST_PLAYGROUND_URL must be an http(s) URL, got %q", pgURL)
	}
	allowPublic := envBool("GOST_ALLOW_PUBLIC_PLAYGROUND", false)
	isPublic := strings.EqualFold(parsed.Hostname(), "play.golang.org")
	if production && isPublic && !allowPublic {
		return startupConfig{}, fmt.Errorf("public play.golang.org is not allowed in production: set GOST_PLAYGROUND_URL to your private sandbox, or GOST_ALLOW_PUBLIC_PLAYGROUND=true to accept the risk explicitly")
	}

	redisAddr := strings.TrimSpace(os.Getenv("GOST_REDIS_ADDR"))
	if redisAddr != "" {
		client, err := newRedisClient(redisAddr)
		if err != nil {
			return startupConfig{}, fmt.Errorf("GOST_REDIS_ADDR: %w", err)
		}
		if err := client.Ping(); err != nil {
			return startupConfig{}, fmt.Errorf("GOST_REDIS_ADDR unreachable: %w", err)
		}
	}

	return startupConfig{
		env:           strings.ToLower(env),
		production:    production,
		playgroundURL: pgURL,
		allowPublicPG: allowPublic,
		redisAddr:     redisAddr,
		sessionSecret: effectiveSecret,
	}, nil
}
