package history

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

const (
	whoxyBaseURL    = "https://api.whoxy.com/"
	envWhoxyAPIKey  = "WHOXY_API_KEY" //nolint:gosec // Not a credential, just the env var name
)

// Client provides access to the Whoxy API.
type Client struct {
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a new Whoxy API client.
// Returns nil if no API key is configured.
func NewClient() *Client {
	apiKey := os.Getenv(envWhoxyAPIKey)
	if apiKey == "" {
		return nil
	}

	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetBalance retrieves the current API balance.
func (c *Client) GetBalance() (float64, error) {
	url := fmt.Sprintf("%s?key=%s&account=balance", whoxyBaseURL, c.apiKey)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req) // #nosec G704 -- whoxyBaseURL is a constant; only the API key is interpolated
	if err != nil {
		return 0, fmt.Errorf("failed to check balance: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var result WhoxyBalanceResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode balance response: %w", err)
	}

	if result.Status != 1 {
		return 0, fmt.Errorf("API error: %s", result.StatusDesc)
	}

	return result.HistoryBalance, nil
}

// GetHistory retrieves historical WHOIS records for a domain.
func (c *Client) GetHistory(domain string) ([]HistoricalRecord, error) {
	url := fmt.Sprintf("%s?key=%s&history=%s", whoxyBaseURL, c.apiKey, domain)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req) // #nosec G704 -- whoxyBaseURL is a constant; the domain query param is the operator-supplied lookup target
	if err != nil {
		return nil, fmt.Errorf("failed to fetch history: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var result WhoxyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode history response: %w", err)
	}

	if result.Status != 1 {
		return nil, fmt.Errorf("API error: %s", result.StatusDesc)
	}

	// Convert to our record format
	records := make([]HistoricalRecord, 0, len(result.Records))
	for _, r := range result.Records {
		wr := r.WhoisRecord
		var ns string
		if len(wr.NameServers) > 0 {
			ns = wr.NameServers[0].Server
		}

		records = append(records, HistoricalRecord{
			Date:       wr.Date,
			Registrar:  wr.Registrar.Name,
			NameServer: ns,
			CreatedAt:  wr.CreatedDate,
			ExpiresAt:  wr.ExpiryDate,
		})
	}

	return records, nil
}

// IsConfigured returns true if the Whoxy API key is set.
func IsConfigured() bool {
	return os.Getenv(envWhoxyAPIKey) != ""
}
