// Package checker provides domain availability checking.
package checker

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/kidager/freedomains/cache"
	"github.com/kidager/freedomains/config"
	"github.com/kidager/freedomains/domain"
	"github.com/kidager/freedomains/ratelimit"
	"github.com/kidager/freedomains/servers"
)

// errHasDNSRecords is the error message returned when a domain reports as
// unregistered upstream but DNS resolution finds active records.
const errHasDNSRecords = "has DNS records"

// Checker is the interface for domain availability checking.
type Checker interface {
	// Check returns (available, fromCache)
	Check(domain string) (bool, bool)
	// CheckFull returns full domain result with WHOIS info if requested
	CheckFull(domain string) domain.Result
}

// Factory creates appropriate checkers for TLDs.
type Factory struct {
	cfg          *config.Config
	cache        *cache.Cache
	client       *http.Client
	RateLimiter  *ratelimit.Handler
}

// NewFactory creates a new checker factory.
func NewFactory(cfg *config.Config, c *cache.Cache) *Factory {
	return &Factory{
		cfg:         cfg,
		cache:       c,
		client:      &http.Client{Timeout: cfg.Timeout},
		RateLimiter: ratelimit.NewHandler(true), // Interactive by default
	}
}

// SetRateLimiter sets a custom rate limiter.
func (f *Factory) SetRateLimiter(h *ratelimit.Handler) {
	f.RateLimiter = h
}

// CheckWithRetry checks a domain with automatic rate limit handling.
func (f *Factory) CheckWithRetry(d string) domain.Result {
	parts := strings.Split(d, ".")
	if len(parts) < 2 {
		return domain.Result{Domain: d, Error: "invalid domain format"}
	}

	tld := parts[len(parts)-1]

	// Check if this TLD should be skipped
	if f.RateLimiter != nil && f.RateLimiter.ShouldSkip(tld) {
		return domain.Result{Domain: d, Error: "TLD skipped due to rate limiting"}
	}

	chk, _, _, server := f.GetCheckerWithInfo(tld)

	for {
		result := chk.CheckFull(d)

		// Check for rate limit errors
		if isRateLimitError(result.Error) && f.RateLimiter != nil {
			action, backoff := f.RateLimiter.RecordFailure(server, tld)

			switch action {
			case ratelimit.ActionRetry:
				fmt.Printf("  Rate limited, waiting %v before retry...\n", backoff)
				time.Sleep(backoff)
				continue
			case ratelimit.ActionSkip:
				return domain.Result{Domain: d, Error: "TLD skipped due to rate limiting"}
			case ratelimit.ActionCancel:
				return domain.Result{Domain: d, Error: "checking cancelled"}
			}
		}

		// Success or non-rate-limit error
		if f.RateLimiter != nil && result.Error == "" {
			f.RateLimiter.RecordSuccess(server)
		}

		return result
	}
}

// InvalidChecker returns an error for invalid TLDs.
type InvalidChecker struct {
	tld string
}

// Check returns (false, false) for invalid TLDs.
func (c *InvalidChecker) Check(_ string) (bool, bool) {
	return false, false
}

// CheckFull returns an error result for invalid TLDs.
func (c *InvalidChecker) CheckFull(d string) domain.Result {
	return domain.Result{
		Domain: d,
		Error:  fmt.Sprintf("invalid TLD: .%s does not exist", c.tld),
	}
}

// GetChecker returns the appropriate checker and method name for a TLD.
func (f *Factory) GetChecker(extension string) (Checker, string) {
	rdapURL, whoisServer, method := servers.GetServers(extension, f.cfg.Timeout)

	switch method {
	case "RDAP":
		return NewRDAPChecker(f.cfg, f.cache, f.client, rdapURL), method
	case "WHOIS":
		return NewWHOISChecker(f.cfg, f.cache, whoisServer), method
	case "INVALID":
		return &InvalidChecker{tld: extension}, method
	default:
		return NewDNSChecker(f.cfg, f.cache, f.client), method
	}
}

// GetCheckerWithInfo returns checker, method, rdapURL, and whoisServer.
func (f *Factory) GetCheckerWithInfo(extension string) (Checker, string, string, string) {
	rdapURL, whoisServer, method := servers.GetServers(extension, f.cfg.Timeout)

	var checker Checker
	switch method {
	case "RDAP":
		checker = NewRDAPChecker(f.cfg, f.cache, f.client, rdapURL)
	case "WHOIS":
		checker = NewWHOISChecker(f.cfg, f.cache, whoisServer)
	case "INVALID":
		checker = &InvalidChecker{tld: extension}
	default:
		checker = NewDNSChecker(f.cfg, f.cache, f.client)
	}

	return checker, method, rdapURL, whoisServer
}

// AvailablePatterns for availability detection in WHOIS responses.
var AvailablePatterns = []string{
	"no match", "not found", "no data found", "no entries found",
	"nothing found", "no object found", "object not found", "domain not found",
	"status: free", "status: available", "is free", "is available",
	"no such domain", "domain name not known", "unassigned",
	"no information available", "not registered", "not exist",
	"doesn't exist", "does not exist", "no whois information", "nomatch",
	"domain name has not been registered", "domain name is available",
}

// ExpiryPatterns for expiry date extraction.
var ExpiryPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)expir(?:y|ation|es?)[^:]*:\s*(.+)`),
	regexp.MustCompile(`(?i)registry expiry date:\s*(.+)`),
	regexp.MustCompile(`(?i)paid-till:\s*(.+)`),
	regexp.MustCompile(`(?i)valid until:\s*(.+)`),
}

// VerifyNotRegisteredViaDNS does a quick DNS check to verify a domain isn't secretly registered.
// Returns true if domain appears unregistered (no NS records), false if it has DNS records.
func VerifyNotRegisteredViaDNS(d string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resolver := &net.Resolver{}

	// Quick NS record lookup - if domain has NS records, it's delegated (registered)
	_, err := resolver.LookupNS(ctx, d)
	if err == nil {
		return false // Has NS records = registered
	}

	// Also check for A records as fallback
	_, err = resolver.LookupHost(ctx, d)
	return err != nil // No A records = likely unregistered
}

// ParseDate parses various date formats and returns normalized format.
func ParseDate(dateStr string) string {
	formats := []string{
		time.RFC3339, "2006-01-02T15:04:05Z", "2006-01-02",
		"02-Jan-2006", "02/01/2006", "2006.01.02", "02.01.2006",
	}
	for _, format := range formats {
		if t, err := time.Parse(format, strings.TrimSpace(dateStr)); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return strings.TrimSpace(dateStr)
}

// ExtractExpiryDate extracts expiry date from WHOIS response.
func ExtractExpiryDate(whoisResponse string) string {
	for _, pattern := range ExpiryPatterns {
		matches := pattern.FindStringSubmatch(whoisResponse)
		if len(matches) > 1 {
			return ParseDate(strings.TrimSpace(matches[1]))
		}
	}
	return ""
}

// IsAvailableResponse checks if a WHOIS response indicates availability.
func IsAvailableResponse(response string) bool {
	responseLower := strings.ToLower(response)
	for _, pattern := range AvailablePatterns {
		if strings.Contains(responseLower, pattern) {
			return true
		}
	}
	return false
}

// RateLimitPatterns for detecting rate limit errors.
var RateLimitPatterns = []string{
	"rate limit", "too many requests", "quota exceeded",
	"connection refused", "connection reset", "timeout",
	"temporarily unavailable", "try again later", "slow down",
	"429", "503",
}

// isRateLimitError checks if an error message indicates rate limiting.
func isRateLimitError(errMsg string) bool {
	if errMsg == "" {
		return false
	}
	errLower := strings.ToLower(errMsg)
	for _, pattern := range RateLimitPatterns {
		if strings.Contains(errLower, pattern) {
			return true
		}
	}
	return false
}
