package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/kidager/freedomains/cache"
	"github.com/kidager/freedomains/checker"
	"github.com/kidager/freedomains/config"
	"github.com/kidager/freedomains/domain"
	"github.com/kidager/freedomains/history"
	"github.com/kidager/freedomains/pricing"
	"github.com/kidager/freedomains/ratelimit"
	"github.com/kidager/freedomains/servers"
	"github.com/kidager/freedomains/ui"
)

// Build information set by goreleaser.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var (
	cfg      *config.Config
	appCache *cache.Cache
	exitCode int
)

func main() {
	cfg = config.New()

	rootCmd := &cobra.Command{
		Use:   "freedomains [domain...] | [extension length]",
		Short: "Free Domains Checker - Find available domain names",
		Long: `Free Domains Checker - Find available domain names

Check single or multiple domains for availability, or scan all domains
of a given length for a TLD extension.`,
		Example: `  freedomains example.com              Check single domain
  freedomains a.com b.net c.org        Check multiple domains
  freedomains example.{com,net,org}    Check same name across TLDs
  freedomains --json google.com        Output as JSON
  freedomains --whois github.com       Show detailed WHOIS info
  freedomains tn 2                     Check all 2-char .tn domains
  freedomains tn 2-4                   Check 2, 3, and 4-char .tn domains
  freedomains --no-numbers tn 3        Check 3-char .tn (letters only)`,
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
		Args:    cobra.ArbitraryArgs,
		Run:     runMain,
	}

	// Bind flags to config
	rootCmd.Flags().BoolVarP(&cfg.NoCache, "no-cache", "n", false, "Disable cache (results cached for 1 hour)")
	rootCmd.Flags().BoolVar(&cfg.NoNumbers, "no-numbers", false, "Exclude digits (0-9) from domain names")
	rootCmd.Flags().BoolVar(&cfg.NoDash, "no-dash", false, "Exclude dash/hyphen from domain names")
	rootCmd.Flags().StringVarP(&cfg.StartFrom, "start-from", "s", "", "Start scanning from STR (e.g., --start-from=m)")
	rootCmd.Flags().BoolVarP(&cfg.ShowWhois, "whois", "w", false, "Show detailed WHOIS information")
	rootCmd.Flags().BoolVarP(&cfg.JSONOutput, "json", "j", false, "Output results as JSON")
	rootCmd.Flags().StringVarP(&cfg.Wordlist, "wordlist", "W", "", "Read domains/words from file")
	rootCmd.Flags().BoolVarP(&cfg.Suggest, "suggest", "S", false, "Suggest alternative TLDs when domain is taken")
	rootCmd.Flags().StringVarP(&cfg.Pattern, "pattern", "p", "", "Pattern with wildcards (* or ?) to match domains")
	rootCmd.Flags().StringVar(&cfg.Prefix, "prefix", "", "Add prefix to domain names (use with --wordlist)")
	rootCmd.Flags().StringVar(&cfg.Suffix, "suffix", "", "Add suffix to domain names (use with --wordlist)")
	rootCmd.Flags().IntVarP(&cfg.ExpiringDays, "expiring", "E", 0, "Flag domains expiring within N days (0=disabled)")
	rootCmd.Flags().BoolVarP(&cfg.ShowHistory, "history", "H", false, "Show historical WHOIS data (requires WHOXY_API_KEY)")
	rootCmd.Flags().BoolVar(&cfg.ShowPrice, "price", false, "Show estimated registration price")
	rootCmd.Flags().StringVar(&cfg.Currency, "currency", getEnvDefault("FREEDOMAINS_CURRENCY", "USD"), "Currency for prices (USD or EUR)")
	rootCmd.Flags().BoolVar(&cfg.NoRetry, "no-retry", false, "Disable automatic retry on rate limits")

	rootCmd.AddCommand(completionCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
	os.Exit(exitCode)
}

func completionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion script",
		Long: `Generate shell completion script for freedomains.

To load completions:

Bash:
  $ source <(freedomains completion bash)
  # To load completions for each session, execute once:
  # Linux:
  $ freedomains completion bash > /etc/bash_completion.d/freedomains
  # macOS:
  $ freedomains completion bash > $(brew --prefix)/etc/bash_completion.d/freedomains

Zsh:
  $ source <(freedomains completion zsh)
  # To load completions for each session, execute once:
  $ freedomains completion zsh > "${fpath[1]}/_freedomains"

Fish:
  $ freedomains completion fish | source
  # To load completions for each session, execute once:
  $ freedomains completion fish > ~/.config/fish/completions/freedomains.fish

PowerShell:
  PS> freedomains completion powershell | Out-String | Invoke-Expression
  # To load completions for each session, execute once:
  PS> freedomains completion powershell > freedomains.ps1
  # and source this file from your PowerShell profile.
`,
		DisableFlagsInUseLine: true,
		ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
		Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		Run: func(cmd *cobra.Command, args []string) {
			switch args[0] {
			case "bash":
				_ = cmd.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				_ = cmd.Root().GenZshCompletion(os.Stdout)
			case "fish":
				_ = cmd.Root().GenFishCompletion(os.Stdout, true)
			case "powershell":
				_ = cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
			}
		},
	}
}

func runMain(cmd *cobra.Command, args []string) {
	// Pattern mode - handle before other modes
	if cfg.Pattern != "" {
		if len(args) == 0 {
			ui.PrintError("Extension required with --pattern (e.g., freedomains -p '*ai' com)")
			exitCode = 1
			return
		}
		extension := strings.ToLower(args[0])
		exitCode = runPatternMode(extension)
		return
	}

	// Wordlist mode - handle before other modes
	if cfg.Wordlist != "" {
		var extension string
		if len(args) > 0 {
			extension = strings.ToLower(args[0])
		}
		exitCode = runWordlistMode(extension)
		return
	}

	// Show help if no arguments provided
	if len(args) == 0 {
		_ = cmd.Help()
		return
	}

	// Expand brace syntax: example.{com,net,org} -> [example.com, example.net, example.org]
	args = expandBraces(args)

	// Normalize startFrom to lowercase
	cfg.StartFrom = strings.ToLower(cfg.StartFrom)

	// Initialize cache
	appCache = cache.New(cfg)
	appCache.Load()
	defer appCache.Save()

	// Create checker factory
	factory := checker.NewFactory(cfg, appCache)

	// Multiple domains mode (./freedomains a.com b.net c.org)
	if isMultipleDomainsMode(args) {
		exitCode = checkMultipleDomains(factory, args)
		return
	}

	// Single domain mode
	if strings.Contains(args[0], ".") {
		exitCode = checkSingleDomain(factory, args[0])
		return
	}

	// Single word without TLD - expand to popular TLDs
	if len(args) == 1 && !containsDigit(args[0]) && domain.IsValidName(args[0]) {
		domains := expandToPopularTLDs(args[0])
		exitCode = checkMultipleDomains(factory, domains)
		return
	}

	// Bulk mode
	if len(args) != 2 {
		_ = cmd.Help()
		exitCode = 1
		return
	}

	extension := strings.ToLower(args[0])
	minLen, maxLen, err := parseLengthArg(args[1])
	if err != nil {
		ui.PrintError(err.Error())
		exitCode = 1
		return
	}

	runBulkMode(factory, extension, minLen, maxLen)
}

// isMultipleDomainsMode checks if args represent multiple domain names to check.
func isMultipleDomainsMode(args []string) bool {
	if len(args) < 2 {
		return false
	}
	// All args must contain a dot (be domains)
	for _, arg := range args {
		if !strings.Contains(arg, ".") {
			return false
		}
	}
	return true
}

// expandBraces expands brace syntax in arguments.
// Example: "example.{com,net,org}" -> ["example.com", "example.net", "example.org"]
func expandBraces(args []string) []string {
	result := make([]string, 0, len(args))
	for _, arg := range args {
		expanded := expandSingleBrace(arg)
		result = append(result, expanded...)
	}
	return result
}

// expandSingleBrace expands a single argument with brace syntax.
func expandSingleBrace(s string) []string {
	// Find opening brace
	start := strings.Index(s, "{")
	if start == -1 {
		return []string{s}
	}

	// Find closing brace
	end := strings.Index(s, "}")
	if end == -1 || end < start {
		return []string{s}
	}

	// Extract prefix, options, and suffix
	prefix := s[:start]
	options := s[start+1 : end]
	suffix := s[end+1:]

	// Split options by comma
	parts := strings.Split(options, ",")
	if len(parts) == 1 {
		return []string{s}
	}

	// Generate expanded strings
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, prefix+part+suffix)
		}
	}
	return result
}

// checkMultipleDomains checks multiple domains and displays results.
func checkMultipleDomains(factory *checker.Factory, domains []string) int {
	results := make([]domain.Result, 0, len(domains))

	// Set up rate limiter based on config
	if cfg.NoRetry {
		factory.SetRateLimiter(nil)
	} else {
		factory.SetRateLimiter(ratelimit.NewHandler(ui.IsTerminal()))
	}

	for _, d := range domains {
		d = strings.ToLower(d)
		parts := strings.Split(d, ".")
		if len(parts) < 2 {
			results = append(results, domain.Result{Domain: d, Error: "invalid domain format"})
			continue
		}

		name := parts[0]
		extension := parts[len(parts)-1]

		// Validate domain name
		if !domain.IsValidName(name) {
			results = append(results, domain.Result{Domain: d, Error: "invalid domain name"})
			continue
		}

		// Check if cancelled
		if factory.RateLimiter != nil && factory.RateLimiter.IsCancelled() {
			results = append(results, domain.Result{Domain: d, Error: "checking cancelled"})
			continue
		}

		// Use CheckWithRetry for automatic rate limit handling
		var result domain.Result
		if factory.RateLimiter != nil {
			result = factory.CheckWithRetry(d)
		} else {
			chk, _, _, _ := factory.GetCheckerWithInfo(extension)
			result = chk.CheckFull(d)
		}

		// Check if expiring soon
		if cfg.ExpiringDays > 0 && result.ExpiresAt != "" {
			result.ExpiringSoon = isExpiringSoon(result.ExpiresAt, cfg.ExpiringDays)
			if days, err := daysUntilExpiry(result.ExpiresAt); err == nil {
				result.DaysUntilExpiry = days
			}
		}

		// Add pricing info if requested
		if cfg.ShowPrice {
			result.Price = getPriceInfo(extension)
		}

		results = append(results, result)
	}

	if cfg.JSONOutput {
		return ui.OutputJSON(results)
	}

	return ui.OutputTable(results, cfg.ShowWhois, cfg.ExpiringDays)
}

// checkSingleDomain checks a single domain and displays the result.
func checkSingleDomain(factory *checker.Factory, d string) int {
	d = strings.ToLower(d)

	// If JSON, WHOIS, or price output requested, use the full check function
	if cfg.JSONOutput || cfg.ShowWhois || cfg.ShowPrice {
		parts := strings.Split(d, ".")
		if len(parts) < 2 {
			ui.PrintError("Invalid domain format")
			return 1
		}

		name := parts[0]
		extension := parts[len(parts)-1]

		if !domain.IsValidName(name) {
			ui.PrintError("Invalid domain name")
			return 1
		}

		chk, _, _, _ := factory.GetCheckerWithInfo(extension)
		result := chk.CheckFull(d)

		if cfg.ShowPrice {
			result.Price = getPriceInfo(extension)
		}

		if cfg.JSONOutput {
			return ui.OutputJSON([]domain.Result{result})
		}
		return ui.OutputTable([]domain.Result{result}, cfg.ShowWhois)
	}

	parts := strings.Split(d, ".")
	if len(parts) < 2 {
		ui.PrintError("Invalid domain format")
		return 1
	}

	name := parts[0]
	extension := parts[len(parts)-1]

	if !domain.IsValidName(name) {
		ui.PrintError("Invalid domain name")
		return 1
	}

	ui.PrintChecking(d)

	// Check if reserved
	if domain.IsReserved(d) {
		ui.PrintReserved(d)
		return 0
	}

	// Check cache first
	if entry, cached := appCache.GetEntry(d); cached {
		ui.PrintSingleDomainResult(d, entry.Available, entry.ExpiresAt, true, "")
		// Still show history if enabled (cache doesn't affect historical data)
		if cfg.ShowHistory {
			showDomainHistory(d)
		}
		return 0
	}

	chk, _, _, _ := factory.GetCheckerWithInfo(extension)
	result := chk.CheckFull(d)

	if result.Error != "" {
		ui.PrintSingleDomainResult(d, false, "", false, result.Error)
		return 1
	}

	ui.PrintSingleDomainResult(d, result.Available, result.ExpiresAt, false, "")

	// Show suggestions if domain is taken and --suggest is enabled
	if !result.Available && cfg.Suggest {
		checkAndPrintSuggestions(factory, d)
	}

	// Show historical WHOIS if enabled
	if cfg.ShowHistory {
		showDomainHistory(d)
	}

	return 0
}

// getPriceInfo retrieves pricing information for a TLD.
func getPriceInfo(tld string) *domain.PriceInfo {
	client := pricing.NewClient()
	price, err := client.GetPrice(tld)
	if err != nil {
		return nil
	}

	// Convert to EUR if requested
	if strings.EqualFold(cfg.Currency, "EUR") {
		price = price.ConvertToEUR()
	}

	return &domain.PriceInfo{
		Registration: price.Registration,
		Renewal:      price.Renewal,
		Currency:     price.Currency,
		IsEstimate:   price.IsEstimate,
	}
}

// getEnvDefault returns the environment variable value or a default.
func getEnvDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// showDomainHistory fetches and displays historical WHOIS data.
func showDomainHistory(d string) {
	if !history.IsConfigured() {
		fmt.Println()
		fmt.Println(ui.WarningStyle.Render("Historical WHOIS requires WHOXY_API_KEY environment variable"))
		fmt.Println(ui.DimStyle.Render("Get your free API key at https://www.whoxy.com/"))
		return
	}

	client := history.NewClient()
	if client == nil {
		return
	}

	// Check balance first
	balance, err := client.GetBalance()
	if err != nil {
		fmt.Println()
		fmt.Println(ui.ErrorStyle.Render("Failed to check API balance: " + err.Error()))
		return
	}

	if balance < 1 {
		fmt.Println()
		fmt.Println(ui.WarningStyle.Render("Insufficient API balance. Top up at https://www.whoxy.com/"))
		return
	}

	// Prompt for confirmation
	fmt.Println()
	fmt.Printf("Fetch history for %s? (1 credit, %.0f remaining) [Y/n]: ", d, balance)
	var response string
	_, _ = fmt.Scanln(&response)
	if response != "" && response != "y" && response != "Y" {
		return
	}

	// Fetch history
	records, err := client.GetHistory(d)
	if err != nil {
		fmt.Println(ui.ErrorStyle.Render("Failed to fetch history: " + err.Error()))
		return
	}

	// Display history
	ui.PrintHistory(d, records)

	// Show remaining balance
	newBalance, _ := client.GetBalance()
	fmt.Printf("%s Remaining balance: %.0f credits\n", ui.DimStyle.Render("●"), newBalance)
}

// checkAndPrintSuggestions checks and displays available alternative domains.
func checkAndPrintSuggestions(factory *checker.Factory, d string) {
	suggestions := generateSuggestions(d)
	if len(suggestions) == 0 {
		return
	}

	var available []domain.Result
	for _, suggestion := range suggestions {
		parts := strings.Split(suggestion, ".")
		ext := parts[len(parts)-1]

		chk, _, _, _ := factory.GetCheckerWithInfo(ext)
		result := chk.CheckFull(suggestion)

		if result.Available {
			available = append(available, result)
		}
	}

	if len(available) > 0 {
		ui.PrintSuggestions(available)
	}
}

// runBulkMode runs the bulk domain checking mode.
func runBulkMode(factory *checker.Factory, extension string, minLen, maxLen int) {
	chk, method, _, _ := factory.GetCheckerWithInfo(extension)

	// Generate domains
	gen := domain.NewGenerator(cfg.GetChars(), cfg.StartFrom)
	domains, warning := gen.GenerateRange(minLen, maxLen, extension)

	// Check if we have a TTY
	if !ui.IsTerminal() || cfg.JSONOutput {
		// Fallback to simple output for non-TTY environments or JSON mode
		ui.BulkCheckSimple(cfg, extension, minLen, maxLen, domains, warning, method, chk)
		return
	}

	// Run bubbletea program
	m := ui.NewModel(cfg, extension, minLen, maxLen, domains, warning, method, chk)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		// Fallback if TUI fails
		ui.BulkCheckSimple(cfg, extension, minLen, maxLen, domains, warning, method, chk)
	}
}

// containsDigit checks if a string contains any digit.
func containsDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

// expandToPopularTLDs expands a word to domains with all configured TLDs.
func expandToPopularTLDs(word string) []string {
	word = strings.ToLower(word)

	// Collect all unique TLDs from RDAP and WHOIS servers
	tldSet := make(map[string]bool)
	for tld := range servers.RDAPServers {
		tldSet[tld] = true
	}
	for tld := range servers.WHOISServers {
		tldSet[tld] = true
	}

	// Convert to slice and sort for consistent order
	tlds := make([]string, 0, len(tldSet))
	for tld := range tldSet {
		tlds = append(tlds, tld)
	}
	sort.Strings(tlds)

	// Build domain list
	domains := make([]string, len(tlds))
	for i, tld := range tlds {
		domains[i] = word + "." + tld
	}
	return domains
}

// daysUntilExpiry calculates the number of days until the expiry date.
func daysUntilExpiry(expiryDate string) (int, error) {
	if expiryDate == "" {
		return -1, fmt.Errorf("empty expiry date")
	}

	expiry, err := time.Parse("2006-01-02", expiryDate)
	if err != nil {
		return -1, err
	}

	now := time.Now().Truncate(24 * time.Hour)
	expiry = expiry.Truncate(24 * time.Hour)

	days := int(expiry.Sub(now).Hours() / 24)
	return days, nil
}

// isExpiringSoon checks if a domain is expiring within the given threshold days.
func isExpiringSoon(expiryDate string, thresholdDays int) bool {
	days, err := daysUntilExpiry(expiryDate)
	if err != nil {
		return false
	}
	return days <= thresholdDays
}

// applyPrefixSuffix applies prefix and suffix to domain names.
func applyPrefixSuffix(domains []string, prefix, suffix string) []string {
	if prefix == "" && suffix == "" {
		return domains
	}

	result := make([]string, len(domains))
	for i, d := range domains {
		// Split into name and extension
		parts := strings.SplitN(d, ".", 2)
		if len(parts) < 2 {
			result[i] = prefix + d + suffix
			continue
		}

		name := parts[0]
		ext := parts[1]
		result[i] = prefix + name + suffix + "." + ext
	}

	return result
}

// expandPattern expands a wildcard pattern into domain names.
// * matches one character, ** matches multiple, ? matches exactly one.
func expandPattern(pattern, extension, chars string, maxCount int) []string {
	// No wildcards - return single domain
	if !strings.ContainsAny(pattern, "*?") {
		return []string{pattern + "." + extension}
	}

	// Find positions of wildcards
	var results []string
	expandWildcard(pattern, extension, chars, 0, "", &results, maxCount)

	return results
}

// expandWildcard recursively expands wildcards in a pattern.
func expandWildcard(pattern, extension, chars string, pos int, current string, results *[]string, maxCount int) {
	if len(*results) >= maxCount {
		return
	}

	if pos >= len(pattern) {
		// Validate and add the domain
		if domain.IsValidName(current) {
			*results = append(*results, current+"."+extension)
		}
		return
	}

	ch := pattern[pos]
	switch ch {
	case '*':
		// Check if it's ** (multiple chars)
		if pos+1 < len(pattern) && pattern[pos+1] == '*' {
			// ** - expand to 1+ chars
			for _, c := range chars {
				for depth := 1; depth <= 3 && len(*results) < maxCount; depth++ {
					combo := strings.Repeat(string(c), depth)
					expandWildcard(pattern, extension, chars, pos+2, current+combo, results, maxCount)
				}
			}
		} else {
			// * - expand to exactly one char
			for _, c := range chars {
				if len(*results) >= maxCount {
					return
				}
				expandWildcard(pattern, extension, chars, pos+1, current+string(c), results, maxCount)
			}
		}
	case '?':
		// ? - exactly one char
		for _, c := range chars {
			if len(*results) >= maxCount {
				return
			}
			expandWildcard(pattern, extension, chars, pos+1, current+string(c), results, maxCount)
		}
	default:
		// Regular character
		expandWildcard(pattern, extension, chars, pos+1, current+string(ch), results, maxCount)
	}
}

// Common TLD literals reused across SuggestTLDs and the test suite.
const (
	tldCom = "com"
	tldNet = "net"
	tldApp = "app"
)

// SuggestTLDs is the list of TLDs to suggest as alternatives.
var SuggestTLDs = []string{tldCom, tldNet, "org", "io", "co", tldApp}

// generateSuggestions generates alternative domain suggestions for a given domain.
func generateSuggestions(d string) []string {
	parts := strings.Split(d, ".")
	if len(parts) < 2 {
		return []string{}
	}

	name := strings.Join(parts[:len(parts)-1], ".")
	currentTLD := parts[len(parts)-1]

	var suggestions []string
	for _, tld := range SuggestTLDs {
		if tld != currentTLD {
			suggestions = append(suggestions, name+"."+tld)
		}
	}

	return suggestions
}

// MaxPatternDomains is the maximum number of domains to generate from a pattern.
const MaxPatternDomains = 10000

// runPatternMode runs the pattern-based domain checking mode.
func runPatternMode(extension string) int {
	// Initialize cache
	appCache = cache.New(cfg)
	appCache.Load()
	defer appCache.Save()

	// Get character set
	chars := cfg.GetChars()

	// Expand pattern
	domains := expandPattern(cfg.Pattern, extension, chars, MaxPatternDomains)

	if len(domains) == 0 {
		ui.PrintError("Pattern generated no valid domains")
		return 1
	}

	// Warn if pattern expansion was truncated
	if len(domains) >= MaxPatternDomains {
		fmt.Printf("%s Pattern limited to %d domains\n", ui.DimStyle.Render("⚠"), MaxPatternDomains)
	} else {
		fmt.Printf("%s Pattern expanded to %d domains\n", ui.DimStyle.Render("●"), len(domains))
	}

	// Create checker factory
	factory := checker.NewFactory(cfg, appCache)

	// Check all domains
	return checkMultipleDomains(factory, domains)
}

// runWordlistMode runs the wordlist-based domain checking mode.
func runWordlistMode(extension string) int {
	// Initialize cache
	appCache = cache.New(cfg)
	appCache.Load()
	defer appCache.Save()

	// Read wordlist file
	domains, err := readWordlistFile(cfg.Wordlist, extension)
	if err != nil {
		ui.PrintError(err.Error())
		return 1
	}

	if len(domains) == 0 {
		ui.PrintError("No valid domains found in wordlist")
		return 1
	}

	// Apply prefix/suffix if specified
	domains = applyPrefixSuffix(domains, cfg.Prefix, cfg.Suffix)

	// Create checker factory
	factory := checker.NewFactory(cfg, appCache)

	// Check all domains
	return checkMultipleDomains(factory, domains)
}

// readWordlistFile reads domains or words from a file.
// If a line contains a dot, it's treated as a full domain.
// Otherwise, the extension is appended to create a domain.
func readWordlistFile(path, extension string) ([]string, error) {
	data, err := os.ReadFile(path) // #nosec G703 -- path comes from a CLI flag; reading operator-supplied wordlists is the intended behaviour
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	var domains []string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Check if it's already a domain (contains a dot)
		if strings.Contains(line, ".") {
			domains = append(domains, strings.ToLower(line))
			continue
		}

		// It's a word - need extension
		if extension == "" {
			return nil, fmt.Errorf("extension required when wordlist contains words without TLD")
		}

		// Validate as domain name
		word := strings.ToLower(line)
		if domain.IsValidName(word) {
			domains = append(domains, word+"."+extension)
		}
	}

	return domains, nil
}

// parseLengthArg parses a length argument like "2", "3-5", or "2-8".
func parseLengthArg(arg string) (minLen, maxLen int, err error) {
	if strings.Contains(arg, "-") {
		parts := strings.Split(arg, "-")
		if len(parts) != 2 {
			return 0, 0, fmt.Errorf("invalid length format: %s (use N or N-M)", arg)
		}
		minLen, err = strconv.Atoi(parts[0])
		if err != nil {
			return 0, 0, fmt.Errorf("invalid min length: %s", parts[0])
		}
		maxLen, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, fmt.Errorf("invalid max length: %s", parts[1])
		}
		if minLen > maxLen {
			return 0, 0, fmt.Errorf("min length (%d) cannot be greater than max length (%d)", minLen, maxLen)
		}
	} else {
		minLen, err = strconv.Atoi(arg)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid length: %s", arg)
		}
		maxLen = minLen
	}

	if minLen < 1 {
		return 0, 0, fmt.Errorf("length must be at least 1")
	}

	return minLen, maxLen, nil
}
