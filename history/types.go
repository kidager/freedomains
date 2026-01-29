// Package history provides historical WHOIS lookup functionality.
package history

// HistoricalRecord represents a single historical WHOIS record.
type HistoricalRecord struct {
	Date       string `json:"date"`
	Registrar  string `json:"registrar,omitempty"`
	NameServer string `json:"name_server,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
	ExpiresAt  string `json:"expires_at,omitempty"`
}

// WhoxyResponse represents the API response from Whoxy.
type WhoxyResponse struct {
	Status        int    `json:"status"`
	StatusDesc    string `json:"status_desc,omitempty"`
	DomainName    string `json:"domain_name,omitempty"`
	QueryTime     string `json:"query_time,omitempty"`
	HistoryCount  int    `json:"whois_records_count,omitempty"`
	HistoryLimit  int    `json:"whois_records_limit,omitempty"`
	HistoryOffset int    `json:"whois_records_offset,omitempty"`
	Records       []struct {
		WhoisRecord struct {
			Date       string `json:"date_captured"`
			Registrar  struct {
				Name string `json:"registrar_name"`
			} `json:"registrar_contact,omitempty"`
			CreatedDate string `json:"create_date,omitempty"`
			ExpiryDate  string `json:"expiry_date,omitempty"`
			NameServers []struct {
				Server string `json:"nameserver"`
			} `json:"name_servers,omitempty"`
		} `json:"whois_record"`
	} `json:"whois_records,omitempty"`
	BalanceLeft float64 `json:"balance,omitempty"`
}

// WhoxyBalanceResponse represents the balance check response.
type WhoxyBalanceResponse struct {
	Status          int     `json:"status"`
	StatusDesc      string  `json:"status_desc,omitempty"`
	LiveBalance     float64 `json:"live_whois_balance,omitempty"`
	HistoryBalance  float64 `json:"history_whois_balance,omitempty"`
	ReverseBalance  float64 `json:"reverse_whois_balance,omitempty"`
}
