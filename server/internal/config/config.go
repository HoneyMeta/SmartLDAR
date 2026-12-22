// Package config reads the server configuration from environment variables. Secrets (database
// password, model API key) are only ever read from the environment, never from files in the
// repository.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embedded zone database, so Asia/Shanghai works on Windows servers
)

// Config is the runtime configuration.
type Config struct {
	DBURL        string
	Addr         string
	DataDir      string
	Location     *time.Location
	Demo         bool
	SecureCookie bool
	SofficePath  string
	PublicURL    string

	AI AIConfig
}

// AIConfig configures the single OpenAI-compatible model gateway.
type AIConfig struct {
	Enabled       bool
	BaseURL       string // e.g. https://relay.example.com/v1 or http://gpu-host:8000/v1 (vLLM, Ollama, llama.cpp)
	APIKey        string
	Model         string // text model
	VisionModel   string // model used for photos; empty means Model
	MonthlyTokens int64  // budget; 0 means unlimited
	Timeout       time.Duration
	ReplayDir     string // demo replay recordings (no tokens used)
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func envBool(key string, def bool) bool {
	v := strings.ToLower(env(key, ""))
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	return def
}

// Load reads the configuration.
func Load() (*Config, error) {
	c := &Config{
		DBURL:       env("SMARTLDAR_DB_URL", ""),
		Addr:        env("SMARTLDAR_ADDR", "127.0.0.1:18650"),
		DataDir:     env("SMARTLDAR_DATA", "data"),
		Demo:        envBool("SMARTLDAR_DEMO", false),
		SofficePath: env("SMARTLDAR_SOFFICE", ""),
		PublicURL:   env("SMARTLDAR_PUBLIC_URL", ""),
	}
	// An https public URL means the browser reaches the server over TLS: secure cookies by default.
	c.SecureCookie = envBool("SMARTLDAR_SECURE_COOKIE", strings.HasPrefix(strings.ToLower(c.PublicURL), "https://"))
	if c.DBURL == "" {
		return nil, fmt.Errorf("SMARTLDAR_DB_URL is not set (postgres://user:password@host:port/db)")
	}
	tz := env("SMARTLDAR_TZ", "Asia/Shanghai")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("SMARTLDAR_TZ: %w", err)
	}
	c.Location = loc
	abs, err := filepath.Abs(c.DataDir)
	if err == nil {
		c.DataDir = abs
	}
	timeout, _ := strconv.Atoi(env("SMARTLDAR_AI_TIMEOUT_SECONDS", "120"))
	budget, _ := strconv.ParseInt(env("SMARTLDAR_AI_MONTHLY_TOKENS", "0"), 10, 64)
	c.AI = AIConfig{
		BaseURL:       strings.TrimRight(env("SMARTLDAR_AI_BASE_URL", ""), "/"),
		APIKey:        env("SMARTLDAR_AI_API_KEY", ""),
		Model:         env("SMARTLDAR_AI_MODEL", ""),
		VisionModel:   env("SMARTLDAR_AI_VISION_MODEL", ""),
		MonthlyTokens: budget,
		Timeout:       time.Duration(timeout) * time.Second,
		ReplayDir:     env("SMARTLDAR_AI_REPLAY_DIR", ""),
	}
	c.AI.Enabled = envBool("SMARTLDAR_AI_ENABLED", c.AI.BaseURL != "" && c.AI.Model != "")
	if c.AI.VisionModel == "" {
		c.AI.VisionModel = c.AI.Model
	}
	return c, nil
}
