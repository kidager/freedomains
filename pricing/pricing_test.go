package pricing

import (
	"testing"
)

func TestGetFallbackPrice(t *testing.T) {
	client := NewClient()

	tests := []struct {
		name    string
		tld     string
		wantReg float64
		wantRen float64
	}{
		{"com TLD", tldCom, 10.44, 10.44},
		{"net TLD", tldNet, 11.84, 11.84},
		{"io TLD", "io", 45.00, 45.00},
		{"ai TLD", "ai", 70.00, 70.00},
		{"unknown TLD defaults", "xyz123", 15.00, 15.00},
		{"uppercase TLD normalized", "COM", 10.44, 10.44},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price, err := client.getFallbackPrice(tt.tld)
			if err != nil {
				t.Errorf("getFallbackPrice(%q) error = %v", tt.tld, err)
				return
			}

			if price.Registration != tt.wantReg {
				t.Errorf("getFallbackPrice(%q).Registration = %.2f, want %.2f", tt.tld, price.Registration, tt.wantReg)
			}

			if price.Renewal != tt.wantRen {
				t.Errorf("getFallbackPrice(%q).Renewal = %.2f, want %.2f", tt.tld, price.Renewal, tt.wantRen)
			}

			if price.Currency != "USD" {
				t.Errorf("getFallbackPrice(%q).Currency = %q, want USD", tt.tld, price.Currency)
			}
		})
	}
}

func TestNewClient(t *testing.T) {
	t.Run("without API key", func(t *testing.T) {
		t.Setenv("NAMESILO_API_KEY", "")
		client := NewClient()

		if client == nil {
			t.Fatal("NewClient() returned nil")
		}

		if client.IsAPIConfigured() {
			t.Error("IsAPIConfigured() = true, want false when no API key")
		}
	})

	t.Run("with API key", func(t *testing.T) {
		t.Setenv("NAMESILO_API_KEY", "test-key")

		client := NewClient()

		if client == nil {
			t.Fatal("NewClient() returned nil")
		}

		if !client.IsAPIConfigured() {
			t.Error("IsAPIConfigured() = false, want true when API key is set")
		}
	})
}

func TestHasAPIKey(t *testing.T) {
	t.Run("without API key", func(t *testing.T) {
		t.Setenv("NAMESILO_API_KEY", "")
		if HasAPIKey() {
			t.Error("HasAPIKey() = true, want false")
		}
	})

	t.Run("with API key", func(t *testing.T) {
		t.Setenv("NAMESILO_API_KEY", "test-key")

		if !HasAPIKey() {
			t.Error("HasAPIKey() = false, want true")
		}
	})
}

func TestIsConfigured(t *testing.T) {
	// IsConfigured always returns true since we have fallback prices
	if !IsConfigured() {
		t.Error("IsConfigured() = false, want true (always has fallback)")
	}
}

func TestFallbackPricesTable(t *testing.T) {
	// Verify that all fallback prices have required fields
	for tld, price := range FallbackPrices {
		if price.TLD != tld {
			t.Errorf("FallbackPrices[%q].TLD = %q, want %q", tld, price.TLD, tld)
		}

		if price.Registration <= 0 {
			t.Errorf("FallbackPrices[%q].Registration = %.2f, want > 0", tld, price.Registration)
		}

		if price.Renewal <= 0 {
			t.Errorf("FallbackPrices[%q].Renewal = %.2f, want > 0", tld, price.Renewal)
		}

		if price.Currency != "USD" {
			t.Errorf("FallbackPrices[%q].Currency = %q, want USD", tld, price.Currency)
		}
	}

	// Verify common TLDs are present
	requiredTLDs := []string{tldCom, tldNet, "org", "io", "dev", "app", "ai", "co"}
	for _, tld := range requiredTLDs {
		if _, ok := FallbackPrices[tld]; !ok {
			t.Errorf("FallbackPrices missing required TLD: %s", tld)
		}
	}
}

func TestIsUsingLiveData(t *testing.T) {
	// Reset the cache for testing
	cloudflareCacheMu.Lock()
	cloudflareCache = nil
	cloudflareCacheMu.Unlock()

	if IsUsingLiveData() {
		t.Error("IsUsingLiveData() = true, want false when cache is empty")
	}
}
