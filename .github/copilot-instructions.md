# Copilot instructions for BrowserStack repository

Purpose: give AI coding agents the minimum, high-value context to be productive editing and extending this small Go codebase.

## Quick summary (what this program does)
- This repository runs a tiny Go HTTP server (entry: `Parser.Go`) that serves `index.html` and a WebSocket endpoint at `/log`.
- Runtime behavior: a `LogWatcher` watches a log file (default `test.log`), tails the last N lines on connect (N=10), and broadcasts appended lines to all connected websocket clients.

## Key files
- `Parser.Go` — main program and the single important source file. Inspect for concurrency, file I/O, and WebSocket handling.
- `go.mod` — module name and Go version (declares `go 1.25.4`) and external deps. Primary runtime dependency in code: `github.com/gorilla/websocket`.

## Big-picture architecture and important design choices
- Single-process HTTP/WebSocket server. The main components live in `Parser.Go`:
  - `LogWatcher` struct: holds `filePath`, `clients map[*websocket.Conn]bool`, a `sync.Mutex`, and `lastSize` file offset.
  - `WatchFile()` runs as a background goroutine and polls the filesystem once per second. When file size grows it reads new lines and calls `Broadcast()`.
  - `tailNLines()` reads from the file end in blocks to efficiently return the last N lines.
  - WebSocket endpoint (`/log`) upgrades HTTP connections and registers clients. On connect `SendLastLines(conn, 10)` is called.

Why it matters to agents:
- Concurrency model: a mutex protects the `clients` map; `WatchFile` runs in a goroutine and calls `Broadcast()` which assumes the mutex is held when iterating clients.
- File-reading strategy: `tailNLines` seeks from the end; `readNewLines` uses `file.Seek(offset, 0)` — editing these requires care about offsets and file races.
- Security: `websocket.Upgrader.CheckOrigin` returns `true` (allow-all); this is convenient for local development but insecure for production — mention this when adding public-facing features.

## Developer workflows (how to run & test locally)
- Build or run directly:
  - Run (single file): `go run Parser.Go`
  - Or build: `go build -o watcher .` then `./watcher`
- Default server: listens on `:8080`. The websocket endpoint is `ws://localhost:8080/log` and the page is served from `/` (expects `index.html` in repo root).
- The code expects a log file named `test.log` by default; create or tail this file to see behavior.
- Testing with a client:
  - Browser: open `http://localhost:8080/` (if `index.html` exists) or use a minimal page that connects to `/log`.
  - CLI: use `wscat -c ws://localhost:8080/log` (install with `npm i -g wscat`) to observe messages.

## Project-specific conventions & patterns
- clients map: uses `map[*websocket.Conn]bool` as a set. When adding/removing clients always lock `lw.mu`.
- Broadcast semantics: messages are sent as `websocket.TextMessage` byte slices; do not assume JSON unless the client expects it.
- Minimal error handling: failures usually cause a no-op or a connection close; when editing, prefer returning clear HTTP/WebSocket errors for maintainability.
- File name: source file `Parser.Go` is the primary entrypoint — keep changes consolidated here unless adding packages.

## Integration points & external dependencies
- Runtime integration: `github.com/gorilla/websocket` (WebSocket handling). Other dependencies found in `go.mod` are indirect and not actively used by `Parser.Go`.
- External IO: reads `test.log` directly from filesystem; no buffering service or external queue is involved.

## Safety notes / gotchas for automation
- Do not remove the mutex (`lw.mu`) around client map access — concurrency bugs appear when broadcasting while clients connect/disconnect.
- `CheckOrigin: func(...) bool { return true }` is present. If you open the server to external networks, update `CheckOrigin` to validate origins.
- `tailNLines` reads file blocks from the end — assume large files; naive changes may become O(file) and block the goroutine.

## Suggested small-first tasks for agents
1. Add a README.md with run instructions and example `index.html` (if missing). Reference: `Parser.Go` uses `index.html`.
2. Add a CLI/env option to set log file path and port instead of hard-coded `test.log` and `:8080`.
3. Add unit tests around `tailNLines` and `readNewLines` (create temp files and assert returned lines).

## When editing code, run these checks locally
- `gofmt -w .` — preserve formatting.
- `go vet ./...` — quick static checks.
- `go mod tidy` — clean unused imports in `go.mod`.
- `go run Parser.Go` or `go build` then run and verify websocket behavior with `wscat`.

---
If anything above is unclear, or you want the instructions to target a narrower role (test-writer, refactorer, feature implementer), tell me which focus and I will iterate. I added this file in the repository root under `.github/`.
