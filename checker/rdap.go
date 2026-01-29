package checker

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/kidager/freedomains/cache"
	"github.com/kidager/freedomains/config"
	"github.com/kidager/freedomains/domain"
)

const eventExpiration = "expiration"

// RDAPChecker checks domain availability via RDAP protocol.
type RDAPChecker struct {
	cfg     *config.Config
	cache   *cache.Cache
	client  *http.Client
	baseURL string
}

// NewRDAPChecker creates a new RDAP checker.
func NewRDAPChecker(cfg *config.Config, c *cache.Cache, client *http.Client, baseURL string) *RDAPChecker {
	return &RDAPChecker{
		cfg:     cfg,
		cache:   c,
		client:  client,
		baseURL: baseURL,
	}
}

// Check returns (available, fromCache).
func (c *RDAPChecker) Check(d string) (bool, bool) {
	// Check if domain is known to be reserved
	if domain.IsReserved(d) {
		return false, false
	}

	// Check cache first
	if available, cached := c.cache.Get(d); cached {
		return available, true
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+d, nil)
	if err != nil {
		return false, false
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false, false
	}
	defer func() { _ = resp.Body.Close() }()

	available := resp.StatusCode == 404

	// Double-check with DNS if RDAP says available (catches reserved domains)
	if available && !VerifyNotRegisteredViaDNS(d) {
		available = false
	}

	c.cache.Set(d, available)
	return available, false
}

// CheckFull returns full domain result.
func (c *RDAPChecker) CheckFull(d string) domain.Result {
	// Check if reserved
	if domain.IsReserved(d) {
		return domain.Result{Domain: d, Available: false, Error: "registry reserved"}
	}

	// If WHOIS requested, always fetch fresh to get complete data
	if c.cfg.ShowWhois {
		return c.checkFullWithWhois(d)
	}

	// Check cache first (with expiration info)
	if entry, cached := c.cache.GetEntry(d); cached {
		return domain.Result{
			Domain:    d,
			Available: entry.Available,
			ExpiresAt: entry.ExpiresAt,
			Cached:    true,
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+d, nil)
	if err != nil {
		return domain.Result{Domain: d, Error: err.Error()}
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return domain.Result{Domain: d, Error: err.Error()}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == 404 {
		// Double-check with DNS
		if !VerifyNotRegisteredViaDNS(d) {
			c.cache.SetWithExpiry(d, false, "")
			return domain.Result{Domain: d, Available: false, Error: "has DNS records"}
		}
		c.cache.SetWithExpiry(d, true, "")
		return domain.Result{Domain: d, Available: true}
	}

	var rdapResponse rdapDomainResponse
	result := domain.Result{Domain: d, Available: false}

	if err := json.NewDecoder(resp.Body).Decode(&rdapResponse); err == nil {
		for _, event := range rdapResponse.Events {
			if event.EventAction == eventExpiration {
				result.ExpiresAt = ParseDate(event.EventDate)
			}
		}
		result.Registrar = extractRegistrar(rdapResponse.Entities)
	}

	c.cache.SetWithExpiry(d, false, result.ExpiresAt)
	return result
}

// checkFullWithWhois fetches full RDAP data including WHOIS info.
func (c *RDAPChecker) checkFullWithWhois(d string) domain.Result {
	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+d, nil)
	if err != nil {
		return domain.Result{Domain: d, Error: err.Error()}
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return domain.Result{Domain: d, Error: err.Error()}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == 404 {
		// Double-check with DNS
		if !VerifyNotRegisteredViaDNS(d) {
			c.cache.SetWithExpiry(d, false, "")
			return domain.Result{Domain: d, Available: false, Error: "has DNS records"}
		}
		c.cache.SetWithExpiry(d, true, "")
		return domain.Result{Domain: d, Available: true}
	}

	var rdapResponse rdapFullResponse
	if err := json.NewDecoder(resp.Body).Decode(&rdapResponse); err != nil {
		return domain.Result{Domain: d, Available: false, Error: err.Error()}
	}

	// Build WHOIS info from full response
	whoisInfo := domain.WHOISInfo{Domain: rdapResponse.LDHName}
	var expiresAt string

	for _, event := range rdapResponse.Events {
		switch event.EventAction {
		case eventExpiration:
			expiresAt = ParseDate(event.EventDate)
			whoisInfo.ExpiresDate = expiresAt
		case "registration":
			whoisInfo.CreatedDate = ParseDate(event.EventDate)
		case "last changed":
			whoisInfo.UpdatedDate = ParseDate(event.EventDate)
		}
	}

	whoisInfo.Registrar = extractRegistrar(rdapResponse.Entities)

	if len(rdapResponse.Status) > 0 {
		whoisInfo.Status = strings.Join(rdapResponse.Status, ", ")
	}

	for _, ns := range rdapResponse.NameServers {
		whoisInfo.NameServers = append(whoisInfo.NameServers, strings.ToLower(ns.LDHName))
	}

	result := domain.Result{
		Domain:    d,
		Available: false,
		ExpiresAt: expiresAt,
		Registrar: whoisInfo.Registrar,
		WHOIS:     &whoisInfo,
	}

	c.cache.SetWithExpiry(d, false, expiresAt)
	return result
}

// RDAP response types
type rdapDomainResponse struct {
	Events   []rdapEvent  `json:"events"`
	Entities []rdapEntity `json:"entities"`
	Status   []string     `json:"status"`
}

type rdapFullResponse struct {
	LDHName     string          `json:"ldhName"`
	Events      []rdapEvent     `json:"events"`
	Entities    []rdapEntity    `json:"entities"`
	Status      []string        `json:"status"`
	NameServers []rdapNameServer `json:"nameservers"`
}

type rdapEvent struct {
	EventAction string `json:"eventAction"`
	EventDate   string `json:"eventDate"`
}

type rdapEntity struct {
	Roles      []string `json:"roles"`
	VCardArray []any    `json:"vcardArray"`
}

type rdapNameServer struct {
	LDHName string `json:"ldhName"`
}

// extractRegistrar extracts registrar name from RDAP entities.
func extractRegistrar(entities []rdapEntity) string {
	for _, entity := range entities {
		for _, role := range entity.Roles {
			if role == "registrar" {
				vcard := entity.VCardArray
				if len(vcard) > 1 {
					if props, ok := vcard[1].([]any); ok {
						for _, prop := range props {
							if propArr, ok := prop.([]any); ok && len(propArr) >= 4 {
								if propArr[0] == "fn" {
									if name, ok := propArr[3].(string); ok {
										return name
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return ""
}
