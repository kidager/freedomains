// Package cache provides domain availability caching.
package cache

import (
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/kidager/freedomains/config"
)

// Entry represents a cached domain check result.
type Entry struct {
	Available bool      `json:"available"`
	CheckedAt time.Time `json:"checked_at"`
	ExpiresAt string    `json:"expires_at,omitempty"`
}

// Cache manages domain availability cache.
type Cache struct {
	Entries map[string]Entry `json:"entries"`
	mu      sync.RWMutex
	cfg     *config.Config
}

// New creates a new Cache with the given configuration.
func New(cfg *config.Config) *Cache {
	return &Cache{
		Entries: make(map[string]Entry),
		cfg:     cfg,
	}
}

// Load loads cache from file.
func (c *Cache) Load() {
	if c.cfg.NoCache {
		return
	}

	// Try user's home directory first, then current directory
	paths := []string{}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, home+"/"+c.cfg.CacheFile)
	}
	paths = append(paths, c.cfg.CacheFile)

	for _, path := range paths {
		data, err := os.ReadFile(path) //nolint:gosec // G304: path is from known safe sources
		if err == nil {
			_ = json.Unmarshal(data, c) // Best effort, ignore parse errors
			break
		}
	}
}

// Save saves cache to file.
func (c *Cache) Save() {
	if c.cfg.NoCache {
		return
	}

	c.mu.RLock()
	entries := make(map[string]Entry)
	for k, v := range c.Entries {
		entries[k] = v
	}
	c.mu.RUnlock()

	if len(entries) == 0 {
		return
	}

	// Clean expired entries before saving
	now := time.Now()
	cleaned := make(map[string]Entry)
	for domain, entry := range entries {
		if now.Sub(entry.CheckedAt) < c.cfg.CacheTTL {
			cleaned[domain] = entry
		}
	}

	if len(cleaned) == 0 {
		return
	}

	data, err := json.MarshalIndent(&Cache{Entries: cleaned}, "", "  ")
	if err != nil {
		return
	}

	// Save to home directory
	path := c.cfg.CacheFile
	if home, err := os.UserHomeDir(); err == nil {
		path = home + "/" + c.cfg.CacheFile
	}

	_ = os.WriteFile(path, data, 0o600) // Best effort, ignore write errors
}

// Get retrieves a cached entry if it exists and is not expired.
func (c *Cache) Get(domain string) (bool, bool) {
	if c.cfg.NoCache {
		return false, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.Entries[domain]
	if !exists {
		return false, false
	}

	// Check if cache is still valid
	if time.Since(entry.CheckedAt) > c.cfg.CacheTTL {
		return false, false
	}

	return entry.Available, true
}

// GetEntry retrieves a full cache entry if it exists and is not expired.
func (c *Cache) GetEntry(domain string) (Entry, bool) {
	if c.cfg.NoCache {
		return Entry{}, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.Entries[domain]
	if !exists {
		return Entry{}, false
	}

	// Check if cache is still valid
	if time.Since(entry.CheckedAt) > c.cfg.CacheTTL {
		return Entry{}, false
	}

	return entry, true
}

// Set stores a cache entry.
func (c *Cache) Set(domain string, available bool) {
	c.SetWithExpiry(domain, available, "")
}

// SetWithExpiry stores a cache entry with expiration date.
func (c *Cache) SetWithExpiry(domain string, available bool, expiresAt string) {
	if c.cfg.NoCache {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.Entries[domain] = Entry{
		Available: available,
		CheckedAt: time.Now(),
		ExpiresAt: expiresAt,
	}
}
