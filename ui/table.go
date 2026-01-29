package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/kidager/freedomains/domain"
	"github.com/kidager/freedomains/history"
	"github.com/kidager/freedomains/pricing"
)

// OutputJSON outputs results as JSON.
func OutputJSON(results []domain.Result) int {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, ErrorStyle.Render("Error: "+err.Error()))
		return 1
	}
	fmt.Println(string(data))
	return 0
}

// OutputTable outputs results as a formatted table.
func OutputTable(results []domain.Result, showWhois bool, expiringDays ...int) int {
	expiringThreshold := 0
	if len(expiringDays) > 0 {
		expiringThreshold = expiringDays[0]
	}
	// Calculate column widths
	domainWidth := 6
	statusWidth := 9
	expiryWidth := 10
	registrarWidth := 9

	for _, r := range results {
		if len(r.Domain) > domainWidth {
			domainWidth = len(r.Domain)
		}
		if len(r.Registrar) > registrarWidth {
			registrarWidth = len(r.Registrar)
		}
	}

	// Cap widths
	if domainWidth > 30 {
		domainWidth = 30
	}
	if registrarWidth > 40 {
		registrarWidth = 40
	}

	// Print header
	fmt.Printf("\n%s\n", TitleStyle.Render("Domain Status"))
	fmt.Println()

	// Table header
	headerFmt := fmt.Sprintf("%%-%ds  %%-%ds  %%-%ds  %%s\n", domainWidth, statusWidth, expiryWidth)
	fmt.Printf(headerFmt, "DOMAIN", "STATUS", "EXPIRES", "REGISTRAR")
	fmt.Println(strings.Repeat("─", domainWidth+statusWidth+expiryWidth+registrarWidth+6))

	// Table rows
	rowFmt := fmt.Sprintf("%%-%ds  %%-%ds  %%-%ds  %%s\n", domainWidth, statusWidth, expiryWidth)
	for _, r := range results {
		var statusStyled string
		switch {
		case r.Error != "":
			statusStyled = ErrorStyle.Render("ERROR")
		case r.Available:
			statusStyled = SuccessStyle.Render("AVAILABLE")
		default:
			statusStyled = ErrorStyle.Render("TAKEN")
		}

		expires := r.ExpiresAt
		if expires == "" {
			expires = "-"
		}

		// Highlight expiring soon
		expiryStyled := expires
		if expiringThreshold > 0 && r.ExpiringSoon {
			if r.DaysUntilExpiry <= 0 {
				expiryStyled = WarningStyle.Render(expires + " ⚠ EXPIRED")
			} else {
				expiryStyled = WarningStyle.Render(fmt.Sprintf("%s ⚠ %dd", expires, r.DaysUntilExpiry))
			}
		}

		registrar := r.Registrar
		if registrar == "" {
			registrar = "-"
		}
		if len(registrar) > registrarWidth {
			registrar = registrar[:registrarWidth-3] + "..."
		}

		cachedIndicator := ""
		if r.Cached {
			cachedIndicator = DimStyle.Render(" (cached)")
		}

		fmt.Printf(rowFmt, r.Domain+cachedIndicator, statusStyled, expiryStyled, registrar)
	}

	fmt.Println()

	// If WHOIS details requested, show them
	if showWhois {
		for _, r := range results {
			if r.WHOIS != nil {
				PrintWHOISDetails(r.WHOIS)
			}
		}
	}

	// Show pricing info if any result has it
	hasPricing := false
	for _, r := range results {
		if r.Price != nil {
			hasPricing = true
			break
		}
	}

	if hasPricing {
		PrintPricingInfo(results)
	}

	return 0
}

// PrintWHOISDetails prints detailed WHOIS information.
func PrintWHOISDetails(info *domain.WHOISInfo) {
	fmt.Println()
	fmt.Println(HeaderStyle.Render(fmt.Sprintf("WHOIS Details: %s", info.Domain)))

	if info.Registrar != "" {
		fmt.Printf("  %s %s\n", LabelStyle.Render("Registrar:"), info.Registrar)
	}
	if info.Status != "" {
		fmt.Printf("  %s %s\n", LabelStyle.Render("Status:"), info.Status)
	}
	if info.CreatedDate != "" {
		fmt.Printf("  %s %s\n", LabelStyle.Render("Created:"), info.CreatedDate)
	}
	if info.UpdatedDate != "" {
		fmt.Printf("  %s %s\n", LabelStyle.Render("Updated:"), info.UpdatedDate)
	}
	if info.ExpiresDate != "" {
		fmt.Printf("  %s %s\n", LabelStyle.Render("Expires:"), info.ExpiresDate)
	}
	if len(info.NameServers) > 0 {
		fmt.Printf("  %s %s\n", LabelStyle.Render("Name Servers:"), strings.Join(info.NameServers, ", "))
	}
}

// PrintSingleDomainResult prints the result of checking a single domain.
func PrintSingleDomainResult(d string, available bool, expiry string, cached bool, errMsg string) {
	if errMsg != "" {
		fmt.Printf("%s %s is %s %s\n", ErrorStyle.Render("✗"), d, ErrorStyle.Render("ERROR"), DimStyle.Render("("+errMsg+")"))
		return
	}

	if available {
		suffix := ""
		if cached {
			suffix = DimStyle.Render(" (cached)")
		}
		fmt.Printf("%s %s is %s%s\n", SuccessStyle.Render("✓"), DomainStyle.Render(d), SuccessStyle.Render("AVAILABLE"), suffix)
	} else {
		var suffix string
		switch {
		case cached && expiry != "":
			suffix = fmt.Sprintf("(cached, expires: %s)", expiry)
		case cached:
			suffix = "(cached)"
		case expiry != "":
			suffix = fmt.Sprintf("(expires: %s)", expiry)
		}
		if suffix != "" {
			suffix = " " + DimStyle.Render(suffix)
		}
		fmt.Printf("%s %s is %s%s\n", ErrorStyle.Render("✗"), d, ErrorStyle.Render("TAKEN"), suffix)
	}
}

// PrintReserved prints a reserved domain message.
func PrintReserved(d string) {
	fmt.Printf("%s %s is %s %s\n", ErrorStyle.Render("✗"), d, ErrorStyle.Render("RESERVED"), DimStyle.Render("(registry reserved)"))
}

// PrintChecking prints a "checking" message.
func PrintChecking(d string) {
	fmt.Printf("%s Checking %s...\n", DimStyle.Render("●"), DomainStyle.Render(d))
}

// PrintError prints an error message.
func PrintError(msg string) {
	fmt.Println(ErrorStyle.Render("Error: " + msg))
}

// PrintSuggestions prints available alternative domain suggestions.
func PrintSuggestions(available []domain.Result) {
	fmt.Println()
	fmt.Printf("%s\n", TitleStyle.Render("Available Alternatives"))
	for _, r := range available {
		fmt.Printf("  %s %s\n", SuccessStyle.Render("✓"), DomainStyle.Render(r.Domain))
	}
}

// PrintPricingInfo prints pricing information for domains.
func PrintPricingInfo(results []domain.Result) {
	fmt.Println()

	// Check if using estimates (no API key)
	hasEstimates := false
	for _, r := range results {
		if r.Price != nil && r.Price.IsEstimate {
			hasEstimates = true
			break
		}
	}

	if hasEstimates {
		if pricing.HasAPIKey() {
			fmt.Printf("%s Using fallback prices (NameSilo API error)\n", WarningStyle.Render("⚠"))
		} else {
			fmt.Printf("%s Using fallback prices (set NAMESILO_API_KEY for real-time pricing)\n", WarningStyle.Render("⚠"))
		}
		fmt.Println()
	}

	fmt.Printf("%s\n", TitleStyle.Render("Registration Prices"))
	fmt.Println()

	// Group by TLD to avoid duplicates
	seen := make(map[string]bool)
	for _, r := range results {
		if r.Price == nil {
			continue
		}

		// Extract TLD
		parts := strings.Split(r.Domain, ".")
		if len(parts) < 2 {
			continue
		}
		tld := parts[len(parts)-1]

		if seen[tld] {
			continue
		}
		seen[tld] = true

		estimate := ""
		if r.Price.IsEstimate {
			estimate = DimStyle.Render(" (estimate)")
		}

		// Use appropriate currency symbol
		symbol := "$"
		if r.Price.Currency == "EUR" {
			symbol = "€"
		}

		fmt.Printf("  .%-6s  Register: %s%.2f  Renew: %s%.2f%s\n",
			tld, symbol, r.Price.Registration, symbol, r.Price.Renewal, estimate)
	}
}

// PrintHistory prints historical WHOIS records.
func PrintHistory(domainName string, records []history.HistoricalRecord) {
	fmt.Println()
	fmt.Printf("%s\n", TitleStyle.Render("Historical WHOIS: "+strings.ToUpper(domainName)))
	fmt.Println()

	if len(records) == 0 {
		fmt.Println(DimStyle.Render("  No historical records found"))
		return
	}

	fmt.Printf("  Found %d historical records:\n\n", len(records))

	for i, r := range records {
		fmt.Printf("  %s Record %d (%s)\n", LabelStyle.Render("●"), i+1, r.Date)
		if r.Registrar != "" {
			fmt.Printf("    %s %s\n", DimStyle.Render("Registrar:"), r.Registrar)
		}
		if r.NameServer != "" {
			fmt.Printf("    %s %s\n", DimStyle.Render("Name Server:"), r.NameServer)
		}
		if r.CreatedAt != "" {
			fmt.Printf("    %s %s\n", DimStyle.Render("Created:"), r.CreatedAt)
		}
		if r.ExpiresAt != "" {
			fmt.Printf("    %s %s\n", DimStyle.Render("Expires:"), r.ExpiresAt)
		}
		fmt.Println()
	}
}
