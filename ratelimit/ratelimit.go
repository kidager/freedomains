// Package ratelimit provides rate limit handling with exponential backoff.
package ratelimit

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// Action represents the user's choice when rate limited.
type Action int

const (
	// ActionRetry indicates to retry the request after waiting.
	ActionRetry Action = iota
	// ActionSkip indicates to skip this TLD and continue with others.
	ActionSkip
	// ActionCancel indicates to stop all checking.
	ActionCancel
)

const (
	// MaxRetries is the number of automatic retries before prompting user.
	MaxRetries = 5
	// BaseBackoff is the initial backoff duration.
	BaseBackoff = 2 * time.Second
	// MaxBackoff is the maximum backoff duration.
	MaxBackoff = 60 * time.Second
)

// Handler manages rate limit state and retries.
type Handler struct {
	mu           sync.Mutex
	failures     map[string]int       // server -> consecutive failures
	lastFailure  map[string]time.Time // server -> last failure time
	skippedTLDs  map[string]bool      // TLDs to skip
	cancelled    bool
	interactive  bool
}

// NewHandler creates a new rate limit handler.
func NewHandler(interactive bool) *Handler {
	return &Handler{
		failures:    make(map[string]int),
		lastFailure: make(map[string]time.Time),
		skippedTLDs: make(map[string]bool),
		interactive: interactive,
	}
}

// ShouldSkip returns true if the TLD should be skipped.
func (h *Handler) ShouldSkip(tld string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.skippedTLDs[tld] || h.cancelled
}

// IsCancelled returns true if all checking has been cancelled.
func (h *Handler) IsCancelled() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.cancelled
}

// RecordSuccess records a successful request, resetting the failure count.
func (h *Handler) RecordSuccess(server string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.failures[server] = 0
}

// RecordFailure records a rate limit failure and returns the action to take.
// If this is an automatic retry (under MaxRetries), it returns ActionRetry with a backoff duration.
// If MaxRetries is exceeded, it prompts the user (if interactive) or cancels.
func (h *Handler) RecordFailure(server, tld string) (Action, time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.failures[server]++
	h.lastFailure[server] = time.Now()
	count := h.failures[server]

	// Calculate backoff with exponential increase
	// Cap the exponent to prevent overflow (count is already bounded by MaxRetries check below)
	exp := count - 1
	if exp > 10 {
		exp = 10
	}
	backoff := BaseBackoff * time.Duration(1<<uint(exp)) //nolint:gosec // exp is capped at 10
	if backoff > MaxBackoff {
		backoff = MaxBackoff
	}

	// If under max retries, automatically retry with backoff
	if count < MaxRetries {
		return ActionRetry, backoff
	}

	// Max retries exceeded - prompt user or cancel
	if !h.interactive {
		// Non-interactive mode: skip this TLD
		h.skippedTLDs[tld] = true
		return ActionSkip, 0
	}

	// Prompt user for action
	h.mu.Unlock() // Unlock during user input
	action := h.promptUser(server, tld, count)
	h.mu.Lock()

	switch action {
	case ActionCancel:
		h.cancelled = true
	case ActionSkip:
		h.skippedTLDs[tld] = true
	case ActionRetry:
		h.failures[server] = 0 // Reset after user-initiated wait
	}

	return action, MaxBackoff
}

// promptUser asks the user what to do after rate limit failures.
func (h *Handler) promptUser(server, tld string, count int) Action {
	fmt.Printf("\n⚠ Rate limited by %s (%d consecutive failures)\n", server, count)
	fmt.Printf("Options:\n")
	fmt.Printf("  [W]ait  - Wait 60 seconds and retry\n")
	fmt.Printf("  [S]kip  - Skip .%s domains\n", tld)
	fmt.Printf("  [C]ancel - Stop all checking\n")
	fmt.Printf("Choice [W/s/c]: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	switch input {
	case "s":
		return ActionSkip
	case "c":
		return ActionCancel
	default:
		return ActionRetry
	}
}

// GetBackoff returns the recommended backoff duration for a server.
func (h *Handler) GetBackoff(server string) time.Duration {
	h.mu.Lock()
	defer h.mu.Unlock()

	count := h.failures[server]
	if count == 0 {
		return 0
	}

	// Cap the exponent to prevent overflow
	exp := count - 1
	if exp > 10 { // 2^10 = 1024, more than enough
		exp = 10
	}

	backoff := BaseBackoff * time.Duration(1<<uint(exp)) //nolint:gosec // exp is capped at 10
	if backoff > MaxBackoff || backoff <= 0 {          // Check for overflow
		backoff = MaxBackoff
	}

	return backoff
}

// GetFailureCount returns the number of consecutive failures for a server.
func (h *Handler) GetFailureCount(server string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.failures[server]
}
