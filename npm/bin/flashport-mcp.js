#!/usr/bin/env node
const { spawn } = require("child_process");
const path = require("path");
const fs = require("fs");
const os = require("os");

// Try to find binary: 1) FLASHPORT_MCP_BIN env, 2) sibling in common dirs, 3) fallback to "flashport-mcp" in PATH
function findBinary() {
  if (process.env.FLASHPORT_MCP_BIN && fs.existsSync(process.env.FLASHPORT_MCP_BIN)) {
    return process.env.FLASHPORT_MCP_BIN;
  }
  // When installed via goreleaser/npx packaging, binary may be placed alongside
  const candidates = [
    path.join(__dirname, "..", "flashport-mcp"),
    path.join(__dirname, "flashport-mcp"),
  ];
  for (const c of candidates) {
    if (fs.existsSync(c)) return c;
  }
  return "flashport-mcp"; // rely on PATH
}

const bin = findBinary();
const child = spawn(bin, [], { stdio: "inherit", env: process.env });
child.on("exit", (code) => process.exit(code ?? 0));
child.on("error", (err) => {
  console.error("Failed to start flashport-mcp:", err.message);
  console.error("Install it via: go install github.com/bigwalkdoe/flashport-mcp/cmd/flashport-mcp@latest");
  console.error("Or download from GitHub releases.");
  process.exit(1);
});
