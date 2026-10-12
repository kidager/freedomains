# Free Domains

A fast CLI tool to check domain name availability using RDAP, WHOIS, and DNS protocols.

## Features

- **Multi-protocol support**: RDAP (preferred), WHOIS, and DNS fallback
- **Bulk checking**: Scan all domains of a given length for any TLD
- **Pattern matching**: Check domains matching wildcard patterns (`*ai.com`, `tech*.io`)
- **Wordlist mode**: Check domains from a file with optional prefix/suffix
- **Parallel TLD checking**: Check same name across multiple TLDs (`example.{com,net,org}`)
- **Domain suggestions**: Get available alternative TLDs when a domain is taken
- **Expiring soon alerts**: Flag domains expiring within N days
- **Historical WHOIS**: View domain ownership history (requires free Whoxy API key)
- **Smart caching**: Results cached for 1 hour to avoid rate limiting
- **Rate limit handling**: Automatic retry with exponential backoff, interactive prompts
- **WHOIS details**: View registrar, expiration dates, and name servers
- **JSON output**: Machine-readable output for scripting
- **Beautiful TUI**: Interactive progress display with real-time results
- **Reserved domain detection**: Identifies registry-reserved domains

## Installation

### Homebrew (macOS/Linux)

```bash
brew install --cask kidager/tap/freedomains
```

### Go Install

```bash
go install github.com/kidager/freedomains@latest
```

### Docker

```bash
docker run --rm ghcr.io/kidager/freedomains example.com
```

### Download Binary

Download the latest release from [GitHub Releases](https://github.com/kidager/freedomains/releases).

## Usage

### Check a Single Domain

```bash
freedomains example.com
```

Output:
```
✓ example.com is TAKEN (expires: 2025-08-13)
```

### Check Multiple Domains

```bash
freedomains google.com github.com example.net
```

### Check Same Name Across Multiple TLDs

```bash
freedomains example.{com,net,org,io}
```

This expands to check `example.com`, `example.net`, `example.org`, and `example.io`.

### Bulk Check (All Domains of a Length)

Check all 2-character `.tn` domains:
```bash
freedomains tn 2
```

Check 2 to 4 character domains:
```bash
freedomains tn 2-4
```

### Options

```bash
# Show detailed WHOIS information
freedomains --whois github.com

# Output as JSON (for scripting)
freedomains --json example.com

# Disable cache
freedomains --no-cache example.com

# Exclude numbers from bulk search
freedomains --no-numbers tn 3

# Exclude hyphens from bulk search
freedomains --no-dash com 4

# Start bulk search from a specific string
freedomains --start-from=m tn 2

# Suggest alternative TLDs when domain is taken
freedomains --suggest myapp.com

# Flag domains expiring within 90 days
freedomains --expiring=90 google.com github.com

# Show historical WHOIS data (requires WHOXY_API_KEY)
freedomains --history example.com

# Show registration prices (NameSilo API → Cloudflare at-cost → fallback)
freedomains --price example.com example.io

# Show prices in EUR instead of USD
freedomains --price --currency=EUR example.com

# Disable automatic rate limit retry (skip TLDs after failures)
freedomains --no-retry tn 2
```

### Pattern Matching

Check domains matching wildcard patterns:

```bash
# Check all 3-letter domains ending with "ai"
freedomains -p "*ai" com

# Check domains starting with "tech"
freedomains -p "tech*" io

# Check domains with single character wildcard
freedomains -p "?est" com    # best.com, test.com, etc.
```

### Wordlist Mode

Check domains from a file:

```bash
# Words in file, append .com extension
freedomains --wordlist words.txt com

# Full domains in file (no extension needed)
freedomains --wordlist domains.txt

# Add prefix and/or suffix to words
freedomains --wordlist words.txt --prefix=my --suffix=app com
# Generates: mywordapp.com for each word
```

Example wordlist file:
```
# Comments are ignored
cloud
api
data
```

### Rate Limit Handling

When checking many domains, servers may rate limit requests. The tool handles this automatically:

1. **Automatic retry**: Failed requests retry with exponential backoff (2s, 4s, 8s, up to 60s)
2. **Interactive prompts**: After 5 consecutive failures, you're asked:
   - `[W]ait` - Wait 60 seconds and retry
   - `[S]kip` - Skip this TLD, continue with others
   - `[C]ancel` - Stop all checking
3. **Non-interactive mode**: With `--no-retry`, TLDs are automatically skipped after failures

```bash
# Enable non-interactive mode (useful for scripts)
freedomains --no-retry tn 2-4
```

### JSON Output Example

```bash
freedomains --json google.com
```

```json
[
  {
    "domain": "google.com",
    "available": false,
    "expires_at": "2028-09-14",
    "registrar": "MarkMonitor Inc."
  }
]
```

### WHOIS Details Example

```bash
freedomains --whois google.com
```

```
Domain Status

DOMAIN      STATUS     EXPIRES     REGISTRAR
───────────────────────────────────────────────────
google.com  TAKEN      2028-09-14  MarkMonitor Inc.

╭───────────────────────────╮
│ WHOIS Details: GOOGLE.COM │
╰───────────────────────────╯

  Registrar: MarkMonitor Inc.
  Status: clientDeleteProhibited, clientTransferProhibited...
  Created: 1997-09-15
  Updated: 2019-09-09
  Expires: 2028-09-14
  Name Servers: ns1.google.com, ns2.google.com, ns3.google.com, ns4.google.com
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `FREEDOMAINS_WORKERS` | `5` | Number of concurrent workers for bulk checks |
| `FREEDOMAINS_TIMEOUT` | `10s` | Timeout for RDAP/WHOIS queries |
| `FREEDOMAINS_CACHE_TTL` | `1h` | Cache time-to-live |
| `FREEDOMAINS_CACHE_FILE` | `.freedomains-cache.json` | Cache file name |
| `WHOXY_API_KEY` | - | API key for historical WHOIS (free at [whoxy.com](https://www.whoxy.com/)) |
| `NAMESILO_API_KEY` | - | API key for NameSilo pricing (optional, falls back to Cloudflare at-cost prices) |
| `FREEDOMAINS_CURRENCY` | `USD` | Currency for price display (`USD` or `EUR`) |

## Supported TLDs

### RDAP (Fast, Preferred)
`.com`, `.net`, `.org`, `.dev`, `.app`, `.xyz`, `.cc`, `.tv`, `.name`, `.biz`, `.uk`, `.de`, `.fr`, `.nl`, `.ch`, `.au`, `.ca`, `.br`

### WHOIS
`.io`, `.ai`, `.gg`, `.to`, `.be`, `.at`, `.jp`, `.in`, `.info`, `.me`, `.co`, `.eu`, `.tn`, `.ma`, `.dz`, `.ly`, `.eg`, `.za`, `.ke`, `.ng`, `.gh`, `.mu`, `.es`, `.it`, `.pt`, `.pl`, `.cz`, `.ru`, `.ua`, `.tr`, `.mx`, `.ar`, `.cl`, `.pe`, `.ve`, `.kr`, `.cn`, `.tw`, `.hk`, `.sg`, `.my`, `.th`, `.id`, `.ph`, `.vn`, `.nz`, `.ae`, `.sa`, `.il`, `.se`, `.no`, `.dk`, `.fi`, `.ie`, `.is`

### DNS Fallback
Any TLD not in the above lists falls back to DNS-based checking.

## Development

### Prerequisites

- Docker and Docker Compose
- [just](https://github.com/casey/just) command runner
- [pre-commit](https://pre-commit.com/) (optional)

### Setup

```bash
# Clone the repository
git clone https://github.com/kidager/freedomains.git
cd freedomains

# Install pre-commit hooks
just pre-commit-install

# Build
just build-host

# Run tests
just test

# Run linter
just lint
```

### Available Commands

```bash
just                    # Show all commands
just build              # Build in container
just build-host         # Build on host machine
just test               # Run tests
just lint               # Run linter
just vuln               # Run security vulnerability check
just pre-commit         # Run all pre-commit checks
just go <args>          # Run any go command in container
just run <args>         # Run any command in container
```

### VS Code Dev Container

This project supports VS Code Remote Containers. Open the project in VS Code and click "Reopen in Container" when prompted.

## How It Works

1. **Protocol Selection**: For each TLD, the tool selects the best available protocol:
   - RDAP (Registration Data Access Protocol) - modern, JSON-based
   - WHOIS - traditional text-based protocol
   - DNS - fallback for unsupported TLDs

2. **Availability Detection**:
   - RDAP: HTTP 404 = available
   - WHOIS: Pattern matching for "not found", "no match", etc.
   - DNS: No A/AAAA records = potentially available

3. **DNS Verification**: When RDAP/WHOIS indicates availability, a DNS check confirms the domain has no records (catches reserved domains).

4. **Caching**: Results are cached locally to avoid rate limiting and speed up repeated queries.

## License

MIT License - see [LICENSE](LICENSE) for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
