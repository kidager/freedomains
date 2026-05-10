package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/kidager/freedomains/cache"
	"github.com/kidager/freedomains/checker"
	"github.com/kidager/freedomains/config"
	"github.com/kidager/freedomains/domain"
	"github.com/kidager/freedomains/ui"
)

const testExpiryDate = "2025-12-31"

func TestGenerateDomains(t *testing.T) {
	tests := []struct {
		name      string
		length    int
		extension string
		wantLen   int
		wantFirst []string // Expected first few domains (priority then popular keywords first)
	}{
		{
			name:      "1 char domains",
			length:    1,
			extension: tldCom,
			wantLen:   36, // 26 letters + 10 digits
			wantFirst: []string{"j.com", "c.com", "a.com"}, // j and c are priority keywords
		},
		{
			name:      "2 char domains",
			length:    2,
			extension: "tn",
			wantLen:   36 * 36,                            // 1296
			wantFirst: []string{"jc.tn", "ai.tn", "io.tn"}, // jc is priority, ai/io are popular
		},
		{
			name:      "0 length returns empty",
			length:    0,
			extension: tldCom,
			wantLen:   0,
			wantFirst: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := domain.NewGenerator("abcdefghijklmnopqrstuvwxyz0123456789", "")
			result, _ := gen.GenerateRange(tt.length, tt.length, tt.extension)

			if len(result) != tt.wantLen {
				t.Errorf("GenerateRange() returned %d domains, want %d", len(result), tt.wantLen)
			}

			// Check first domains match expected (priority keywords first)
			for i, want := range tt.wantFirst {
				if i < len(result) && result[i] != want {
					t.Errorf("GenerateRange()[%d] = %s, want %s", i, result[i], want)
				}
			}

			// Verify no duplicates
			dupCheck := make(map[string]bool)
			for _, d := range result {
				if dupCheck[d] {
					t.Errorf("GenerateRange() contains duplicate: %s", d)
				}
				dupCheck[d] = true
			}
		})
	}
}

func TestIsValidDomainName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"lowercase letters", "abc", true},
		{"digits", "123", true},
		{"mixed", "a1b2", true},
		{"with hyphen in middle", "a-b", true},
		{"uppercase", "ABC", false},
		{"with dot", "a.b", false},
		{"with space", "a b", false},
		{"with underscore", "a_b", false},
		{"empty", "", false},
		{"single char", "a", true},
		{"single digit", "1", true},
		{"starts with hyphen", "-abc", false},
		{"ends with hyphen", "abc-", false},
		{"only hyphen", "-", false},
		{"hyphen at both ends", "-abc-", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domain.IsValidName(tt.input); got != tt.want {
				t.Errorf("IsValidName(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"RFC3339", "2024-12-31T23:59:59Z", "2024-12-31"},
		{"ISO date", "2024-12-31", "2024-12-31"},
		{"with time", "2024-12-31T00:00:00Z", "2024-12-31"},
		{"dotted", "2024.12.31", "2024-12-31"},
		{"european dotted", "31.12.2024", "2024-12-31"},
		{"slash format", "31/12/2024", "2024-12-31"},
		{"unparseable returns original", "invalid date", "invalid date"},
		{"with whitespace", "  2024-12-31  ", "2024-12-31"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checker.ParseDate(tt.input); got != tt.want {
				t.Errorf("ParseDate(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestExtractExpiryDate(t *testing.T) {
	tests := []struct {
		name     string
		response string
		want     string
	}{
		{
			name:     "registry expiry date",
			response: "Domain Name: example.com\nRegistry Expiry Date: 2025-06-15T04:00:00Z\nRegistrar: Example Inc",
			want:     "2025-06-15",
		},
		{
			name:     "expiration date",
			response: "Expiration Date: 2025-06-15",
			want:     "2025-06-15",
		},
		{
			name:     "expires",
			response: "Expires: 2025-06-15",
			want:     "2025-06-15",
		},
		{
			name:     "paid-till",
			response: "paid-till: 2025-06-15",
			want:     "2025-06-15",
		},
		{
			name:     "valid until",
			response: "Valid Until: 2025-06-15",
			want:     "2025-06-15",
		},
		{
			name:     "no expiry found",
			response: "Domain Name: example.com\nRegistrar: Example Inc",
			want:     "",
		},
		{
			name:     "empty response",
			response: "",
			want:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checker.ExtractExpiryDate(tt.response); got != tt.want {
				t.Errorf("ExtractExpiryDate() = %q, want %q", got, tt.want)
			}
		})
	}
}

// testConfig creates a config for testing
func testConfig() *config.Config {
	return &config.Config{
		Workers:   5,
		Timeout:   10 * time.Second,
		CacheTTL:  1 * time.Hour,
		CacheFile: ".test-freedomains-cache.json",
	}
}

// parseTestFlags parses flags using cobra and returns remaining args
func parseTestFlags(args []string) ([]string, *config.Config) {
	cfg := testConfig()
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().BoolVarP(&cfg.NoCache, "no-cache", "n", false, "")
	cmd.Flags().BoolVar(&cfg.NoNumbers, "no-numbers", false, "")
	cmd.Flags().BoolVar(&cfg.NoDash, "no-dash", false, "")
	cmd.Flags().StringVarP(&cfg.StartFrom, "start-from", "s", "", "")
	cmd.Flags().BoolVarP(&cfg.ShowWhois, "whois", "w", false, "")
	cmd.Flags().BoolVarP(&cfg.JSONOutput, "json", "j", false, "")
	_ = cmd.ParseFlags(args)
	return cmd.Flags().Args(), cfg
}

func TestParseFlags(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantArgs    []string
		wantNoCache bool
	}{
		{
			name:        "no flags",
			args:        []string{"tn", "2"},
			wantArgs:    []string{"tn", "2"},
			wantNoCache: false,
		},
		{
			name:        "with --no-cache",
			args:        []string{"--no-cache", "tn", "2"},
			wantArgs:    []string{"tn", "2"},
			wantNoCache: true,
		},
		{
			name:        "with -n short flag",
			args:        []string{"-n", "example.com"},
			wantArgs:    []string{"example.com"},
			wantNoCache: true,
		},
		{
			name:        "single domain",
			args:        []string{"example.com"},
			wantArgs:    []string{"example.com"},
			wantNoCache: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotArgs, cfg := parseTestFlags(tt.args)

			if len(gotArgs) != len(tt.wantArgs) {
				t.Errorf("parseFlags() returned %d args, want %d", len(gotArgs), len(tt.wantArgs))
			}

			for i, want := range tt.wantArgs {
				if i < len(gotArgs) && gotArgs[i] != want {
					t.Errorf("parseFlags()[%d] = %s, want %s", i, gotArgs[i], want)
				}
			}

			if cfg.NoCache != tt.wantNoCache {
				t.Errorf("NoCache = %v, want %v", cfg.NoCache, tt.wantNoCache)
			}
		})
	}
}

func TestCache(t *testing.T) {
	cfg := testConfig()
	c := cache.New(cfg)

	t.Run("set and get cache entry", func(t *testing.T) {
		c.Set("test.com", true)

		available, cached := c.Get("test.com")
		if !cached {
			t.Error("Get() returned cached=false, want true")
		}
		if !available {
			t.Error("Get() returned available=false, want true")
		}
	})

	t.Run("get non-existent entry", func(t *testing.T) {
		_, cached := c.Get("nonexistent.com")
		if cached {
			t.Error("Get() returned cached=true for non-existent entry")
		}
	})

	t.Run("cache respects NoCache flag", func(t *testing.T) {
		cfg2 := testConfig()
		cfg2.NoCache = true
		c2 := cache.New(cfg2)
		c2.Set("nocache-test.com", true)

		_, cached := c2.Get("nocache-test.com")
		if cached {
			t.Error("Get() returned cached=true when NoCache=true")
		}
	})

	t.Run("expired entries are not returned", func(t *testing.T) {
		// Manually set an expired entry
		c.Entries["expired.com"] = cache.Entry{
			Available: true,
			CheckedAt: time.Now().Add(-2 * cfg.CacheTTL), // Expired
		}

		_, cached := c.Get("expired.com")
		if cached {
			t.Error("Get() returned cached=true for expired entry")
		}
	})
}

func TestCacheFile(t *testing.T) {
	cfg := testConfig()
	cfg.CacheFile = os.TempDir() + "/test-freedomains-cache.json"
	defer func() { _ = os.Remove(cfg.CacheFile) }()

	t.Run("save and load cache", func(t *testing.T) {
		c := cache.New(cfg)

		// Add entries
		c.Set("save-test1.com", true)
		c.Set("save-test2.com", false)

		entries := c.Entries
		if len(entries) != 2 {
			t.Errorf("Cache has %d entries, want 2", len(entries))
		}

		// Verify entries
		if e, ok := entries["save-test1.com"]; !ok || !e.Available {
			t.Error("save-test1.com not found or has wrong value")
		}
		if e, ok := entries["save-test2.com"]; !ok || e.Available {
			t.Error("save-test2.com not found or has wrong value")
		}
	})
}

func TestAvailablePatterns(t *testing.T) {
	// Test that common "not found" responses are detected
	responses := []struct {
		name     string
		response string
		want     bool // true if should be detected as available
	}{
		{"no match", "No match for domain", true},
		{"not found", "Domain not found", true},
		{"is available", "Domain name is available", true},
		{"status free", "Status: free", true},
		{"registered domain", "Domain Name: example.com\nRegistrar: GoDaddy", false},
		{"empty", "", false},
	}

	for _, tt := range responses {
		t.Run(tt.name, func(t *testing.T) {
			found := checker.IsAvailableResponse(tt.response)
			if found != tt.want {
				t.Errorf("IsAvailableResponse(%q) = %v, want %v", tt.name, found, tt.want)
			}
		})
	}
}

func TestPriorityKeywords(t *testing.T) {
	// Verify priority keywords are valid domain names
	for _, kw := range domain.PriorityKeywords {
		if !domain.IsValidName(kw) {
			t.Errorf("Priority keyword %q is not a valid domain name", kw)
		}
	}

	// Verify expected keywords exist
	expectedKeywords := []string{"jc", "kidager", "jacem"}
	for _, expected := range expectedKeywords {
		found := false
		for _, kw := range domain.PriorityKeywords {
			if kw == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected priority keyword %q not found", expected)
		}
	}
}

func TestParseLengthArg(t *testing.T) {
	tests := []struct {
		name       string
		arg        string
		wantMin    int
		wantMax    int
		wantErr    bool
	}{
		{"single digit", "2", 2, 2, false},
		{"range", "2-4", 2, 4, false},
		{"single large", "8", 8, 8, false},
		{"large range", "2-10", 2, 10, false},
		{"invalid format", "2-4-6", 0, 0, true},
		{"invalid min", "a-4", 0, 0, true},
		{"invalid max", "2-b", 0, 0, true},
		{"min greater than max", "5-2", 0, 0, true},
		{"zero", "0", 0, 0, true},
		{"negative", "-1", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			minLen, maxLen, err := parseLengthArg(tt.arg)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseLengthArg(%q) error = %v, wantErr %v", tt.arg, err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if minLen != tt.wantMin || maxLen != tt.wantMax {
					t.Errorf("parseLengthArg(%q) = (%d, %d), want (%d, %d)", tt.arg, minLen, maxLen, tt.wantMin, tt.wantMax)
				}
			}
		})
	}
}

func TestGenerateDomainsRange(t *testing.T) {
	t.Run("single length within limit", func(t *testing.T) {
		cfg := testConfig()
		gen := domain.NewGenerator(cfg.GetChars(), "")
		domains, warning := gen.GenerateRange(2, 2, tldCom)
		// 26 letters + 10 digits + 1 dash = 37 chars, 37^2 = 1369 total
		// Minus domains starting with hyphen (37) and ending with hyphen (37), plus "--" counted twice (+1)
		// = 1369 - 37 - 37 + 1 = 1296
		expectedCount := 1296
		if len(domains) != expectedCount {
			t.Errorf("Expected %d domains, got %d", expectedCount, len(domains))
		}
		// No warning expected for 2-char domains within full scan limit
		if warning != "" {
			t.Errorf("Unexpected warning for 2-char domains: %s", warning)
		}
	})

	t.Run("length beyond limit shows warning", func(t *testing.T) {
		cfg := testConfig()
		gen := domain.NewGenerator(cfg.GetChars(), "")
		domains, warning := gen.GenerateRange(6, 6, tldCom)
		if len(domains) == 0 {
			t.Error("Expected some keyword domains, got 0")
		}
		if warning == "" {
			t.Error("Expected warning for length > 5, got none")
		}
	})

	t.Run("range spanning limit", func(t *testing.T) {
		// Use smaller character set (letters only) to speed up test
		gen := domain.NewGenerator("abc", "")
		domains, warning := gen.GenerateRange(4, 6, tldCom)
		if len(domains) == 0 {
			t.Error("Expected domains, got 0")
		}
		if warning == "" {
			t.Error("Expected warning for lengths > 5, got none")
		}
	})

	t.Run("no-numbers flag reduces count", func(t *testing.T) {
		cfg := testConfig()
		cfg.NoNumbers = true
		cfg.NoDash = true
		gen := domain.NewGenerator(cfg.GetChars(), "")
		domains, _ := gen.GenerateRange(2, 2, tldCom)
		// 26 letters only = 26^2 = 676
		expectedCount := 26 * 26
		if len(domains) != expectedCount {
			t.Errorf("Expected %d domains with letters only, got %d", expectedCount, len(domains))
		}
	})
}

func TestPopularKeywords(t *testing.T) {
	// Verify popular keywords are valid domain names
	for _, kw := range domain.PopularKeywords {
		if !domain.IsValidName(kw) {
			t.Errorf("Popular keyword %q is not a valid domain name", kw)
		}
	}

	// Verify expected popular keywords exist
	expectedKeywords := []string{"ai", tldApp, "dev", "tech", "cloud", "pro", "go", "get"}
	for _, expected := range expectedKeywords {
		found := false
		for _, kw := range domain.PopularKeywords {
			if kw == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected popular keyword %q not found", expected)
		}
	}

	// Verify we have at least 100 popular keywords
	if len(domain.PopularKeywords) < 100 {
		t.Errorf("Expected at least 100 popular keywords, got %d", len(domain.PopularKeywords))
	}
}

func BenchmarkGenerateDomains(b *testing.B) {
	cfg := testConfig()
	for i := 0; i < b.N; i++ {
		gen := domain.NewGenerator(cfg.GetChars(), "")
		gen.GenerateRange(2, 2, tldCom)
	}
}

func BenchmarkIsValidDomainName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		domain.IsValidName("test-domain123")
	}
}

// Tests for multiple domains mode
func TestIsMultipleDomainsMode(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"single domain", []string{"example.com"}, false},
		{"two domains", []string{"a.com", "b.net"}, true},
		{"three domains", []string{"a.com", "b.net", "c.org"}, true},
		{"bulk mode", []string{"tn", "2"}, false},
		{"mixed - not domains", []string{"example.com", "2"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isMultipleDomainsMode(tt.args); got != tt.want {
				t.Errorf("isMultipleDomainsMode(%v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

// Tests for cache with expiration date
func TestCacheWithExpiration(t *testing.T) {
	cfg := testConfig()
	c := cache.New(cfg)

	t.Run("set and get cache entry with expiration", func(t *testing.T) {
		c.SetWithExpiry("test-expiry.com", false, testExpiryDate)

		entry, cached := c.GetEntry("test-expiry.com")
		if !cached {
			t.Error("GetEntry() returned cached=false, want true")
		}
		if entry.Available {
			t.Error("GetEntry() returned available=true, want false")
		}
		if entry.ExpiresAt != testExpiryDate {
			t.Errorf("GetEntry().ExpiresAt = %q, want %q", entry.ExpiresAt, testExpiryDate)
		}
	})

	t.Run("empty expiration is preserved", func(t *testing.T) {
		c.SetWithExpiry("no-expiry.com", true, "")

		entry, cached := c.GetEntry("no-expiry.com")
		if !cached {
			t.Error("GetEntry() returned cached=false, want true")
		}
		if entry.ExpiresAt != "" {
			t.Errorf("GetEntry().ExpiresAt = %q, want empty", entry.ExpiresAt)
		}
	})
}

// Tests for WHOIS info parsing
func TestParseWHOISInfo(t *testing.T) {
	tests := []struct {
		name     string
		response string
		want     domain.WHOISInfo
	}{
		{
			name: "full WHOIS response",
			response: `Domain Name: example.com
Registry Domain ID: 12345
Registrar: Example Registrar Inc.
Creation Date: 2020-01-15T00:00:00Z
Updated Date: 2024-06-20T12:30:00Z
Registry Expiry Date: 2025-01-15T00:00:00Z
Domain Status: clientTransferProhibited
Name Server: ns1.example.com
Name Server: ns2.example.com`,
			want: domain.WHOISInfo{
				Domain:      "example.com",
				Registrar:   "Example Registrar Inc.",
				CreatedDate: "2020-01-15",
				UpdatedDate: "2024-06-20",
				ExpiresDate: "2025-01-15",
				Status:      "clientTransferProhibited",
				NameServers: []string{"ns1.example.com", "ns2.example.com"},
			},
		},
		{
			name: "minimal WHOIS response",
			response: `Domain Name: minimal.org
Expiration Date: 2025-06-15`,
			want: domain.WHOISInfo{
				Domain:      "minimal.org",
				ExpiresDate: "2025-06-15",
			},
		},
		{
			name:     "empty response",
			response: "",
			want:     domain.WHOISInfo{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checker.ParseWHOISResponse(tt.response)
			if got.Domain != tt.want.Domain {
				t.Errorf("Domain = %q, want %q", got.Domain, tt.want.Domain)
			}
			if got.Registrar != tt.want.Registrar {
				t.Errorf("Registrar = %q, want %q", got.Registrar, tt.want.Registrar)
			}
			if got.CreatedDate != tt.want.CreatedDate {
				t.Errorf("CreatedDate = %q, want %q", got.CreatedDate, tt.want.CreatedDate)
			}
			if got.UpdatedDate != tt.want.UpdatedDate {
				t.Errorf("UpdatedDate = %q, want %q", got.UpdatedDate, tt.want.UpdatedDate)
			}
			if got.ExpiresDate != tt.want.ExpiresDate {
				t.Errorf("ExpiresDate = %q, want %q", got.ExpiresDate, tt.want.ExpiresDate)
			}
			if got.Status != tt.want.Status {
				t.Errorf("Status = %q, want %q", got.Status, tt.want.Status)
			}
			if len(got.NameServers) != len(tt.want.NameServers) {
				t.Errorf("NameServers count = %d, want %d", len(got.NameServers), len(tt.want.NameServers))
			}
		})
	}
}

// Tests for --whois and --json flags
func TestParseFlagsWithWhoisAndJson(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantArgs  []string
		wantWhois bool
		wantJSON  bool
	}{
		{
			name:      "no flags",
			args:      []string{"example.com"},
			wantArgs:  []string{"example.com"},
			wantWhois: false,
			wantJSON:  false,
		},
		{
			name:      "with --whois",
			args:      []string{"--whois", "example.com"},
			wantArgs:  []string{"example.com"},
			wantWhois: true,
			wantJSON:  false,
		},
		{
			name:      "with --json",
			args:      []string{"--json", "example.com"},
			wantArgs:  []string{"example.com"},
			wantWhois: false,
			wantJSON:  true,
		},
		{
			name:      "with both flags",
			args:      []string{"--whois", "--json", "example.com", "other.net"},
			wantArgs:  []string{"example.com", "other.net"},
			wantWhois: true,
			wantJSON:  true,
		},
		{
			name:      "flags at end",
			args:      []string{"example.com", "--json"},
			wantArgs:  []string{"example.com"},
			wantWhois: false,
			wantJSON:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotArgs, cfg := parseTestFlags(tt.args)

			if len(gotArgs) != len(tt.wantArgs) {
				t.Errorf("parseFlags() returned %d args, want %d", len(gotArgs), len(tt.wantArgs))
			}

			for i, want := range tt.wantArgs {
				if i < len(gotArgs) && gotArgs[i] != want {
					t.Errorf("parseFlags()[%d] = %s, want %s", i, gotArgs[i], want)
				}
			}

			if cfg.ShowWhois != tt.wantWhois {
				t.Errorf("ShowWhois = %v, want %v", cfg.ShowWhois, tt.wantWhois)
			}

			if cfg.JSONOutput != tt.wantJSON {
				t.Errorf("JSONOutput = %v, want %v", cfg.JSONOutput, tt.wantJSON)
			}
		})
	}
}

// Tests for JSON output formatting
func TestDomainResultJSON(t *testing.T) {
	result := domain.Result{
		Domain:    "example.com",
		Available: false,
		ExpiresAt: "2025-12-31",
		Registrar: "Test Registrar",
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal Result: %v", err)
	}

	var decoded domain.Result
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal Result: %v", err)
	}

	if decoded.Domain != result.Domain {
		t.Errorf("Domain = %q, want %q", decoded.Domain, result.Domain)
	}
	if decoded.Available != result.Available {
		t.Errorf("Available = %v, want %v", decoded.Available, result.Available)
	}
	if decoded.ExpiresAt != result.ExpiresAt {
		t.Errorf("ExpiresAt = %q, want %q", decoded.ExpiresAt, result.ExpiresAt)
	}
}

func TestOutputJSON(t *testing.T) {
	results := []domain.Result{
		{Domain: "a.com", Available: true},
		{Domain: "b.net", Available: false, ExpiresAt: "2025-12-31", Registrar: "Test Inc."},
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	code := ui.OutputJSON(results)

	_ = w.Close()
	os.Stdout = old

	outBytes, _ := io.ReadAll(r)
	output := string(outBytes)

	if code != 0 {
		t.Errorf("OutputJSON() returned %d, want 0", code)
	}

	// Verify it's valid JSON
	var decoded []domain.Result
	if err := json.Unmarshal([]byte(output), &decoded); err != nil {
		t.Fatalf("OutputJSON() produced invalid JSON: %v", err)
	}

	if len(decoded) != 2 {
		t.Errorf("Decoded %d results, want 2", len(decoded))
	}

	if decoded[0].Domain != "a.com" || decoded[0].Available != true {
		t.Errorf("First result = %+v, want {Domain: a.com, Available: true}", decoded[0])
	}

	if decoded[1].Domain != "b.net" || decoded[1].ExpiresAt != "2025-12-31" {
		t.Errorf("Second result = %+v, want {Domain: b.net, ExpiresAt: 2025-12-31}", decoded[1])
	}
}

func TestOutputTable(t *testing.T) {
	results := []domain.Result{
		{Domain: "available.com", Available: true},
		{Domain: "taken.net", Available: false, ExpiresAt: "2025-06-15", Registrar: "Test Registrar"},
		{Domain: "error.org", Available: false, Error: "connection failed"},
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	code := ui.OutputTable(results, false)

	_ = w.Close()
	os.Stdout = old

	outBytes, _ := io.ReadAll(r)
	output := string(outBytes)

	if code != 0 {
		t.Errorf("OutputTable() returned %d, want 0", code)
	}

	// Verify table contains expected content
	if !strings.Contains(output, "available.com") {
		t.Error("Output missing domain 'available.com'")
	}
	if !strings.Contains(output, "taken.net") {
		t.Error("Output missing domain 'taken.net'")
	}
	if !strings.Contains(output, "error.org") {
		t.Error("Output missing domain 'error.org'")
	}
	if !strings.Contains(output, "AVAILABLE") {
		t.Error("Output missing 'AVAILABLE' status")
	}
	if !strings.Contains(output, "TAKEN") {
		t.Error("Output missing 'TAKEN' status")
	}
	if !strings.Contains(output, "ERROR") {
		t.Error("Output missing 'ERROR' status")
	}
	if !strings.Contains(output, "2025-06-15") {
		t.Error("Output missing expiration date '2025-06-15'")
	}
	if !strings.Contains(output, "Test Registrar") {
		t.Error("Output missing registrar 'Test Registrar'")
	}
}

func TestCacheExpirationPersistence(t *testing.T) {
	cfg := testConfig()
	c := cache.New(cfg)

	// Set cache with expiration
	c.SetWithExpiry("persist-test.com", false, "2026-01-15")

	// Retrieve and verify expiration is preserved
	entry, cached := c.GetEntry("persist-test.com")
	if !cached {
		t.Fatal("Entry should be cached")
	}
	if entry.ExpiresAt != "2026-01-15" {
		t.Errorf("ExpiresAt = %q, want %q", entry.ExpiresAt, "2026-01-15")
	}
	if entry.Available != false {
		t.Error("Available should be false")
	}

	// Test that old Get still works (backwards compatibility)
	available, cached := c.Get("persist-test.com")
	if !cached {
		t.Error("Get should return cached=true")
	}
	if available != false {
		t.Error("Get should return available=false")
	}
}

func TestWHOISInfoInDomainResult(t *testing.T) {
	whois := &domain.WHOISInfo{
		Domain:      "test.com",
		Registrar:   "Test Registrar Inc.",
		CreatedDate: "2020-01-01",
		UpdatedDate: "2024-06-15",
		ExpiresDate: "2025-01-01",
		Status:      "active",
		NameServers: []string{"ns1.test.com", "ns2.test.com"},
	}

	result := domain.Result{
		Domain:    "test.com",
		Available: false,
		ExpiresAt: "2025-01-01",
		Registrar: "Test Registrar Inc.",
		WHOIS:     whois,
	}

	// Marshal and unmarshal to verify JSON serialization
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	var decoded domain.Result
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if decoded.WHOIS == nil {
		t.Fatal("WHOIS should not be nil after unmarshal")
	}

	if decoded.WHOIS.Registrar != "Test Registrar Inc." {
		t.Errorf("WHOIS.Registrar = %q, want %q", decoded.WHOIS.Registrar, "Test Registrar Inc.")
	}

	if len(decoded.WHOIS.NameServers) != 2 {
		t.Errorf("WHOIS.NameServers count = %d, want 2", len(decoded.WHOIS.NameServers))
	}
}

func TestMultipleDomainsFlagCombinations(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantWhois   bool
		wantJSON    bool
		wantDomains []string
	}{
		{
			name:        "multiple domains with json",
			args:        []string{"--json", "a.com", "b.net"},
			wantJSON:    true,
			wantWhois:   false,
			wantDomains: []string{"a.com", "b.net"},
		},
		{
			name:        "multiple domains with whois",
			args:        []string{"--whois", "a.com", "b.net", "c.org"},
			wantJSON:    false,
			wantWhois:   true,
			wantDomains: []string{"a.com", "b.net", "c.org"},
		},
		{
			name:        "multiple domains with both flags",
			args:        []string{"--json", "--whois", "x.io", "y.dev"},
			wantJSON:    true,
			wantWhois:   true,
			wantDomains: []string{"x.io", "y.dev"},
		},
		{
			name:        "short flags",
			args:        []string{"-j", "-w", "test.com"},
			wantJSON:    true,
			wantWhois:   true,
			wantDomains: []string{"test.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDomains, cfg := parseTestFlags(tt.args)

			if cfg.ShowWhois != tt.wantWhois {
				t.Errorf("ShowWhois = %v, want %v", cfg.ShowWhois, tt.wantWhois)
			}

			if cfg.JSONOutput != tt.wantJSON {
				t.Errorf("JSONOutput = %v, want %v", cfg.JSONOutput, tt.wantJSON)
			}

			if len(gotDomains) != len(tt.wantDomains) {
				t.Errorf("got %d domains, want %d", len(gotDomains), len(tt.wantDomains))
			}

			for i, want := range tt.wantDomains {
				if i < len(gotDomains) && gotDomains[i] != want {
					t.Errorf("domain[%d] = %q, want %q", i, gotDomains[i], want)
				}
			}
		})
	}
}

func TestExpandBraces(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "single domain no braces",
			args: []string{"example.com"},
			want: []string{"example.com"},
		},
		{
			name: "brace expansion single",
			args: []string{"example.{com,net,org}"},
			want: []string{"example.com", "example.net", "example.org"},
		},
		{
			name: "multiple args with one brace expansion",
			args: []string{"foo.com", "example.{net,org}"},
			want: []string{"foo.com", "example.net", "example.org"},
		},
		{
			name: "two brace expansions",
			args: []string{"a.{com,net}", "b.{io,dev}"},
			want: []string{"a.com", "a.net", "b.io", "b.dev"},
		},
		{
			name: "brace with spaces",
			args: []string{"test.{ com , net }"},
			want: []string{"test.com", "test.net"},
		},
		{
			name: "single option in braces returns original",
			args: []string{"test.{com}"},
			want: []string{"test.{com}"},
		},
		{
			name: "no closing brace returns original",
			args: []string{"test.{com,net"},
			want: []string{"test.{com,net"},
		},
		{
			name: "no opening brace returns original",
			args: []string{"test.com,net}"},
			want: []string{"test.com,net}"},
		},
		{
			name: "empty args",
			args: []string{},
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expandBraces(tt.args)
			if len(got) != len(tt.want) {
				t.Errorf("expandBraces(%v) returned %d items, want %d", tt.args, len(got), len(tt.want))
				return
			}
			for i, want := range tt.want {
				if got[i] != want {
					t.Errorf("expandBraces(%v)[%d] = %q, want %q", tt.args, i, got[i], want)
				}
			}
		})
	}
}

func TestReadWordlistFile(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		extension string
		want      []string
		wantErr   bool
	}{
		{
			name:      "words with extension",
			content:   "foo\nbar\nbaz",
			extension: tldCom,
			want:      []string{"foo.com", "bar.com", "baz.com"},
		},
		{
			name:      "full domains ignore extension",
			content:   "foo.com\nbar.net\nbaz.org",
			extension: "io",
			want:      []string{"foo.com", "bar.net", "baz.org"},
		},
		{
			name:      "mixed words and domains",
			content:   "foo\nbar.net\nbaz",
			extension: tldCom,
			want:      []string{"foo.com", "bar.net", "baz.com"},
		},
		{
			name:      "empty lines skipped",
			content:   "foo\n\nbar\n  \nbaz",
			extension: tldCom,
			want:      []string{"foo.com", "bar.com", "baz.com"},
		},
		{
			name:      "comments skipped",
			content:   "# this is a comment\nfoo\n# another comment\nbar",
			extension: tldCom,
			want:      []string{"foo.com", "bar.com"},
		},
		{
			name:      "whitespace trimmed",
			content:   "  foo  \n\tbar\t\n  baz  ",
			extension: tldCom,
			want:      []string{"foo.com", "bar.com", "baz.com"},
		},
		{
			name:      "invalid names filtered",
			content:   "foo\n-invalid\ninvalid-\nOK\ngood",
			extension: tldCom,
			want:      []string{"foo.com", "ok.com", "good.com"}, // -invalid and invalid- filtered, OK lowercased to ok
		},
		{
			name:      "empty file",
			content:   "",
			extension: tldCom,
			want:      []string{},
		},
		{
			name:      "words without extension error",
			content:   "foo\nbar",
			extension: "",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp file
			tmpFile, err := os.CreateTemp("", "wordlist-*.txt")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			defer func() { _ = os.Remove(tmpFile.Name()) }()

			if _, err := tmpFile.WriteString(tt.content); err != nil {
				t.Fatalf("Failed to write to temp file: %v", err)
			}
			_ = tmpFile.Close()

			got, err := readWordlistFile(tmpFile.Name(), tt.extension)
			if (err != nil) != tt.wantErr {
				t.Errorf("readWordlistFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}

			if len(got) != len(tt.want) {
				t.Errorf("readWordlistFile() returned %d items, want %d: got %v", len(got), len(tt.want), got)
				return
			}
			for i, want := range tt.want {
				if got[i] != want {
					t.Errorf("readWordlistFile()[%d] = %q, want %q", i, got[i], want)
				}
			}
		})
	}
}

func TestReadWordlistFileNotFound(t *testing.T) {
	_, err := readWordlistFile("/nonexistent/file.txt", tldCom)
	if err == nil {
		t.Error("readWordlistFile() should error for nonexistent file")
	}
}

func TestDaysUntilExpiry(t *testing.T) {
	// Create dates relative to now for testing
	now := time.Now()

	tests := []struct {
		name       string
		expiryDate string
		wantDays   int
		wantError  bool
	}{
		{
			name:       "30 days from now",
			expiryDate: now.AddDate(0, 0, 30).Format("2006-01-02"),
			wantDays:   30,
		},
		{
			name:       "expired yesterday",
			expiryDate: now.AddDate(0, 0, -1).Format("2006-01-02"),
			wantDays:   -1,
		},
		{
			name:       "expires today",
			expiryDate: now.Format("2006-01-02"),
			wantDays:   0,
		},
		{
			name:       "365 days from now",
			expiryDate: now.AddDate(0, 0, 365).Format("2006-01-02"),
			wantDays:   365,
		},
		{
			name:       "empty date",
			expiryDate: "",
			wantDays:   -1,
			wantError:  true,
		},
		{
			name:       "invalid date format",
			expiryDate: "not-a-date",
			wantDays:   -1,
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := daysUntilExpiry(tt.expiryDate)
			if (err != nil) != tt.wantError {
				t.Errorf("daysUntilExpiry(%q) error = %v, wantError %v", tt.expiryDate, err, tt.wantError)
				return
			}
			if !tt.wantError && got != tt.wantDays {
				t.Errorf("daysUntilExpiry(%q) = %d, want %d", tt.expiryDate, got, tt.wantDays)
			}
		})
	}
}

func TestIsExpiringSoon(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name       string
		expiryDate string
		threshold  int
		want       bool
	}{
		{
			name:       "expiring in 10 days with 30 day threshold",
			expiryDate: now.AddDate(0, 0, 10).Format("2006-01-02"),
			threshold:  30,
			want:       true,
		},
		{
			name:       "expiring in 60 days with 30 day threshold",
			expiryDate: now.AddDate(0, 0, 60).Format("2006-01-02"),
			threshold:  30,
			want:       false,
		},
		{
			name:       "already expired",
			expiryDate: now.AddDate(0, 0, -5).Format("2006-01-02"),
			threshold:  30,
			want:       true,
		},
		{
			name:       "empty date returns false",
			expiryDate: "",
			threshold:  30,
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isExpiringSoon(tt.expiryDate, tt.threshold); got != tt.want {
				t.Errorf("isExpiringSoon(%q, %d) = %v, want %v", tt.expiryDate, tt.threshold, got, tt.want)
			}
		})
	}
}

func TestApplyPrefixSuffix(t *testing.T) {
	tests := []struct {
		name    string
		domains []string
		prefix  string
		suffix  string
		want    []string
	}{
		{
			name:    "prefix only",
			domains: []string{"foo.com", "bar.net"},
			prefix:  "get",
			suffix:  "",
			want:    []string{"getfoo.com", "getbar.net"},
		},
		{
			name:    "suffix only",
			domains: []string{"foo.com", "bar.net"},
			prefix:  "",
			suffix:  tldApp,
			want:    []string{"fooapp.com", "barapp.net"},
		},
		{
			name:    "both prefix and suffix",
			domains: []string{"cloud.io"},
			prefix:  "my",
			suffix:  "hub",
			want:    []string{"mycloudhub.io"},
		},
		{
			name:    "no prefix or suffix returns original",
			domains: []string{"test.com"},
			prefix:  "",
			suffix:  "",
			want:    []string{"test.com"},
		},
		{
			name:    "handles subdomains",
			domains: []string{"www.test.com"},
			prefix:  "get",
			suffix:  "",
			want:    []string{"getwww.test.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyPrefixSuffix(tt.domains, tt.prefix, tt.suffix)
			if len(got) != len(tt.want) {
				t.Errorf("applyPrefixSuffix() returned %d items, want %d", len(got), len(tt.want))
				return
			}
			for i, want := range tt.want {
				if got[i] != want {
					t.Errorf("applyPrefixSuffix()[%d] = %q, want %q", i, got[i], want)
				}
			}
		})
	}
}

func TestExpandPattern(t *testing.T) {
	tests := []struct {
		name      string
		pattern   string
		extension string
		chars     string
		maxCount  int
		wantMin   int
		wantMax   int
		wantSome  []string // Some expected domains in the result
	}{
		{
			name:      "prefix wildcard *ai",
			pattern:   "*ai",
			extension: tldCom,
			chars:     "abc",
			maxCount:  100,
			wantMin:   3, // aai, bai, cai
			wantMax:   3,
			wantSome:  []string{"aai.com", "bai.com", "cai.com"},
		},
		{
			name:      "suffix wildcard go*",
			pattern:   "go*",
			extension: "io",
			chars:     "ab",
			maxCount:  100,
			wantMin:   2, // goa, gob
			wantMax:   2,
			wantSome:  []string{"goa.io", "gob.io"},
		},
		{
			name:      "single char wildcard ?est",
			pattern:   "?est",
			extension: tldCom,
			chars:     "brt",
			maxCount:  100,
			wantMin:   3, // best, rest, test
			wantMax:   3,
			wantSome:  []string{"best.com", "rest.com", "test.com"},
		},
		{
			name:      "multiple wildcards *ai*",
			pattern:   "*ai*",
			extension: tldCom,
			chars:     "ab",
			maxCount:  100,
			wantMin:   4, // aaia, aaib, baia, baib
			wantMax:   4,
			wantSome:  []string{"aaia.com", "baib.com"},
		},
		{
			name:      "no wildcard returns single",
			pattern:   "test",
			extension: tldCom,
			chars:     "abc",
			maxCount:  100,
			wantMin:   1,
			wantMax:   1,
			wantSome:  []string{"test.com"},
		},
		{
			name:      "max count limits results",
			pattern:   "***",
			extension: tldCom,
			chars:     "abcdefghij",
			maxCount:  20,
			wantMin:   20,
			wantMax:   20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expandPattern(tt.pattern, tt.extension, tt.chars, tt.maxCount)

			if len(got) < tt.wantMin || len(got) > tt.wantMax {
				t.Errorf("expandPattern(%q) returned %d items, want %d-%d", tt.pattern, len(got), tt.wantMin, tt.wantMax)
			}

			for _, want := range tt.wantSome {
				found := false
				for _, g := range got {
					if g == want {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expandPattern(%q) missing expected %q", tt.pattern, want)
				}
			}
		})
	}
}

func TestGenerateSuggestions(t *testing.T) {
	tests := []struct {
		name       string
		domain     string
		wantCount  int
		wantFirst  string
		wantExclude string // Should not include original TLD
	}{
		{
			name:        "com domain suggests other TLDs",
			domain:      "example.com",
			wantCount:   5,
			wantFirst:   "example.net",
			wantExclude: "example.com",
		},
		{
			name:        "net domain suggests other TLDs",
			domain:      "test.net",
			wantCount:   5,
			wantFirst:   "test.com",
			wantExclude: "test.net",
		},
		{
			name:        "io domain suggests other TLDs",
			domain:      "myapp.io",
			wantCount:   5,
			wantFirst:   "myapp.com",
			wantExclude: "myapp.io",
		},
		{
			name:       "invalid domain returns empty",
			domain:     "nodot",
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateSuggestions(tt.domain)

			if len(got) != tt.wantCount {
				t.Errorf("generateSuggestions(%q) returned %d suggestions, want %d: %v", tt.domain, len(got), tt.wantCount, got)
				return
			}

			if tt.wantCount == 0 {
				return
			}

			if got[0] != tt.wantFirst {
				t.Errorf("generateSuggestions(%q)[0] = %q, want %q", tt.domain, got[0], tt.wantFirst)
			}

			for _, s := range got {
				if s == tt.wantExclude {
					t.Errorf("generateSuggestions(%q) should not include original domain %q", tt.domain, tt.wantExclude)
				}
			}
		})
	}
}

func TestGetPriceInfo(t *testing.T) {
	// Initialize cfg for the test
	cfg = config.New()
	cfg.Currency = "USD"

	tests := []struct {
		name    string
		tld     string
		wantNil bool
	}{
		{"com TLD has price", tldCom, false},
		{"io TLD has price", "io", false},
		{"unknown TLD has default price", "unknowntld", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price := getPriceInfo(tt.tld)

			if tt.wantNil && price != nil {
				t.Errorf("getPriceInfo(%q) = %v, want nil", tt.tld, price)
			}

			if !tt.wantNil && price == nil {
				t.Errorf("getPriceInfo(%q) = nil, want non-nil", tt.tld)
			}

			if price != nil {
				if price.Registration <= 0 {
					t.Errorf("getPriceInfo(%q).Registration = %.2f, want > 0", tt.tld, price.Registration)
				}
				if price.Currency != "USD" {
					t.Errorf("getPriceInfo(%q).Currency = %q, want USD", tt.tld, price.Currency)
				}
			}
		})
	}
}

func TestDomainResultWithPrice(t *testing.T) {
	result := domain.Result{
		Domain:    "example.com",
		Available: true,
		Price: &domain.PriceInfo{
			Registration: 12.99,
			Renewal:      12.99,
			Currency:     "USD",
			IsEstimate:   true,
		},
	}

	// Verify JSON serialization
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	var decoded domain.Result
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if decoded.Price == nil {
		t.Fatal("Price should not be nil after unmarshal")
	}

	if decoded.Price.Registration != 12.99 {
		t.Errorf("Price.Registration = %.2f, want 12.99", decoded.Price.Registration)
	}

	if !decoded.Price.IsEstimate {
		t.Error("Price.IsEstimate should be true")
	}
}

func TestParseWHOISInfoVariousFormats(t *testing.T) {
	tests := []struct {
		name     string
		response string
		check    func(t *testing.T, info domain.WHOISInfo)
	}{
		{
			name: "standard format",
			response: `Domain Name: EXAMPLE.COM
Registrar: Example Registrar
Creation Date: 2020-01-15T00:00:00Z
Updated Date: 2024-06-20
Registry Expiry Date: 2025-01-15
Domain Status: clientTransferProhibited
Name Server: NS1.EXAMPLE.COM
Name Server: NS2.EXAMPLE.COM`,
			check: func(t *testing.T, info domain.WHOISInfo) {
				if info.Domain != "EXAMPLE.COM" {
					t.Errorf("Domain = %q", info.Domain)
				}
				if info.Registrar != "Example Registrar" {
					t.Errorf("Registrar = %q", info.Registrar)
				}
				if info.CreatedDate != "2020-01-15" {
					t.Errorf("CreatedDate = %q", info.CreatedDate)
				}
				if info.ExpiresDate != "2025-01-15" {
					t.Errorf("ExpiresDate = %q", info.ExpiresDate)
				}
				if len(info.NameServers) != 2 {
					t.Errorf("NameServers count = %d", len(info.NameServers))
				}
			},
		},
		{
			name: "alternative date formats",
			response: `Domain Name: test.org
Created: 15-Jan-2020
Expires: 2025-06-30
Modified: 2024.03.15`,
			check: func(t *testing.T, info domain.WHOISInfo) {
				if info.ExpiresDate != "2025-06-30" {
					t.Errorf("ExpiresDate = %q, want 2025-06-30", info.ExpiresDate)
				}
			},
		},
		{
			name: "paid-till format (Russian registrars)",
			response: `domain: test.ru
paid-till: 2025-12-31`,
			check: func(t *testing.T, info domain.WHOISInfo) {
				if info.ExpiresDate != "2025-12-31" {
					t.Errorf("ExpiresDate = %q, want 2025-12-31", info.ExpiresDate)
				}
			},
		},
		{
			name: "dotted format (.tn style)",
			response: `Domain name.........: example.tn
Creation date.......: 05-12-2018 11:02:02 GMT+1
Domain status.......: Active
Registrar...........: ATI
DNS1................: ns1.example.tn`,
			check: func(t *testing.T, info domain.WHOISInfo) {
				if info.Domain != "example.tn" {
					t.Errorf("Domain = %q, want example.tn", info.Domain)
				}
				if info.Registrar != "ATI" {
					t.Errorf("Registrar = %q, want ATI", info.Registrar)
				}
				if info.Status != "Active" {
					t.Errorf("Status = %q, want Active", info.Status)
				}
				if len(info.NameServers) != 1 || info.NameServers[0] != "ns1.example.tn" {
					t.Errorf("NameServers = %v, want [ns1.example.tn]", info.NameServers)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := checker.ParseWHOISResponse(tt.response)
			tt.check(t, info)
		})
	}
}
