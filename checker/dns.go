package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kidager/freedomains/cache"
	"github.com/kidager/freedomains/config"
	"github.com/kidager/freedomains/domain"
)

// DNSChecker checks domain availability via DNS.
type DNSChecker struct {
	cfg    *config.Config
	cache  *cache.Cache
	client *http.Client
}

// NewDNSChecker creates a new DNS checker.
func NewDNSChecker(cfg *config.Config, c *cache.Cache, client *http.Client) *DNSChecker {
	return &DNSChecker{
		cfg:    cfg,
		cache:  c,
		client: client,
	}
}

// Check returns (available, fromCache).
func (c *DNSChecker) Check(d string) (bool, bool) {
	// Check cache first
	if available, cached := c.cache.Get(d); cached {
		return available, true
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://dns.google/resolve?name=%s&type=A", d), nil)
	if err != nil {
		return false, false
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false, false
	}
	defer func() { _ = resp.Body.Close() }()

	var result struct {
		Status int `json:"Status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, false
	}

	// Status 3 = NXDOMAIN (domain doesn't exist)
	available := result.Status == 3
	c.cache.Set(d, available)
	return available, false
}

// CheckFull returns full domain result.
func (c *DNSChecker) CheckFull(d string) domain.Result {
	// Check cache first
	if entry, cached := c.cache.GetEntry(d); cached {
		return domain.Result{
			Domain:    d,
			Available: entry.Available,
			Cached:    true,
		}
	}

	available, _ := c.Check(d)
	return domain.Result{
		Domain:    d,
		Available: available,
	}
}
