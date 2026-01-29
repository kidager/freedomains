package ratelimit

import (
	"testing"
	"time"
)

func TestNewHandler(t *testing.T) {
	h := NewHandler(true)

	if h == nil {
		t.Fatal("NewHandler() returned nil")
	}

	if h.interactive != true {
		t.Error("interactive should be true")
	}

	if h.IsCancelled() {
		t.Error("IsCancelled() should be false initially")
	}
}

func TestShouldSkip(t *testing.T) {
	h := NewHandler(false)

	if h.ShouldSkip("com") {
		t.Error("ShouldSkip('com') should be false initially")
	}

	// Mark TLD as skipped
	h.skippedTLDs["com"] = true

	if !h.ShouldSkip("com") {
		t.Error("ShouldSkip('com') should be true after marking")
	}

	if h.ShouldSkip("net") {
		t.Error("ShouldSkip('net') should still be false")
	}
}

func TestRecordSuccess(t *testing.T) {
	h := NewHandler(false)

	// Record some failures first
	h.failures["server1"] = 3

	// Record success
	h.RecordSuccess("server1")

	if h.failures["server1"] != 0 {
		t.Errorf("failures['server1'] = %d, want 0 after success", h.failures["server1"])
	}
}

func TestRecordFailureAutoRetry(t *testing.T) {
	h := NewHandler(false)

	// First few failures should auto-retry
	for i := 1; i < MaxRetries; i++ {
		action, backoff := h.RecordFailure("server1", "com")

		if action != ActionRetry {
			t.Errorf("Failure %d: action = %v, want ActionRetry", i, action)
		}

		if backoff <= 0 {
			t.Errorf("Failure %d: backoff = %v, want > 0", i, backoff)
		}

		// Verify exponential backoff
		expectedBackoff := BaseBackoff * time.Duration(1<<uint(i-1))
		if expectedBackoff > MaxBackoff {
			expectedBackoff = MaxBackoff
		}
		if backoff != expectedBackoff {
			t.Errorf("Failure %d: backoff = %v, want %v", i, backoff, expectedBackoff)
		}
	}
}

func TestRecordFailureNonInteractiveSkips(t *testing.T) {
	h := NewHandler(false) // Non-interactive

	// Exhaust automatic retries
	for i := 0; i < MaxRetries; i++ {
		h.RecordFailure("server1", "com")
	}

	// Next failure should skip (non-interactive mode)
	action, _ := h.RecordFailure("server1", "com")

	if action != ActionSkip {
		t.Errorf("action = %v, want ActionSkip in non-interactive mode", action)
	}

	if !h.ShouldSkip("com") {
		t.Error("ShouldSkip('com') should be true after skip action")
	}
}

func TestGetBackoff(t *testing.T) {
	h := NewHandler(false)

	// No failures - no backoff
	if backoff := h.GetBackoff("server1"); backoff != 0 {
		t.Errorf("GetBackoff('server1') = %v, want 0 with no failures", backoff)
	}

	// Record failure
	h.failures["server1"] = 1

	backoff := h.GetBackoff("server1")
	if backoff != BaseBackoff {
		t.Errorf("GetBackoff('server1') = %v, want %v", backoff, BaseBackoff)
	}

	// More failures = longer backoff
	h.failures["server1"] = 3
	backoff = h.GetBackoff("server1")
	expected := BaseBackoff * 4 // 2^(3-1) = 4
	if backoff != expected {
		t.Errorf("GetBackoff('server1') = %v, want %v", backoff, expected)
	}
}

func TestGetFailureCount(t *testing.T) {
	h := NewHandler(false)

	if count := h.GetFailureCount("server1"); count != 0 {
		t.Errorf("GetFailureCount('server1') = %d, want 0", count)
	}

	h.failures["server1"] = 5

	if count := h.GetFailureCount("server1"); count != 5 {
		t.Errorf("GetFailureCount('server1') = %d, want 5", count)
	}
}

func TestIsCancelled(t *testing.T) {
	h := NewHandler(false)

	if h.IsCancelled() {
		t.Error("IsCancelled() should be false initially")
	}

	h.cancelled = true

	if !h.IsCancelled() {
		t.Error("IsCancelled() should be true after cancellation")
	}
}

func TestShouldSkipWhenCancelled(t *testing.T) {
	h := NewHandler(false)

	h.cancelled = true

	// All TLDs should be "skipped" when cancelled
	if !h.ShouldSkip("com") {
		t.Error("ShouldSkip('com') should be true when cancelled")
	}

	if !h.ShouldSkip("net") {
		t.Error("ShouldSkip('net') should be true when cancelled")
	}
}

func TestBackoffCap(t *testing.T) {
	h := NewHandler(false)

	// Set very high failure count
	h.failures["server1"] = 100

	backoff := h.GetBackoff("server1")
	if backoff > MaxBackoff {
		t.Errorf("GetBackoff() = %v, should be capped at %v", backoff, MaxBackoff)
	}

	if backoff != MaxBackoff {
		t.Errorf("GetBackoff() = %v, want %v (max)", backoff, MaxBackoff)
	}
}
