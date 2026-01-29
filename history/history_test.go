package history

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	t.Run("without API key returns nil", func(t *testing.T) {
		t.Setenv("WHOXY_API_KEY", "")
		client := NewClient()

		if client != nil {
			t.Error("NewClient() should return nil when no API key is set")
		}
	})

	t.Run("with API key returns client", func(t *testing.T) {
		t.Setenv("WHOXY_API_KEY", "test-key")

		client := NewClient()

		if client == nil {
			t.Error("NewClient() should return client when API key is set")
		}
	})
}

func TestIsConfigured(t *testing.T) {
	t.Run("without API key", func(t *testing.T) {
		t.Setenv("WHOXY_API_KEY", "")
		if IsConfigured() {
			t.Error("IsConfigured() = true, want false")
		}
	})

	t.Run("with API key", func(t *testing.T) {
		t.Setenv("WHOXY_API_KEY", "test-key")

		if !IsConfigured() {
			t.Error("IsConfigured() = false, want true")
		}
	})
}

func TestHistoricalRecordType(t *testing.T) {
	// Test that the struct fields are correctly named
	record := HistoricalRecord{
		Date:       "2024-01-15",
		Registrar:  "Test Registrar",
		NameServer: "ns1.example.com",
		CreatedAt:  "2020-01-01",
		ExpiresAt:  "2025-01-01",
	}

	if record.Date != "2024-01-15" {
		t.Errorf("Date = %q, want %q", record.Date, "2024-01-15")
	}

	if record.Registrar != "Test Registrar" {
		t.Errorf("Registrar = %q, want %q", record.Registrar, "Test Registrar")
	}

	if record.NameServer != "ns1.example.com" {
		t.Errorf("NameServer = %q, want %q", record.NameServer, "ns1.example.com")
	}
}

func TestWhoxyResponseType(t *testing.T) {
	// Test that the struct can be created
	response := WhoxyResponse{
		Status:     1,
		StatusDesc: "Success",
		DomainName: "example.com",
	}

	if response.Status != 1 {
		t.Errorf("Status = %d, want 1", response.Status)
	}

	if response.DomainName != "example.com" {
		t.Errorf("DomainName = %q, want %q", response.DomainName, "example.com")
	}
}

func TestWhoxyBalanceResponseType(t *testing.T) {
	response := WhoxyBalanceResponse{
		Status:         1,
		HistoryBalance: 1000.5,
	}

	if response.Status != 1 {
		t.Errorf("Status = %d, want 1", response.Status)
	}

	if response.HistoryBalance != 1000.5 {
		t.Errorf("HistoryBalance = %.2f, want 1000.5", response.HistoryBalance)
	}
}
