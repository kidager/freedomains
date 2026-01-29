// Package domain provides domain-related types and utilities.
package domain

// Result represents the result of checking a single domain.
type Result struct {
	Domain          string     `json:"domain"`
	Available       bool       `json:"available"`
	ExpiresAt       string     `json:"expires_at,omitempty"`
	Registrar       string     `json:"registrar,omitempty"`
	WHOIS           *WHOISInfo `json:"whois,omitempty"`
	Cached          bool       `json:"cached,omitempty"`
	Error           string     `json:"error,omitempty"`
	ExpiringSoon    bool       `json:"expiring_soon,omitempty"`
	DaysUntilExpiry int        `json:"days_until_expiry,omitempty"`
	Price           *PriceInfo `json:"price,omitempty"`
}

// PriceInfo contains domain pricing information.
type PriceInfo struct {
	Registration float64 `json:"registration"`
	Renewal      float64 `json:"renewal"`
	Currency     string  `json:"currency"`
	IsEstimate   bool    `json:"is_estimate,omitempty"`
}

// WHOISInfo contains parsed WHOIS information.
type WHOISInfo struct {
	Domain      string   `json:"domain,omitempty"`
	Registrar   string   `json:"registrar,omitempty"`
	CreatedDate string   `json:"created_date,omitempty"`
	UpdatedDate string   `json:"updated_date,omitempty"`
	ExpiresDate string   `json:"expires_date,omitempty"`
	Status      string   `json:"status,omitempty"`
	NameServers []string `json:"name_servers,omitempty"`
}
