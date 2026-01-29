package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/kidager/freedomains/checker"
	"github.com/kidager/freedomains/config"
)

// Messages
type domainCheckedMsg struct {
	domain    string
	available bool
}
type checkCompleteMsg struct{}

// Model for bubbletea.
type Model struct {
	// Config
	cfg       *config.Config
	extension string
	minLength int
	maxLength int
	method    string
	total     int
	warning   string

	// Progress
	checked   int
	available []string
	progress  progress.Model
	spinner   spinner.Model

	// State
	domains   []string
	startTime time.Time
	done      bool
	quitting  bool

	// Concurrency
	workChan   chan string
	resultChan chan domainCheckedMsg
	wg         *sync.WaitGroup

	// Checker
	chk checker.Checker

	// Terminal size
	width  int
	height int
}

// NewModel creates a new bubbletea model.
func NewModel(cfg *config.Config, extension string, minLen, maxLen int, domains []string, warning, method string, chk checker.Checker) Model {
	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(50),
	)

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4"))

	return Model{
		cfg:        cfg,
		extension:  extension,
		minLength:  minLen,
		maxLength:  maxLen,
		method:     method,
		total:      len(domains),
		warning:    warning,
		domains:    domains,
		progress:   p,
		spinner:    s,
		startTime:  time.Now(),
		available:  make([]string, 0),
		workChan:   make(chan string, len(domains)),
		resultChan: make(chan domainCheckedMsg, 100),
		wg:         &sync.WaitGroup{},
		chk:        chk,
		width:      80,
		height:     24,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	// Start workers
	go m.startWorkers()

	// Send work
	go func() {
		for _, domain := range m.domains {
			m.workChan <- domain
		}
		close(m.workChan)
	}()

	return tea.Batch(
		m.spinner.Tick,
		m.waitForResult(),
	)
}

func (m *Model) startWorkers() {
	for i := 0; i < m.cfg.Workers; i++ {
		m.wg.Add(1)
		go func() {
			defer m.wg.Done()
			for domain := range m.workChan {
				isAvailable, fromCache := m.chk.Check(domain)
				m.resultChan <- domainCheckedMsg{domain: domain, available: isAvailable}

				// Rate limiting only if we actually queried (not from cache)
				if !fromCache {
					if m.method == "WHOIS" {
						time.Sleep(500 * time.Millisecond)
					} else {
						time.Sleep(100 * time.Millisecond)
					}
				}
			}
		}()
	}

	// Wait for all workers and close result channel
	go func() {
		m.wg.Wait()
		close(m.resultChan)
	}()
}

func (m Model) waitForResult() tea.Cmd {
	return func() tea.Msg {
		result, ok := <-m.resultChan
		if !ok {
			return checkCompleteMsg{}
		}
		return result
	}
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.progress.Width = msg.Width - 20
		if m.progress.Width > 60 {
			m.progress.Width = 60
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case domainCheckedMsg:
		m.checked++
		if msg.available {
			m.available = append(m.available, msg.domain)
		}
		return m, m.waitForResult()

	case checkCompleteMsg:
		m.done = true
		return m, tea.Quit

	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd
	}

	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	var b strings.Builder

	// Title
	b.WriteString(TitleStyle.Render("🌐 Free Domains Checker"))
	b.WriteString("\n\n")

	// Format length display
	var lengthStr string
	if m.minLength == m.maxLength {
		lengthStr = strconv.Itoa(m.minLength)
	} else {
		lengthStr = fmt.Sprintf("%d-%d", m.minLength, m.maxLength)
	}

	// Header with config
	headerContent := fmt.Sprintf(
		"%s %s   %s %s   %s %s   %s %s",
		LabelStyle.Render("Extension:"),
		ValueStyle.Render("."+m.extension),
		LabelStyle.Render("Length:"),
		ValueStyle.Render(lengthStr),
		LabelStyle.Render("Total:"),
		ValueStyle.Render(strconv.Itoa(m.total)),
		LabelStyle.Render("Method:"),
		ValueStyle.Render(m.method),
	)
	b.WriteString(HeaderStyle.Render(headerContent))
	b.WriteString("\n")

	// Warning if applicable
	if m.warning != "" {
		b.WriteString(WarningStyle.Render("⚠ " + m.warning))
		b.WriteString("\n")
	}

	// Progress section
	pct := float64(m.checked) / float64(m.total)
	elapsed := time.Since(m.startTime).Round(time.Second)

	var eta string
	switch {
	case m.checked > 0 && !m.done && !m.quitting:
		remaining := time.Duration(float64(elapsed) / float64(m.checked) * float64(m.total-m.checked))
		eta = remaining.Round(time.Second).String()
	case m.done:
		eta = "Done!"
	case m.quitting:
		eta = "Cancelled"
	default:
		eta = "Calculating..."
	}

	if !m.done && !m.quitting {
		b.WriteString(m.spinner.View())
		b.WriteString(" ")
	}

	b.WriteString(m.progress.ViewAs(pct))
	b.WriteString("\n\n")

	// Stats line
	statsLine := fmt.Sprintf(
		"%s %s   %s %s   %s %s   %s %s",
		LabelStyle.Render("Checked:"),
		ValueStyle.Render(fmt.Sprintf("%d/%d", m.checked, m.total)),
		LabelStyle.Render("Found:"),
		SuccessStyle.Render(strconv.Itoa(len(m.available))),
		LabelStyle.Render("Elapsed:"),
		DimStyle.Render(elapsed.String()),
		LabelStyle.Render("ETA:"),
		DimStyle.Render(eta),
	)
	b.WriteString(statsLine)
	b.WriteString("\n")

	// Results section
	if len(m.available) > 0 {
		var results strings.Builder
		results.WriteString(SuccessStyle.Render(fmt.Sprintf("✓ Found %d available domains:", len(m.available))))
		results.WriteString("\n\n")

		// Show domains in columns
		cols := 4
		if m.width < 80 {
			cols = 2
		}

		for i, d := range m.available {
			results.WriteString(DomainStyle.Render(fmt.Sprintf("  %-15s", d)))
			if (i+1)%cols == 0 {
				results.WriteString("\n")
			}
		}
		if len(m.available)%cols != 0 {
			results.WriteString("\n")
		}

		b.WriteString(ResultBoxStyle.Render(results.String()))
	}

	// Final summary when done or cancelled
	if m.done || m.quitting {
		b.WriteString("\n\n")
		if m.quitting {
			b.WriteString(WarningStyle.Render("⚠ Cancelled"))
		} else {
			b.WriteString(TitleStyle.Render("✓ Complete"))
		}
		b.WriteString("\n\n")

		summary := fmt.Sprintf(
			"%s %s\n%s %s\n%s %s\n%s %s",
			LabelStyle.Render("Total checked:"),
			ValueStyle.Render(fmt.Sprintf("%d/%d", m.checked, m.total)),
			LabelStyle.Render("Available:"),
			SuccessStyle.Render(strconv.Itoa(len(m.available))),
			LabelStyle.Render("Taken:"),
			ErrorStyle.Render(strconv.Itoa(m.checked-len(m.available))),
			LabelStyle.Render("Time:"),
			DimStyle.Render(elapsed.String()),
		)
		b.WriteString(summary)
		b.WriteString("\n\n")
		b.WriteString(DimStyle.Render("Note: Always verify availability with a registrar before purchasing."))
		b.WriteString("\n")
		b.WriteString(DimStyle.Render("Some domains may be reserved by registries but not shown in WHOIS."))
		b.WriteString("\n")
	} else {
		b.WriteString("\n\n")
		b.WriteString(DimStyle.Render("Press Ctrl+C to quit"))
	}

	return b.String()
}

// BulkCheckSimple is a simple fallback for non-TTY environments.
func BulkCheckSimple(cfg *config.Config, extension string, minLen, maxLen int, domains []string, warning, method string, chk checker.Checker) {
	total := len(domains)

	var lengthStr string
	if minLen == maxLen {
		lengthStr = fmt.Sprintf("%d chars", minLen)
	} else {
		lengthStr = fmt.Sprintf("%d-%d chars", minLen, maxLen)
	}

	fmt.Printf("Checking %d .%s domains (%s) via %s\n", total, extension, lengthStr, method)
	if warning != "" {
		fmt.Printf("Warning: %s\n", warning)
	}
	fmt.Println()

	var mu sync.Mutex
	var available []string
	var checked int
	startTime := time.Now()

	work := make(chan string, total)
	var wg sync.WaitGroup

	for i := 0; i < cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for domain := range work {
				isAvailable, fromCache := chk.Check(domain)

				mu.Lock()
				checked++
				if isAvailable {
					available = append(available, domain)
					fmt.Printf("✓ %s\n", domain)
				}
				if checked%100 == 0 || checked == total {
					_, _ = fmt.Fprintf(os.Stderr, "\rProgress: %d/%d (found: %d)", checked, total, len(available))
				}
				mu.Unlock()

				// Rate limiting only if we actually queried
				if !fromCache {
					if method == "WHOIS" {
						time.Sleep(500 * time.Millisecond)
					} else {
						time.Sleep(100 * time.Millisecond)
					}
				}
			}
		}()
	}

	for _, domain := range domains {
		work <- domain
	}
	close(work)
	wg.Wait()

	elapsed := time.Since(startTime).Round(time.Second)
	_, _ = fmt.Fprintf(os.Stderr, "\n\n")
	fmt.Printf("=== Complete ===\n")
	fmt.Printf("Checked: %d | Available: %d | Time: %s\n", total, len(available), elapsed)
}

// IsTerminal checks if stdout is a terminal.
func IsTerminal() bool {
	fileInfo, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
