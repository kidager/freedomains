package domain

import (
	"fmt"
	"strings"
)

// MaxFullScanLength is the maximum length for full combination scan.
const MaxFullScanLength = 5

// PriorityKeywords are checked first (personal keywords).
var PriorityKeywords = []string{
	"j", "c", "jc", "j-c", "jch", "jacem", "chaieb", "kidager", "kebili",
}

// PopularKeywords are common domain keywords that people search for.
var PopularKeywords = []string{
	// ===== BY LENGTH =====

	// Popular 2-letter words (highly valuable)
	"ai", "io", "go", "my", "co", "me", "us", "uk", "tv", "dj", "vr", "ar",
	"hr", "it", "ip", "id", "ad", "do", "no", "so", "up", "on", "in", "at",
	"to", "be", "we", "hi", "ok", "ox", "ax", "ex", "pi", "qi", "pm", "am",
	"pc", "hq", "qa", "pr", "hr", "ml", "vc", "rx", "fx", "bx", "mx", "px",

	// Popular 3-letter words
	"app", "dev", "web", "api", "pro", "bot", "hub", "lab", "net", "bit",
	"buy", "get", "run", "win", "pay", "job", "car", "art", "law", "med",
	"bio", "eco", "fit", "fun", "hot", "new", "now", "one", "top", "all",
	"any", "try", "use", "yes", "big", "max", "zip", "pdf", "vpn", "ceo",
	"cto", "cfo", "seo", "crm", "erp", "dns", "ssl", "cdn", "usa", "nyc",
	"nft", "dao", "btc", "eth", "llm", "gpt", "box", "fix", "mix", "tax",
	"fax", "map", "gap", "tap", "zap", "pop", "hop", "tip", "rip", "dip",
	"vip", "sip", "gym", "spy", "sky", "fly", "dry", "cry", "fry", "why",
	"way", "day", "bay", "say", "hey", "key", "toy", "boy", "joy", "row",
	"low", "wow", "how", "owl", "ink", "ask", "ace", "ice", "dot", "red",
	"zen", "duo", "via", "era", "pod", "log", "cog", "fog", "jog", "hog",

	// Popular 4-letter words
	"code", "data", "tech", "shop", "mail", "news", "game", "play", "chat", "team",
	"work", "home", "food", "auto", "bank", "cash", "deal", "sale", "free", "fast",
	"easy", "cool", "best", "next", "open", "live", "link", "find", "make", "help",
	"hire", "task", "tool", "club", "zone", "city", "plus", "book", "film", "beta",
	"wiki", "blog", "apps", "labs", "byte", "node", "host", "sync", "push", "pull",
	"grid", "core", "base", "test", "demo", "info", "meta", "mint", "swap", "drop",
	"coin", "gold", "ruby", "jade", "onyx", "aqua", "neon", "flux", "apex", "peak",
	"edge", "gate", "door", "path", "road", "trek", "tour", "trip", "ride", "wave",
	"surf", "wind", "fire", "burn", "glow", "beam", "star", "moon", "mars", "nova",
	"ring", "loop", "grid", "mesh", "cube", "orb", "atom", "volt", "amp", "watt",
	"flux", "form", "true", "pure", "bold", "wise", "safe", "sure", "good", "kind",
	"hero", "epic", "sage", "guru", "boss", "king", "duke", "lord", "chef", "monk",

	// Popular 5-letter words
	"cloud", "video", "audio", "music", "money", "store", "trade", "smart", "quick", "elite",
	"alpha", "prime", "media", "world", "local", "green", "clean", "solar", "cyber", "pixel",
	"logic", "stack", "build", "scale", "learn", "teach", "coach", "guide", "happy", "fresh",
	"trend", "style", "focus", "boost", "spark", "power", "super", "ultra", "micro", "macro",
	"point", "space", "place", "match", "track", "watch", "start", "group", "tribe", "squad",
	"fleet", "force", "pulse", "blaze", "storm", "frost", "shine", "light", "night", "dream",
	"magic", "royal", "noble", "grand", "great", "swift", "agile", "rapid", "turbo", "hyper",
	"atlas", "nexus", "lotus", "delta", "sigma", "omega", "gamma", "theta", "kappa", "zephyr",
	"quest", "craft", "forge", "smith", "maker", "doers", "ninja", "pilot", "scout", "agent",
	"index", "vault", "cache", "relay", "proxy", "route", "queue", "block", "chain", "token",
	"brain", "nerve", "heart", "voice", "sense", "touch", "taste", "sight", "sound", "vibe",

	// Popular 6-letter words
	"market", "studio", "social", "global", "mobile", "design", "growth", "launch", "rocket", "engine",
	"search", "finder", "hunter", "master", "expert", "genius", "simple", "better", "secure", "health",
	"travel", "gaming", "crypto", "invest", "career", "talent", "remote", "office", "garden", "planet",
	"stream", "direct", "pocket", "summit", "bridge", "bright", "golden", "silver", "wonder", "motion",
	"action", "impact", "vision", "future", "trends", "breeze", "circle", "center", "corner", "square",
	"portal", "access", "unlock", "enable", "evolve", "thrive", "exceed", "ignite", "aspire", "adrift",
	"bounce", "spring", "autumn", "winter", "summer", "sunset", "aurora", "nebula", "cosmos", "galaxy",
	"matrix", "vector", "tensor", "binary", "neural", "atomic", "photon", "proton", "quartz", "chrome",
	"copper", "bronze", "cobalt", "carbon", "oxygen", "helium", "argon", "radium", "fusion", "fission",
	"primal", "origin", "source", "anchor", "harbor", "beacon", "shield", "armor", "castle", "temple",

	// ===== BY CATEGORY =====

	// Tech & Development (additional)
	"git", "sys", "devops", "saas", "paas", "iaas",
	// Business & Commerce (additional)
	"biz", "inc", "sell", "fund", "mart",
	// Services & Work
	"service", "project", "agency", "consult",
	// Geo & Misc
	"digital", "online", "virtual", "real",
}

// Generator generates domain names for checking.
type Generator struct {
	Chars     string
	StartFrom string
}

// NewGenerator creates a new Generator with the given character set.
func NewGenerator(chars, startFrom string) *Generator {
	return &Generator{
		Chars:     chars,
		StartFrom: strings.ToLower(startFrom),
	}
}

// GenerateRange generates domains for a range of lengths.
// Returns the domains list and a warning message if applicable.
func (g *Generator) GenerateRange(minLen, maxLen int, extension string) ([]string, string) {
	var allDomains []string
	seen := make(map[string]bool)
	var keywordsOnlyLengths []int

	for length := minLen; length <= maxLen; length++ {
		var domains []string
		if length <= MaxFullScanLength {
			// Full scan for short lengths
			domains = g.generateFull(length, extension, seen)
		} else {
			// Keywords only for longer lengths
			domains = g.generateKeywordsOnly(length, extension, seen)
			keywordsOnlyLengths = append(keywordsOnlyLengths, length)
		}
		allDomains = append(allDomains, domains...)
	}

	var warnings []string

	// Warning for keywords-only mode
	if len(keywordsOnlyLengths) > 0 {
		if len(keywordsOnlyLengths) == 1 {
			warnings = append(warnings, fmt.Sprintf("Length %d: keywords only (not all %d combinations)",
				keywordsOnlyLengths[0], intPow(len(g.Chars), keywordsOnlyLengths[0])))
		} else {
			warnings = append(warnings, fmt.Sprintf("Lengths %d-%d: keywords only",
				keywordsOnlyLengths[0], keywordsOnlyLengths[len(keywordsOnlyLengths)-1]))
		}
	}

	return allDomains, strings.Join(warnings, " | ")
}

// isAllowedKeyword checks if keyword uses only allowed characters.
func (g *Generator) isAllowedKeyword(kw string) bool {
	for _, c := range kw {
		if !strings.ContainsRune(g.Chars, c) {
			return false
		}
	}
	return true
}

// addKeyword adds a keyword as domain if it matches length and uses allowed chars.
func (g *Generator) addKeyword(kw string, length int, extension string, seen map[string]bool, domains *[]string) {
	if len(kw) != length || !IsValidName(kw) || !g.isAllowedKeyword(kw) {
		return
	}
	// Skip if before startFrom
	if g.StartFrom != "" && len(g.StartFrom) == length && kw < g.StartFrom {
		return
	}
	domain := kw + "." + extension
	if !seen[domain] {
		*domains = append(*domains, domain)
		seen[domain] = true
	}
}

// generateFull generates all domain combinations for a given length.
func (g *Generator) generateFull(length int, extension string, seen map[string]bool) []string {
	if length == 0 {
		return []string{}
	}

	total := intPow(len(g.Chars), length)
	domains := make([]string, 0, total)

	// Personal priority keywords first
	for _, kw := range PriorityKeywords {
		g.addKeyword(kw, length, extension, seen, &domains)
	}

	// Popular keywords second
	for _, kw := range PopularKeywords {
		g.addKeyword(kw, length, extension, seen, &domains)
	}

	// Generate all combinations
	indices := make([]int, length)

	// If startFrom is set and matches this length, start from that position
	if g.StartFrom != "" && len(g.StartFrom) <= length {
		// Pad startFrom to match length if needed (e.g., "c" -> "caa" for length 3)
		padded := g.StartFrom
		for len(padded) < length {
			padded += string(g.Chars[0])
		}
		// Convert startFrom to indices
		for i, c := range padded {
			idx := strings.IndexRune(g.Chars, c)
			if idx >= 0 {
				indices[i] = idx
			}
		}
	}

	for {
		var sb strings.Builder
		for _, idx := range indices {
			sb.WriteByte(g.Chars[idx])
		}
		name := sb.String()

		// Only add if valid domain name (no leading/trailing hyphens)
		if IsValidName(name) {
			domain := name + "." + extension
			if !seen[domain] {
				domains = append(domains, domain)
				seen[domain] = true
			}
		}

		pos := length - 1
		for pos >= 0 {
			indices[pos]++
			if indices[pos] < len(g.Chars) {
				break
			}
			indices[pos] = 0
			pos--
		}
		if pos < 0 {
			break
		}
	}

	return domains
}

// generateKeywordsOnly generates domains only from priority and popular keywords.
func (g *Generator) generateKeywordsOnly(length int, extension string, seen map[string]bool) []string {
	domains := make([]string, 0)

	// Personal priority keywords first
	for _, kw := range PriorityKeywords {
		g.addKeyword(kw, length, extension, seen, &domains)
	}

	// Popular keywords
	for _, kw := range PopularKeywords {
		g.addKeyword(kw, length, extension, seen, &domains)
	}

	return domains
}

// intPow calculates integer power.
func intPow(base, exp int) int {
	result := 1
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}
