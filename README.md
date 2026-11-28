# FlashPort MCP

Ephemeral, AI-agent-friendly tunnels for local dev — expose a localhost port, inspect traffic, replay webhooks, then auto-destroy. Built for Cursor, Claude Desktop, Claude Code, Windsurf, and any MCP client.

## Why FlashPort?

- **Stay in your IDE**: no separate `ngrok` terminal juggling.
- **Ephemeral by default**: tunnels auto-kill after a TTL (default 15 min, max 60).
- **Inspect + replay**: see captured requests/responses and replay them to your local app.
- **Two modes**: public webhook URLs (`public`) or zero-trust tailnet sharing (`p2p` via Tailscale/tsnet).

## Install

### npx (recommended)
```bash
npx -y flashport-mcp

Homebrew (once tap is published)

brew install flashport-mcp/tap/flashport-mcp

Go install

go install github.com/bigwalkdoe/flashport-mcp/cmd/flashport-mcp@latest

MCP client config
Claude Desktop / Cursor (.cursor/mcp.json or claude_desktop_config.json):
{
  "mcpServers": {
    "flashport": {
      "command": "npx",
      "args": ["-y", "flashport-mcp"],
      "env": {
        "TS_AUTHKEY": "tskey-auth-optional-for-p2p-mode"
      }
    }
  }
}

## Tools (MCP)
- `expose_local_port` — open a tunnel to `127.0.0.1:<port>`
  - args: `port` (int, required), `mode` (`"public"`|`"p2p"`, default `"public"`), `ttl_minutes` (1–60, default 15), `max_requests` (int, optional)
- `inspect_traffic` — list recent captured requests
  - args: `tunnel_id` (required), `limit` (1–50, default 5), `status_filter` (`"all"`|`"errors_only"`, default `"all"`)
- `replay_request` — replay a captured request to your local app
  - args: `tunnel_id`, `request_id`, `override_body` (optional string)
- `list_tunnels` — list active tunnels (no args)
- `kill_tunnel` — stop a tunnel
  - args: `tunnel_id` (or `"all"`)

### Example tool calls (conceptual)
```json
{ "name": "expose_local_port", "arguments": { "port": 3000, "mode": "public", "ttl_minutes": 15 } }
```
```json
{ "name": "inspect_traffic", "arguments": { "tunnel_id": "fp_ab12cd34ef56", "limit": 10 } }
```

## Modes
### Public (webhooks)
- Starts a local HTTP listener for inspection, then runs `cloudflared tunnel --url http://127.0.0.1:<that-port>` and parses a `trycloudflare.com` URL from output.
- **Requires** `cloudflared` installed and on `PATH`.
- Traffic flow: Internet → Cloudflare quick tunnel → FlashPort inspector → `http://127.0.0.1:<your-port>`.

### P2P (zero-trust)
- Uses Tailscale `tsnet` (ephemeral node). Set `TS_AUTHKEY` or `FLASHPORT_TS_KEY`.
- Node is removed when the tunnel stops/expires.

Security notes
• FlashPort only forwards to 127.0.0.1 / ::1 targets (by design in this implementation).
• Sensitive headers are redacted in inspect_traffic output (Authorization, Cookie, Set-Cookie, X-Api-Key, Proxy-Authorization).
• Captured bodies are capped (256 KB) and stored in a small ring buffer (50 per tunnel).

Development
go build ./cmd/flashport-mcp

License
MIT (see LICENSE if added).

---

## Troubleshooting
- **Public mode: “failed to start cloudflared…”** — install Cloudflare Tunnel (`cloudflared`) and ensure it’s on `PATH`. Quick tunnels must be allowed in your environment/network.
- **Public mode: timeout waiting for URL** — `cloudflared` output format can change; check logs manually by running `cloudflared tunnel --url http://127.0.0.1:3000` and verify a `trycloudflare.com` URL appears.
- **P2P mode: missing auth key** — set `TS_AUTHKEY` (or `FLASHPORT_TS_KEY`) in the MCP server `env` config.
- **No traffic captured** — confirm your app listens on `127.0.0.1` (or localhost) on the exposed port and that requests go through the provided tunnel URL.

## Notes (MVP)
- Public mode relies on `cloudflared` for quick tunnels (no accounts) in the current implementation.
- P2P mode requires a Tailscale auth key for ephemeral nodes.

