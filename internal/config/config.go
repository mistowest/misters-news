package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Webhooks map[string]string
	PollInterval time.Duration
	PublishInterval time.Duration
	DatabasePath string
	SourcesPath string
	LogLevel string
	HTTPTimeout time.Duration
}

func Load() (Config, error) {
	loadDotEnv(".env")
	c := Config{
		Webhooks: map[string]string{
			"pt-BR": strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_PT_BR")),
			"en": strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_EN")),
			"es": strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_ES")),
			"other": strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_OTHER")),
		},
		PollInterval: durationEnv("POLL_INTERVAL", 5*time.Minute),
		PublishInterval: durationEnv("PUBLISH_INTERVAL", 1200*time.Millisecond),
		DatabasePath: env("DATABASE_PATH", "./data/misters-news.db"),
		SourcesPath: env("SOURCES_PATH", "./configs/sources.json"),
		LogLevel: strings.ToLower(env("LOG_LEVEL", "info")),
		HTTPTimeout: durationEnv("HTTP_TIMEOUT", 20*time.Second),
	}
	var missing []string
	for language, webhook := range c.Webhooks {
		if webhook == "" { missing = append(missing, language) }
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("webhooks não definidos para: %s (configure DISCORD_WEBHOOK_PT_BR, DISCORD_WEBHOOK_EN, DISCORD_WEBHOOK_ES e DISCORD_WEBHOOK_OTHER)", strings.Join(missing, ", "))
	}
	if c.PollInterval <= 0 || c.PublishInterval < 0 || c.HTTPTimeout <= 0 {
		return c, fmt.Errorf("intervalos e timeout devem ser positivos")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" { return fallback }
	d, err := time.ParseDuration(v)
	if err != nil { return fallback }
	return d
}

// loadDotEnv loads simple KEY=VALUE lines without overwriting process environment.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil { return }
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok { continue }
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		if key != "" {
			if _, exists := os.LookupEnv(key); !exists { _ = os.Setenv(key, value) }
		}
	}
}
