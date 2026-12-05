package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

var Categories = []string{
	"general", "cybersecurity", "ai", "development", "infrastructure",
	"linux", "hardware", "science", "geotechnology", "mobile", "startups",
	"telecom", "privacy", "data", "gaming", "space", "robotics",
}

var CategoryEnv = map[string]string{
	"general": "DISCORD_WEBHOOK_GENERAL",
	"cybersecurity": "DISCORD_WEBHOOK_CYBERSECURITY",
	"ai": "DISCORD_WEBHOOK_AI",
	"development": "DISCORD_WEBHOOK_DEVELOPMENT",
	"infrastructure": "DISCORD_WEBHOOK_INFRASTRUCTURE",
	"linux": "DISCORD_WEBHOOK_LINUX",
	"hardware": "DISCORD_WEBHOOK_HARDWARE",
	"science": "DISCORD_WEBHOOK_SCIENCE",
	"geotechnology": "DISCORD_WEBHOOK_GEOTECHNOLOGY",
	"mobile": "DISCORD_WEBHOOK_MOBILE",
	"startups": "DISCORD_WEBHOOK_STARTUPS",
	"telecom": "DISCORD_WEBHOOK_TELECOM",
	"privacy": "DISCORD_WEBHOOK_PRIVACY",
	"data": "DISCORD_WEBHOOK_DATA",
	"gaming": "DISCORD_WEBHOOK_GAMING",
	"space": "DISCORD_WEBHOOK_SPACE",
	"robotics": "DISCORD_WEBHOOK_ROBOTICS",
}

type Config struct {
	CategoryWebhooks map[string]string
	PollInterval time.Duration
	PublishInterval time.Duration
	TrendInterval time.Duration
	TrendReportInterval time.Duration
	DatabasePath string
	SourcesPath string
	LogLevel string
	HTTPTimeout time.Duration
}

func Load() (Config, error) {
	loadDotEnv(".env")
	c := Config{
		CategoryWebhooks: make(map[string]string, len(Categories)),
		PollInterval: durationEnv("POLL_INTERVAL", 5*time.Minute),
		PublishInterval: durationEnv("PUBLISH_INTERVAL", 1200*time.Millisecond),
		TrendInterval: durationEnv("TREND_INTERVAL", 30*time.Minute),
		TrendReportInterval: durationEnv("TREND_REPORT_INTERVAL", 6*time.Hour),
		DatabasePath: env("DATABASE_PATH", "./data/misters-news.db"),
		SourcesPath: env("SOURCES_PATH", "./configs/sources.json"),
		LogLevel: strings.ToLower(env("LOG_LEVEL", "info")),
		HTTPTimeout: durationEnv("HTTP_TIMEOUT", 20*time.Second),
	}
	var missing []string
	for _, category := range Categories {
		webhook := strings.TrimSpace(os.Getenv(CategoryEnv[category]))
		if webhook == "" {
			missing = append(missing, CategoryEnv[category])
		}
		c.CategoryWebhooks[category] = webhook
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("webhooks de categoria não definidos: %s", strings.Join(missing, ", "))
	}
	if c.PollInterval <= 0 || c.PublishInterval < 0 || c.TrendInterval <= 0 || c.TrendReportInterval <= 0 || c.HTTPTimeout <= 0 {
		return c, fmt.Errorf("intervalos e timeout devem ser positivos")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		if key != "" {
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
	}
}
