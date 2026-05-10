// Package servers provides RDAP and WHOIS server mappings and discovery.
package servers

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

// RDAPServers maps TLDs to their RDAP endpoints.
// Only include servers that are known to be working.
var RDAPServers = map[string]string{
	"com":  "https://rdap.verisign.com/com/v1/domain/",
	"net":  "https://rdap.verisign.com/net/v1/domain/",
	"org":  "https://rdap.publicinterestregistry.org/rdap/domain/",
	"dev":  "https://rdap.nic.google/domain/",
	"app":  "https://rdap.nic.google/domain/",
	"xyz":  "https://rdap.centralnic.com/xyz/domain/",
	"cc":   "https://rdap.verisign.com/cc/v1/domain/",
	"tv":   "https://rdap.verisign.com/tv/v1/domain/",
	"name": "https://rdap.verisign.com/name/v1/domain/",
	"biz":  "https://rdap.nic.biz/domain/",
	"uk":   "https://rdap.nominet.uk/uk/domain/",
	"de":   "https://rdap.denic.de/domain/",
	"fr":   "https://rdap.nic.fr/domain/",
	"nl":   "https://rdap.sidn.nl/domain/",
	"ch":   "https://rdap.nic.ch/domain/",
	"au":   "https://rdap.auda.org.au/domain/",
	"ca":   "https://rdap.ca.fury.ca/rdap/domain/",
	"br":   "https://rdap.registro.br/domain/",
}

// WHOISServers maps TLDs to their WHOIS servers.
var WHOISServers = map[string]string{
	// TLDs with broken RDAP servers (fall back to WHOIS)
	"io":   "whois.nic.io",
	"ai":   "whois.nic.ai",
	"gg":   "whois.gg",
	"to":   "whois.tonic.to",
	"be":   "whois.dns.be",
	"at":   "whois.nic.at",
	"jp":   "whois.jprs.jp",
	"in":   "whois.registry.in",
	"info": "whois.afilias.net",
	"me":   "whois.nic.me",
	// African TLDs
	"tn": "whois.ati.tn",
	"ma": "whois.registre.ma",
	"dz": "whois.nic.dz",
	"ly": "whois.nic.ly",
	"eg": "whois.ripe.net",
	"za": "whois.registry.net.za",
	"ke": "whois.kenic.or.ke",
	"ng": "whois.nic.net.ng",
	"gh": "whois.nic.gh",
	"mu": "whois.nic.mu",
	"es": "whois.nic.es",
	"it": "whois.nic.it",
	"pt": "whois.dns.pt",
	"pl": "whois.dns.pl",
	"cz": "whois.nic.cz",
	"ru": "whois.tcinet.ru",
	"ua": "whois.ua",
	"tr": "whois.nic.tr",
	"mx": "whois.mx",
	"ar": "whois.nic.ar",
	"cl": "whois.nic.cl",
	"pe": "whois.nic.pe",
	"co": "whois.registry.co",
	"eu": "whois.eu",
	"ve": "whois.nic.ve",
	"kr": "whois.kr",
	"cn": "whois.cnnic.cn",
	"tw": "whois.twnic.net.tw",
	"hk": "whois.hkirc.hk",
	"sg": "whois.sgnic.sg",
	"my": "whois.mynic.my",
	"th": "whois.thnic.co.th",
	"id": "whois.id",
	"ph": "whois.nic.ph",
	"vn": "whois.nic.vn",
	"nz": "whois.irs.net.nz",
	"ae": "whois.aeda.net.ae",
	"sa": "whois.nic.net.sa",
	"il": "whois.isoc.org.il",
	"se": "whois.iis.se",
	"no": "whois.norid.no",
	"dk": "whois.dk-hostmaster.dk",
	"fi": "whois.fi",
	"ie": "whois.weare.ie",
	"is": "whois.isnic.is",
}

// DiscoverRDAP discovers the RDAP server for a TLD via IANA bootstrap.
func DiscoverRDAP(tld string, timeout time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://data.iana.org/rdap/dns.json", nil)
	if err != nil {
		return ""
	}

	client := &http.Client{}
	resp, err := client.Do(req) // #nosec G704 -- target URL is the hardcoded IANA RDAP bootstrap endpoint above
	if err != nil {
		return ""
	}
	defer func() { _ = resp.Body.Close() }()

	var bootstrap struct {
		Services [][]interface{} `json:"services"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&bootstrap); err != nil {
		return ""
	}

	for _, service := range bootstrap.Services {
		if len(service) < 2 {
			continue
		}
		tlds, ok := service[0].([]interface{})
		if !ok {
			continue
		}
		urls, ok := service[1].([]interface{})
		if !ok || len(urls) == 0 {
			continue
		}
		for _, t := range tlds {
			if tldStr, ok := t.(string); ok && strings.EqualFold(tldStr, tld) {
				if url, ok := urls[0].(string); ok {
					return strings.TrimSuffix(url, "/") + "/domain/"
				}
			}
		}
	}
	return ""
}

// DiscoverWHOIS discovers the WHOIS server for a TLD via IANA.
func DiscoverWHOIS(tld string, timeout time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", "whois.iana.org:43")
	if err != nil {
		return ""
	}
	defer func() { _ = conn.Close() }()

	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return ""
	}
	_, _ = fmt.Fprintf(conn, "%s\r\n", tld)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.ToLower(scanner.Text())
		if strings.HasPrefix(line, "whois:") {
			server := strings.TrimSpace(strings.TrimPrefix(line, "whois:"))
			if server != "" {
				return server
			}
		}
	}
	return ""
}

// IsTLDValid checks if a TLD exists by looking up its NS records.
func IsTLDValid(tld string, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	resolver := &net.Resolver{}
	// Check if the TLD has NS records (all valid TLDs do)
	_, err := resolver.LookupNS(ctx, tld+".")
	return err == nil
}

// GetServers returns the RDAP URL, WHOIS server, and method for a TLD.
// It first checks static maps, then discovers dynamically if needed.
// Returns method "INVALID" if the TLD doesn't exist.
func GetServers(tld string, timeout time.Duration) (rdapURL, whoisServer, method string) {
	rdapURL, hasRDAP := RDAPServers[tld]
	whoisServer, hasWHOIS := WHOISServers[tld]

	if !hasRDAP {
		rdapURL = DiscoverRDAP(tld, timeout)
		if rdapURL != "" {
			hasRDAP = true
		}
	}

	if !hasWHOIS && !hasRDAP {
		whoisServer = DiscoverWHOIS(tld, timeout)
		if whoisServer != "" {
			hasWHOIS = true
		}
	}

	switch {
	case hasRDAP:
		method = "RDAP"
	case hasWHOIS:
		method = "WHOIS"
	default:
		// Before falling back to DNS, verify the TLD exists
		if !IsTLDValid(tld, timeout) {
			method = "INVALID"
		} else {
			method = "DNS"
		}
	}

	return rdapURL, whoisServer, method
}
