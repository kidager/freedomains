package domain

import "strings"

// ReservedDomains contains 2-letter domains reserved by TLD registries.
// Source: AFNIC naming policies, ICANN reserved codes
var ReservedDomains = map[string][]string{
	// French territories - reserved by AFNIC (includes ISO 3166-1 alpha-2 codes)
	"fr": {
		// French territory codes
		"fr", "re", "pm", "yt", "tf", "wf", "nc", "pf", "mf", "gp", "mq", "gf", "bl", "sx",
		// Common ISO 3166-1 alpha-2 codes that are reserved
		"co", "eu", "uk", "us", "de", "it", "es", "pt", "nl", "be", "ch", "at", "pl", "cz",
		"ru", "ua", "cn", "jp", "kr", "in", "au", "nz", "ca", "mx", "br", "ar", "za", "eg",
		"ae", "sa", "il", "tr", "se", "no", "dk", "fi", "ie", "gr", "hu", "ro", "bg", "sk",
		"si", "hr", "rs", "ba", "mk", "al", "me", "xk", "cy", "mt", "lu", "li", "mc", "ad",
		"sm", "va", "is", "ee", "lv", "lt", "by", "md", "ge", "am", "az", "kz", "uz", "tm",
		"kg", "tj", "af", "pk", "bd", "np", "lk", "mm", "th", "vn", "my", "sg", "id", "ph",
		"tw", "hk", "mo", "mn", "kp",
	},
	"re": {"fr", "re", "pm", "yt", "tf", "wf", "co"},
	"pm": {"fr", "re", "pm", "yt", "tf", "wf", "co"},
	"yt": {"fr", "re", "pm", "yt", "tf", "wf", "co"},
	"tf": {"fr", "re", "pm", "yt", "tf", "wf", "co"},
	"wf": {"fr", "re", "pm", "yt", "tf", "wf", "co"},
}

// IsValidName checks if a string is a valid domain name label.
func IsValidName(s string) bool {
	if s == "" {
		return false
	}
	// Domain labels cannot start or end with a hyphen
	if s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	for _, c := range s {
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		isHyphen := c == '-'
		if !isLower && !isDigit && !isHyphen {
			return false
		}
	}
	return true
}

// IsReserved checks if a domain is known to be reserved by the registry.
func IsReserved(domain string) bool {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return false
	}
	name := parts[0]
	tld := parts[len(parts)-1]

	if reserved, ok := ReservedDomains[tld]; ok {
		for _, r := range reserved {
			if name == r {
				return true
			}
		}
	}
	return false
}
