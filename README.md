# domail-cli

[![CI](https://github.com/domail-io/domail-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/domail-io/domail-cli/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/domail-io/domail-cli.svg)](https://pkg.go.dev/github.com/domail-io/domail-cli)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

Lightweight cross-platform command-line interface and Model Context Protocol (MCP) server for [Domail](https://domail.io) Cloud and On-Premise instances.

---

## Features

- **Health & Liveness**: Check connectivity, version, and tenant API health (`domail status`).
- **Secure Authentication & Keyring Sessions**:
  - Two-tier session persistence: Native OS Keyring (Windows Credential Manager, macOS Keychain, Linux Secret Service) with hardened file fallback (`0600`/`0700`).
  - Pre-flight JWT expiration inspection and concurrency-safe token refresh.
  - Zero-secret operations: CLI and MCP tools automatically reuse cached sessions without repeating credentials.
  - Interactive masked TTY prompts (`term.ReadPassword`), `--password-stdin` for pipelines, or environment variable fallbacks.
  - Inspect active session status (`domail auth status`) and revoke credentials (`domail logout`).
- **Communications**:
  - Filter and list email requests by date range, recipient, and scenario (`domail comm list`).
  - View full communication details and delivery states (`domail comm get <id>`).
  - Inspect tracked links, click counts, and human open flags (`domail comm tracklinks <id>`).
- **Dashboard & Analytics**:
  - Query human-opened track links time-series data (`domail dashboard chart`).
  - Force recalculate dashboard aggregation tables for a date range (`domail dashboard update`).
- **Blacklist & Suppressions**:
  - Incremental unsubscription polling with timestamp cursors (`domail blacklist list --since <date>`).
  - Fast recipient block checks (`domail blacklist check <email>`).
- **Model Context Protocol (MCP)**:
  - Built-in stdio MCP server for AI coding assistants (`domail mcp`).
  - Zero plaintext secrets: MCP loads authenticated sessions directly from the OS Keyring.
  - Strict stdio hygiene: all operational logs are routed to `stderr`, reserving `stdout` exclusively for JSON-RPC 2.0 frames.
  - One-click automatic configuration into Claude Desktop and Antigravity (`domail setup-mcp`).
- **Format Agnostic**: All query commands support `--format table` (human-readable) and `--format json` (script and automation friendly).

---

## Installation

> **Prerequisite**: `domail-cli` is a client CLI and MCP server (installed as the `domail` binary) — it does **not** run a standalone Domail server. To use it, you need an active **Domail Cloud** tenant or **Domail On-Premise VM** instance ([domail.io](https://domail.io)).

### Via Go Install (Go 1.21+)
```bash
go install github.com/domail-io/domail-cli/cmd/domail@latest
```

### Via Package Managers

#### macOS & Linux (Homebrew)
```bash
brew install domail-io/tap/domail
```

#### Windows (Scoop)
```powershell
scoop bucket add domail-io https://github.com/domail-io/scoop-bucket
scoop install domail
```

### One-Line Install Script

#### Linux & macOS (curl)
```bash
curl -fsSL https://raw.githubusercontent.com/domail-io/domail-cli/main/install.sh | sh
```

#### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/domail-io/domail-cli/main/install.ps1 | iex
```

### Build from Source
```bash
git clone https://github.com/domail-io/domail-cli.git
cd domail-cli
go build -o domail ./cmd/domail
```

---

## Configuration & Authentication

`domail-cli` implements a **4-tier credential discovery hierarchy**:
1. Explicit CLI Flags (`--token`)
2. Environment Variables (`DOMAIL_TOKEN`, `DOMAIL_WS_USERNAME`, `DOMAIL_WS_PASSWORD`)
3. Native OS Keyring / Hardened File Session (`domail login`)
4. Fail-fast error with guidance to run `domail login`

### 1. Interactive Login
Authenticate securely with an interactive masked password prompt:
```bash
domail login --url https://<tenant>.cloud.domail.io --username admin
```

For CI/CD and automated pipelines, pass passwords securely via standard input:
```bash
echo "$DOMAIL_PASSWORD" | domail login --url https://<tenant>.cloud.domail.io --username admin --password-stdin
```

You can also cache Ingestion REST credentials (`ws`) simultaneously:
```bash
domail login --url https://<tenant>.cloud.domail.io --username admin --ws-user ws
```

### 2. Inspect or Discard Session
```bash
# Inspect current identity, endpoint, storage tier, and token expiration countdown
domail auth status

# Discard session from OS Keyring and file storage
domail logout
```

### Flags & Environment Variables

| Flag | Environment Variable | Default | Description |
|------|----------------------|---------|-------------|
| `--url`, `-u` | `DOMAIL_URL` | *(required)* | Domail base URL (e.g. `https://<tenant>.cloud.domail.io`) |
| `--token`, `-t` | `DOMAIL_TOKEN` | - | JWT bearer token |
| `--username` | `DOMAIL_USERNAME` | - | Username for login / session lookup |
| `--password` *(Deprecated)* | `DOMAIL_PASSWORD` | - | Insecure: exposed in `ps`. Use `domail login` or `DOMAIL_PASSWORD`. |
| `--ws-username` | `DOMAIL_WS_USERNAME` | - | Ingestion REST HTTP Basic Auth username |
| `--ws-password` *(Deprecated)* | `DOMAIL_WS_PASSWORD` | - | Insecure: exposed in `ps`. Cache via `domail login` or use `DOMAIL_WS_PASSWORD`. |
| `--format`, `-f` | - | `table` | Output format: `table` or `json` |

---

## Usage Examples

### 1. Check API Status & Version
```bash
domail status
domail version
```

### 2. Send Email (Ingestion REST API)
```bash
# Send email referencing a local HTML template/body file
domail email send \
  --to recipient@example.com \
  --subject "Important Notice" \
  --scenario Default_REST \
  --html-file ./newsletter.html

# Send email with inline content and tags in JSON format
domail email send \
  --to recipient@example.com \
  --subject "Hello" \
  --scenario Default_REST \
  --html "<h1>Hello World</h1>" \
  --tags "promo,urgent" \
  --format json

# Check communication processing and delivery state
domail email state 12345
```

### 3. Query Communications
```bash
# List communications from a specific date range
domail comm list --from 2026-09-08 --to 2026-09-09

# Filter by scenario or recipient
domail comm list --scenario Default_REST --limit 10

# Filter only communications with confirmed human link clicks
domail comm list --scenario Default_REST --delivery-state SEEN --from 2026-09-08

# Filter by tags
domail comm list --tags "survey,turn-042"

# Inspect communication detail
domail comm get 12345

# View execution logs and error messages
domail comm logs 12345

# View or export original request payload source
domail comm original 12345 --out ./original.json

# View track links and human open status
domail comm tracklinks 12345
```

### 4. Query Dashboard Analytics
```bash
# Get chart of track-links opened by humans
domail dashboard chart --period THIS_DAY

# Trigger backend aggregation recalculation
domail dashboard update --from 2026-09-08 --to 2026-09-09
```

### 5. Scenarios & Constants Configuration
```bash
# List scenarios
domail scenario list

# Filter scenarios by category or name
domail scenario list --category Testing --limit 20

# Get scenario details
domail scenario get 101

# Create a scenario with initial sender constants
domail scenario create \
  --scenario InvoiceProcessing \
  --category Invoices \
  --script-id 201 \
  --from "billing@example.com" \
  --from-name "Billing Dept" \
  --return-path "noreply@example.com"

# View configured constants for a scenario
domail scenario constants get 101

# Set or update scenario constants
domail scenario constants set 101 -c "from.name=New Name" -c "smtp.server.id=DEFAULT"

# List all available system scenario constant definitions and defaults
domail scenario constants list-definitions
```

### 6. Scripts Configuration
```bash
# List scripts
domail script list

# Get script details and print script source code
domail script get 201

# Export script source code directly to a local file
domail script get 201 --out ./processor.js

# Create script pointing to a local file
domail script create \
  --name EmailProcessor \
  --description "Custom email transformation script" \
  --file ./processor.js

# Update an existing script from a local file
domail script update 201 --file ./processor.js
```

### 7. Blacklist & Suppression Governance
```bash
# List all blocked/unsubscribed addresses with pagination
domail blacklist list --limit 20

# Incremental synchronization: query suppressions inserted since a specific timestamp
domail blacklist list --since 2026-10-12 --scenario-id 124

# Fast check whether an email address is currently blocked
domail blacklist check citizen@example.com
```

### 8. AI Model Context Protocol (MCP) Server
Built-in Model Context Protocol server exposing Domail operations directly to AI tools (Claude Desktop, Antigravity, Cursor).

- **Zero Plaintext Secrets**: The MCP server automatically loads sessions from the OS Keyring. No plaintext passwords or tokens need to be saved in AI config files.
- **Strict Stdio Hygiene**: All diagnostics and logs (`log`, `slog`) are routed exclusively to `stderr`, keeping `stdout` reserved for valid JSON-RPC 2.0 frames.

```bash
# Start MCP server over stdio
domail mcp

# Automatically register into Claude Desktop / Antigravity
domail setup-mcp
```

#### Manual Claude Desktop / Antigravity MCP Configuration
```json
{
  "mcpServers": {
    "domail": {
      "command": "domail",
      "args": ["mcp"]
    }
  }
}
```

---

## License

This project is licensed under the [MIT License](LICENSE).
