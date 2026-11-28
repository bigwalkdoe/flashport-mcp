# Codebase notes (FlashPort MCP)

> Generated as a repo/indexing summary (no secrets). May drift as code changes.

## Snapshot
- Path: repo root (git)
- Remote: `git@github.com:bigwalkdoe/flashport-mcp.git`
- Branch: `main` (tracks `origin/main`)
- Recent commits (context): `fac0f76` docs template README, `b8e8608` module path fix, `69d4bf7` .gitignore + removed binary, `64b8215` initial MVP
- Primary contributor (so far): `bigwalkdoe`

## Stack
- Go `1.23.1`, module `github.com/bigwalkdoe/flashport-mcp`
- Main dependency: `tailscale.com v1.78.1` (p2p via tsnet). Large indirect dependency tree from tsnet.
- No JS/TS runtime required for the core server; `npm/` provides a launcher/wrapper package (`flashport-mcp@0.1.0`).

## Commands
- Build: `go build ./cmd/flashport-mcp`
- Test: `go test ./...` (no `*_test.go` files in repo currently)
- Install (Go): `go install github.com/bigwalkdoe/flashport-mcp/cmd/flashport-mcp@latest`
- Run (npx): `npx -y flashport-mcp` (honors `FLASHPORT_MCP_BIN` if set)

## Layout (key paths)
- `cmd/flashport-mcp/main.go` — stdio JSON-RPC 2.0 server (`initialize`, `notifications/initialized`, `tools/list`, `tools/call`)
- `internal/mcp/tools.go`, `internal/mcp/handlers.go` — tool schemas and handlers
- `internal/tunnel/manager.go` — tunnel lifecycle, TTL, in-memory registry
- `internal/tunnel/public_tunnel.go` — public mode via `cloudflared` subprocess + local inspector listener
- `internal/tunnel/p2p_tailscale.go` — p2p mode via `tsnet` (ephemeral node)
- `internal/proxy/inspector.go`, `redactor.go`, `replayer.go` — capture, redact, replay
- `npm/` — npm wrapper (`bin/flashport-mcp.js`, `package.json`)
- `.goreleaser.yaml` — release builds (linux/darwin/windows, amd64/arm64, CGO disabled)

## MCP tools (current)
- `expose_local_port` (port required; mode `public|p2p`, ttl_minutes 1–60 default 15, optional max_requests)
- `inspect_traffic` (tunnel_id, limit default 5 max 50, status_filter all|errors_only)
- `replay_request` (tunnel_id, request_id, optional override_body)
- `list_tunnels`, `kill_tunnel` (tunnel_id or `all`)

## Behavior notes
- Public: starts local HTTP listener serving inspector, runs `cloudflared tunnel --url http://<local>`, parses `https://*.trycloudflare.com` from output. Requires `cloudflared` on PATH.
- P2P: requires `TS_AUTHKEY` or `FLASHPORT_TS_KEY`; ephemeral tsnet node, serves inspector on TCP `:443` via tsnet listener.
- Proxy: forwards to `http://127.0.0.1:<targetPort>`. Redacts sensitive headers in inspect output. Request/response bodies capped (256KB) with truncation marker; ring buffer of 50 per tunnel. Replay uses stored raw request data (+ optional override body).
- TTL enforced via context timeouts; manager cleans up on expiry/cancel.

## Gaps / gotchas
- No automated tests checked in (`go test ./...` currently has nothing to run).
- No CI workflows under `.github/` (none present).
- Public tunnel URL discovery depends on `cloudflared` output format.
- `max_requests` is carried in tunnel options/state in parts of code; verify enforcement behavior if relied upon.

## Operational reminders
- Do not commit build binaries; `.gitignore` excludes common artifacts.
- Module path is `github.com/bigwalkdoe/flashport-mcp` (keep imports/docs consistent).
