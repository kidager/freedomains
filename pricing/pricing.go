package pricing

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	// NameSilo API for real-time pricing (requires API key)
	nameSiloBaseURL   = "https://www.namesilo.com/api/"
	envNameSiloAPIKey = "NAMESILO_API_KEY" //nolint:gosec // Not a credential, just the env var name

	// Cloudflare at-cost pricing API (third-party, no key needed)
	cloudflarePricingURL = "https://cfdomainpricing.com/prices.json"

	// ISO 4217 currency codes used by the pricing data.
	currencyUSD = "USD"
	currencyEUR = "EUR"

	// TLD constants reused as map keys / in tests to avoid goconst dupes.
	tldCom = "com"
	tldNet = "net"
)

// cloudflareCache caches the Cloudflare pricing data
var (
	cloudflareCache     map[string]cloudflarePrice
	cloudflareCacheMu   sync.RWMutex
	cloudflareCacheTime time.Time
	cloudflareCacheTTL  = 24 * time.Hour // Cache for 24 hours
)

// cloudflarePrice represents the JSON structure from cfdomainpricing.com
type cloudflarePrice struct {
	Registration float64 `json:"registration"`
	Renewal      float64 `json:"renewal"`
}

// FallbackPrices contains Cloudflare at-cost prices as fallback (USD).
// These are wholesale/registry prices with no markup. The TLD field is
// populated from the map key in init().
// Source: https://cfdomainpricing.com/
var FallbackPrices = map[string]Price{
	// Generic TLDs
	tldCom: {Registration: 10.44, Renewal: 10.44, Currency: currencyUSD, IsEstimate: true},
	tldNet: {Registration: 11.84, Renewal: 11.84, Currency: currencyUSD, IsEstimate: true},
	"org":  {Registration: 7.50, Renewal: 10.11, Currency: currencyUSD, IsEstimate: true},
	"info": {Registration: 17.68, Renewal: 17.68, Currency: currencyUSD, IsEstimate: true},
	"biz":  {Registration: 15.18, Renewal: 15.18, Currency: currencyUSD, IsEstimate: true},

	// Tech TLDs
	"io":   {Registration: 45.00, Renewal: 45.00, Currency: currencyUSD, IsEstimate: true},
	"dev":  {Registration: 10.18, Renewal: 10.18, Currency: currencyUSD, IsEstimate: true},
	"app":  {Registration: 12.18, Renewal: 12.18, Currency: currencyUSD, IsEstimate: true},
	"tech": {Registration: 49.20, Renewal: 49.20, Currency: currencyUSD, IsEstimate: true},
	"ai":   {Registration: 70.00, Renewal: 70.00, Currency: currencyUSD, IsEstimate: true},
	"co":   {Registration: 26.00, Renewal: 26.00, Currency: currencyUSD, IsEstimate: true},

	// Country TLDs
	"uk": {Registration: 4.94, Renewal: 4.94, Currency: currencyUSD, IsEstimate: true},
	"de": {Registration: 5.91, Renewal: 5.91, Currency: currencyUSD, IsEstimate: true},
	"fr": {Registration: 9.19, Renewal: 9.19, Currency: currencyUSD, IsEstimate: true},
	"nl": {Registration: 6.70, Renewal: 6.70, Currency: currencyUSD, IsEstimate: true},
	"eu": {Registration: 7.85, Renewal: 7.85, Currency: currencyUSD, IsEstimate: true},
	"ca": {Registration: 11.50, Renewal: 11.50, Currency: currencyUSD, IsEstimate: true},
	"au": {Registration: 12.50, Renewal: 12.50, Currency: currencyUSD, IsEstimate: true},

	// New TLDs
	"xyz":    {Registration: 11.18, Renewal: 11.18, Currency: currencyUSD, IsEstimate: true},
	"club":   {Registration: 10.18, Renewal: 10.18, Currency: currencyUSD, IsEstimate: true},
	"online": {Registration: 29.18, Renewal: 29.18, Currency: currencyUSD, IsEstimate: true},
	"site":   {Registration: 25.18, Renewal: 25.18, Currency: currencyUSD, IsEstimate: true},
	"store":  {Registration: 49.18, Renewal: 49.18, Currency: currencyUSD, IsEstimate: true},
}

func init() {
	for k, v := range FallbackPrices {
		v.TLD = k
		FallbackPrices[k] = v
	}
}

// Client provides access to pricing APIs.
type Client struct {
	apiKey     string
	httpClient *http.Client
	useAPI     bool
}

// NewClient creates a new pricing client.
// If NAMESILO_API_KEY is set, it will use NameSilo API first.
func NewClient() *Client {
	apiKey := os.Getenv(envNameSiloAPIKey)
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		useAPI: apiKey != "",
	}
}

// IsAPIConfigured returns true if NameSilo API key is set.
func (c *Client) IsAPIConfigured() bool {
	return c.useAPI
}

// GetPrice retrieves pricing for a TLD.
// Priority: 1) NameSilo API (if key set), 2) Cloudflare API, 3) Fallback prices
func (c *Client) GetPrice(tld string) (*Price, error) {
	tld = strings.ToLower(tld)

	// 1. Try NameSilo API if configured
	if c.useAPI {
		if price, err := c.getPriceFromNameSilo(tld); err == nil && price != nil {
			return price, nil
		}
		// Fall through to Cloudflare on error
	}

	// 2. Try Cloudflare pricing API
	if price := c.getCloudflarePrice(tld); price != nil {
		return price, nil
	}

	// 3. Fall back to hardcoded prices
	return c.getFallbackPrice(tld)
}

// getPriceFromNameSilo fetches real-time pricing from NameSilo API.
func (c *Client) getPriceFromNameSilo(tld string) (*Price, error) {
	url := nameSiloBaseURL + "getPrices?version=1&type=xml&key=" + c.apiKey

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	// Parse NameSilo XML response
	var result nameSiloResponse
	if err := xml.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.Reply.Code != 300 {
		return nil, nil // API error, fall back to other sources
	}

	// Look for the TLD in the response
	// NameSilo returns prices in a nested structure
	if price, ok := result.Reply.Prices[tld]; ok {
		return &Price{
			TLD:          tld,
			Registration: price.Registration,
			Renewal:      price.Renewal,
			Transfer:     price.Transfer,
			Currency:     currencyUSD,
			IsEstimate:   false,
		}, nil
	}

	return nil, nil // TLD not found in NameSilo response
}

// nameSiloResponse represents the NameSilo API response structure.
type nameSiloResponse struct {
	XMLName xml.Name `xml:"namesilo"`
	Reply   struct {
		Code   int                       `xml:"code"`
		Detail string                    `xml:"detail"`
		Prices map[string]nameSiloPrice  `xml:",any"`
	} `xml:"reply"`
}

// nameSiloPrice represents pricing for a single TLD from NameSilo.
type nameSiloPrice struct {
	Registration float64 `xml:"registration"`
	Renewal      float64 `xml:"renew"`
	Transfer     float64 `xml:"transfer"`
}

// getCloudflarePrice fetches pricing from the Cloudflare pricing API.
func (c *Client) getCloudflarePrice(tld string) *Price {
	// Check cache first
	cloudflareCacheMu.RLock()
	if cloudflareCache != nil && time.Since(cloudflareCacheTime) < cloudflareCacheTTL {
		if price, ok := cloudflareCache[tld]; ok {
			cloudflareCacheMu.RUnlock()
			return &Price{
				TLD:          tld,
				Registration: price.Registration,
				Renewal:      price.Renewal,
				Currency:     currencyUSD,
				IsEstimate:   false, // Real Cloudflare at-cost price
			}
		}
		cloudflareCacheMu.RUnlock()
		return nil
	}
	cloudflareCacheMu.RUnlock()

	// Fetch fresh data
	c.refreshCloudflareCache()

	// Try again after refresh
	cloudflareCacheMu.RLock()
	defer cloudflareCacheMu.RUnlock()
	if price, ok := cloudflareCache[tld]; ok {
		return &Price{
			TLD:          tld,
			Registration: price.Registration,
			Renewal:      price.Renewal,
			Currency:     currencyUSD,
			IsEstimate:   false,
		}
	}

	return nil
}

// refreshCloudflareCache fetches the latest pricing data from cfdomainpricing.com
func (c *Client) refreshCloudflareCache() {
	cloudflareCacheMu.Lock()
	defer cloudflareCacheMu.Unlock()

	// Double-check after acquiring write lock
	if cloudflareCache != nil && time.Since(cloudflareCacheTime) < cloudflareCacheTTL {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cloudflarePricingURL, nil)
	if err != nil {
		return
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return
	}

	var prices map[string]cloudflarePrice
	if err := json.NewDecoder(resp.Body).Decode(&prices); err != nil {
		return
	}

	cloudflareCache = prices
	cloudflareCacheTime = time.Now()
}

// getFallbackPrice returns pricing from our hardcoded Cloudflare at-cost table.
func (c *Client) getFallbackPrice(tld string) (*Price, error) {
	tld = strings.ToLower(tld)
	if price, ok := FallbackPrices[tld]; ok {
		return &price, nil
	}

	// Default estimate for unknown TLDs
	return &Price{
		TLD:          tld,
		Registration: 15.00,
		Renewal:      15.00,
		Currency:     currencyUSD,
		IsEstimate:   true,
	}, nil
}

// IsConfigured returns true if any pricing source is available (always true).
func IsConfigured() bool {
	return true
}

// HasAPIKey returns true if the NameSilo API key is set.
func HasAPIKey() bool {
	return os.Getenv(envNameSiloAPIKey) != ""
}

// IsUsingLiveData returns true if we have cached live Cloudflare pricing data.
func IsUsingLiveData() bool {
	cloudflareCacheMu.RLock()
	defer cloudflareCacheMu.RUnlock()
	return cloudflareCache != nil && time.Since(cloudflareCacheTime) < cloudflareCacheTTL
}
