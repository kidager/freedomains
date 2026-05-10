// Package pricing provides domain pricing lookup functionality.
package pricing

// Price represents domain pricing information.
type Price struct {
	TLD          string  `json:"tld"`
	Registration float64 `json:"registration"`
	Renewal      float64 `json:"renewal"`
	Transfer     float64 `json:"transfer,omitempty"`
	Currency     string  `json:"currency"`
	IsEstimate   bool    `json:"is_estimate,omitempty"`
}

// ConvertToEUR converts the price from USD to EUR using an approximate rate.
func (p *Price) ConvertToEUR() *Price {
	if p.Currency == currencyEUR {
		return p
	}

	const usdToEurRate = 0.92

	return &Price{
		TLD:          p.TLD,
		Registration: p.Registration * usdToEurRate,
		Renewal:      p.Renewal * usdToEurRate,
		Transfer:     p.Transfer * usdToEurRate,
		Currency:     currencyEUR,
		IsEstimate:   p.IsEstimate,
	}
}

// NameSiloResponse represents the API response from NameSilo.
type NameSiloResponse struct {
	Reply struct {
		Code   int    `xml:"code"`
		Detail string `xml:"detail"`
		// Price data varies by endpoint
	} `xml:"reply"`
}
