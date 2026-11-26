# domail-cli: Developer & AI Agent Guidelines

`domail-cli` is a cross-platform command-line tool and stdio Model Context Protocol (MCP) server written in Go (`domail.io/cli`) for interacting with DoMail instances (public cloud tenants and self-hosted/private deployments).

---

## 1. Clean-Room Architecture Mandate

All development on `domail-cli` operates under **strict clean-room isolation**:
- **External Client Perspective**: Never depend on or inspect internal backend repositories (Java/Spring Boot `domail_srv`, internal databases, or message queues).
- **Contract Sources**:
  - API schemas: `spec/management.yaml` (Management API) and `spec/ingestion.yaml` (Ingestion API). Run `go run ./scripts/sync_specs.go` to re-sync.
  - Domain guide: [`CLIENT_DOMAIN.md`](./CLIENT_DOMAIN.md) for entity lifecycles, tracking mechanics, and business rules.
- **Black-Box Testing**: Mock API interactions via `httptest.Server` or unit tests against the client layer.

---

## 2. Repository Structure

```
domail-cli/
├── cmd/domail/          # Main CLI application entrypoint
├── internal/
│   ├── auth/            # Credential storage (OS Keyring + hardened file fallback)
│   ├── client/          # HTTP API client SDK (management & ingestion)
│   ├── cmd/             # Cobra command definitions (noun + verb hierarchy)
│   └── mcp/             # Stdio MCP server (JSON-RPC 2.0 tools for AI)
├── scripts/             # Utility scripts (sync_specs.go, etc.)
├── spec/                # Versioned OpenAPI specifications and sync docs
├── CLIENT_DOMAIN.md     # Authoritative domain concepts and business workflows
└── README.md            # User-facing installation and usage guide
```

---

## 3. Build & Test Conventions

- **Language & Runtime**: Pure Go 1.21+ (`CGO_ENABLED=0`), cross-platform (Windows, Linux, macOS).
- **Core Commands**:
  ```bash
  # Build
  go build -o domail.exe ./cmd/domail

  # Test
  go test ./...

  # Format & Lint
  gofmt -s -w .
  go vet ./...
  ```

---

## 4. Engineering Standards

### 4.1 Command Architecture (Noun + Verb)
Commands MUST strictly follow the `domail <noun> <verb> [flags] [args]` pattern:
- `domail comm list`, `domail comm get <id>`, `domail comm tracklinks <id>`
- `domail scenario list`, `domail scenario get <id>`, `domail scenario constants set <id>`
- `domail script list`, `domail script get <id>`, `domail script update <id>`
- `domail profile list`, `domail profile switch <name>`, `domail profile add <name>`
- Top-level operational verbs: `domail status`, `domail login`, `domail logout`, `domail mcp`.

### 4.2 Input & Output Ergonomics
- **Dual Output**: Default to clean, human-readable ASCII tables (`--format table`). Support `--format json` for automation and scripts across all query commands.
- **Payload Ergonomics**: When sending content or updating scripts/templates, support both inline flags (`--html "..."`) and file flags (`--html-file ./body.html`). Support standard input piping (`-`).

### 4.3 Security & Zero Plaintext Secrets
- **Credential Resolution**: 1) CLI flags (tokens), 2) Environment variables (`DOMAIL_TOKEN`), 3) Native OS Keyring / file session (`domail login`).
- **Never Log Secrets**: Passwords or bearer tokens must never be written to stdout, stderr, or committed config files.
- **Session Tiering**: Store session tokens in the native OS Keyring (Windows Credential Manager / macOS Keychain / Secret Service), falling back to user-scoped files with strict permissions (`0700` dir / `0600` file).

### 4.4 Stdio MCP Protocol Hygiene
The `domail mcp` command runs an MCP server over stdio for AI assistants:
- **`os.Stdout` Invariant**: `os.Stdout` is strictly reserved for valid JSON-RPC 2.0 frames. Never write log statements, debugging prints, or banner messages to `os.Stdout`.
- **Diagnostics to `os.Stderr`**: All operational logs, diagnostics, and error reporting MUST route to `os.Stderr`.
- **Zero-Secret AI Integration**: MCP tools inherit authenticated sessions from the OS Keyring without requiring plaintext tokens in AI tool configurations.

### 4.5 Observability-First Mandate: Read Before Write (Inspect Before Mutate)
When tasked with implementing entity lifecycle management, authoring, or dispatch workflows (e.g., creating/updating templates, modifying scenarios, editing scripts, or sending communications), AI agents MUST implement the **Read / Inspection APIs first** (`get`, `list`, `state`, `logs`) before implementing the **Modification / Mutation APIs** (`create`, `update`, `delete`, `send`).
- **Verification Feedback Loop**: Implementing read capabilities upfront ensures the agent and user have first-class CLI commands (`domail <noun> list`, `domail <noun> get <id>`) to immediately inspect server state and verify the outcomes of subsequent mutation commands.
- **Contract & Shape Discovery**: Querying live read endpoints reveals production entity structures, required fields, and server-side validation nuances before attempting changes.
- **Elimination of Scratch Scripts**: Without first-class read commands, agents fall into the anti-pattern of creating throwaway scratch scripts (`scratch_*.go`) in the repository root to inspect server state. Implementing read commands first eliminates the need for temporary scripts entirely.

