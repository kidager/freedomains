// Package config provides configuration management for freedomains.
package config

import (
	"os"
	"strconv"
	"time"
)

// Default values
const (
	DefaultWorkers   = 5
	DefaultTimeout   = 10 * time.Second
	DefaultCacheTTL  = 1 * time.Hour
	DefaultCacheFile = ".freedomains-cache.json"
)

// Config holds all configuration for the application.
type Config struct {
	// Server settings
	Workers  int
	Timeout  time.Duration
	CacheTTL time.Duration

	// Cache settings
	CacheFile string
	NoCache   bool

	// Domain generation settings
	NoNumbers bool
	NoDash    bool
	StartFrom string

	// Output settings
	ShowWhois  bool
	JSONOutput bool

	// Input settings
	Wordlist string

	// Suggestion settings
	Suggest bool

	// Pattern settings
	Pattern string

	// Prefix/suffix settings
	Prefix string
	Suffix string

	// Expiring soon settings
	ExpiringDays int

	// Historical WHOIS settings
	ShowHistory bool

	// Pricing settings
	ShowPrice bool
	Currency  string // USD or EUR

	// Rate limit settings
	NoRetry bool // Disable automatic rate limit retry
}

// New creates a new Config with defaults and environment variable overrides.
func New() *Config {
	return &Config{
		Workers:   getEnvInt("FREEDOMAINS_WORKERS", DefaultWorkers),
		Timeout:   getEnvDuration("FREEDOMAINS_TIMEOUT", DefaultTimeout),
		CacheTTL:  getEnvDuration("FREEDOMAINS_CACHE_TTL", DefaultCacheTTL),
		CacheFile: getEnvString("FREEDOMAINS_CACHE_FILE", DefaultCacheFile),
	}
}

// getEnvString returns the environment variable value or a default.
func getEnvString(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// getEnvInt returns the environment variable as int or a default.
func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

// getEnvDuration returns the environment variable as duration or a default.
func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		if d, err := time.ParseDuration(val); err == nil {
			return d
		}
	}
	return defaultVal
}

// GetChars returns the character set for domain generation based on flags.
func (c *Config) GetChars() string {
	const (
		letters = "abcdefghijklmnopqrstuvwxyz"
		digits  = "0123456789"
	)

	chars := letters
	if !c.NoNumbers {
		chars += digits
	}
	if !c.NoDash {
		chars += "-"
	}
	return chars
}
