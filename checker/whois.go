package checker

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/kidager/freedomains/cache"
	"github.com/kidager/freedomains/config"
	"github.com/kidager/freedomains/domain"
)

// WHOISChecker checks domain availability via WHOIS protocol.
type WHOISChecker struct {
	cfg    *config.Config
	cache  *cache.Cache
	server string
}

// NewWHOISChecker creates a new WHOIS checker.
func NewWHOISChecker(cfg *config.Config, c *cache.Cache, server string) *WHOISChecker {
	return &WHOISChecker{
		cfg:    cfg,
		cache:  c,
		server: server,
	}
}

// Check returns (available, fromCache).
func (c *WHOISChecker) Check(d string) (bool, bool) {
	// Check if domain is known to be reserved
	if domain.IsReserved(d) {
		return false, false
	}

	// Check cache first
	if available, cached := c.cache.Get(d); cached {
		return available, true
	}

	response, err := c.queryWHOIS(d)
	if err != nil {
		return false, false
	}

	available := IsAvailableResponse(response)

	// Double-check with DNS if WHOIS says available (catches reserved domains)
	if available && !VerifyNotRegisteredViaDNS(d) {
		available = false
	}

	c.cache.Set(d, available)
	return available, false
}

// CheckFull returns full domain result.
func (c *WHOISChecker) CheckFull(d string) domain.Result {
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

	response, err := c.queryWHOIS(d)
	if err != nil {
		return domain.Result{Domain: d, Error: err.Error()}
	}

	// Check if available
	if IsAvailableResponse(response) {
		// Double-check with DNS
		if !VerifyNotRegisteredViaDNS(d) {
			c.cache.SetWithExpiry(d, false, "")
			return domain.Result{Domain: d, Available: false, Error: "has DNS records"}
		}
		c.cache.SetWithExpiry(d, true, "")
		return domain.Result{Domain: d, Available: true}
	}

	// Parse WHOIS info for basic fields
	whoisInfo := ParseWHOISResponse(response)
	result := domain.Result{
		Domain:    d,
		Available: false,
		ExpiresAt: whoisInfo.ExpiresDate,
		Registrar: whoisInfo.Registrar,
	}

	c.cache.SetWithExpiry(d, false, result.ExpiresAt)
	return result
}

// checkFullWithWhois fetches complete WHOIS data.
func (c *WHOISChecker) checkFullWithWhois(d string) domain.Result {
	response, err := c.queryWHOIS(d)
	if err != nil {
		return domain.Result{Domain: d, Error: err.Error()}
	}

	// Check if available
	if IsAvailableResponse(response) {
		// Double-check with DNS
		if !VerifyNotRegisteredViaDNS(d) {
			c.cache.SetWithExpiry(d, false, "")
			return domain.Result{Domain: d, Available: false, Error: "has DNS records"}
		}
		c.cache.SetWithExpiry(d, true, "")
		return domain.Result{Domain: d, Available: true}
	}

	// Parse full WHOIS info
	whoisInfo := ParseWHOISResponse(response)
	result := domain.Result{
		Domain:    d,
		Available: false,
		ExpiresAt: whoisInfo.ExpiresDate,
		Registrar: whoisInfo.Registrar,
		WHOIS:     &whoisInfo,
	}

	c.cache.SetWithExpiry(d, false, result.ExpiresAt)
	return result
}

// queryWHOIS performs a WHOIS query and returns the response.
func (c *WHOISChecker) queryWHOIS(d string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.Timeout)
	defer cancel()

	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", c.server+":43")
	if err != nil {
		return "", err
	}
	defer func() { _ = conn.Close() }()

	if err := conn.SetDeadline(time.Now().Add(c.cfg.Timeout)); err != nil {
		return "", err
	}
	_, _ = fmt.Fprintf(conn, "%s\r\n", d)

	var response strings.Builder
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		response.WriteString(scanner.Text())
		response.WriteString("\n")
	}

	return response.String(), nil
}

// WHOIS field extraction patterns
// Note: [.\s]* handles formats like "Domain name.........:" used by some TLDs (e.g., .tn)
var (
	domainPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^domain\s*name[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^domain[.\s]*:\s*(.+)`),
	}
	registrarPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^registrar[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^sponsoring\s*registrar[.\s]*:\s*(.+)`),
	}
	createdPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^creation\s*date[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^created[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^registered[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^registration\s*date[.\s]*:\s*(.+)`),
	}
	updatedPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^updated\s*date[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^last\s*updated?[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^modified[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^last\s*modified[.\s]*:\s*(.+)`),
	}
	statusPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^domain\s*status[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^status[.\s]*:\s*(.+)`),
	}
	nameServerPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^name\s*server[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^nserver[.\s]*:\s*(.+)`),
		regexp.MustCompile(`(?i)^dns\d*[.\s]*:\s*(.+)`),
	}
)

// ParseWHOISResponse extracts structured information from a WHOIS response.
func ParseWHOISResponse(response string) domain.WHOISInfo {
	info := domain.WHOISInfo{}
	if response == "" {
		return info
	}

	lines := strings.Split(response, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Domain name
		if info.Domain == "" {
			for _, pattern := range domainPatterns {
				if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
					info.Domain = strings.TrimSpace(matches[1])
					break
				}
			}
			if info.Domain != "" {
				continue
			}
		}

		// Registrar
		if info.Registrar == "" {
			for _, pattern := range registrarPatterns {
				if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
					info.Registrar = strings.TrimSpace(matches[1])
					break
				}
			}
			if info.Registrar != "" {
				continue
			}
		}

		// Created date
		if info.CreatedDate == "" {
			for _, pattern := range createdPatterns {
				if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
					info.CreatedDate = ParseDate(strings.TrimSpace(matches[1]))
					break
				}
			}
		}

		// Updated date
		if info.UpdatedDate == "" {
			for _, pattern := range updatedPatterns {
				if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
					info.UpdatedDate = ParseDate(strings.TrimSpace(matches[1]))
					break
				}
			}
		}

		// Expiry date
		if info.ExpiresDate == "" {
			for _, pattern := range ExpiryPatterns {
				if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
					info.ExpiresDate = ParseDate(strings.TrimSpace(matches[1]))
					break
				}
			}
		}

		// Status (only capture first one)
		if info.Status == "" {
			for _, pattern := range statusPatterns {
				if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
					info.Status = strings.TrimSpace(matches[1])
					break
				}
			}
			if info.Status != "" {
				continue
			}
		}

		// Name servers (collect all)
		for _, pattern := range nameServerPatterns {
			if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
				ns := strings.ToLower(strings.TrimSpace(matches[1]))
				info.NameServers = append(info.NameServers, ns)
				break
			}
		}
	}

	return info
}
