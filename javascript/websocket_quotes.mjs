/**
 * XBTFX API — WebSocket live quote streaming.
 * Tested against live API on 2026-03-27.
 *
 * Usage:
 *   export XBTFX_API_KEY="xbtfx_live_your_key_here"
 *   node websocket_quotes.mjs
 *
 * Press Ctrl+C to stop.
 */

import WebSocket from "ws";

const WS_URL = "wss://interface.xbtfx.com/v1/ws";
const API_KEY = process.env.XBTFX_API_KEY;
if (!API_KEY) throw new Error("Set XBTFX_API_KEY environment variable");

const SYMBOLS = ["EURUSD", "GBPUSD", "XAUUSD"];

const ws = new WebSocket(WS_URL);

ws.on("open", () => {
  // Authenticate
  ws.send(JSON.stringify({ action: "auth", token: API_KEY }));
});

let authenticated = false;
let keepaliveTimer;

ws.on("message", (raw) => {
  const msg = JSON.parse(raw);

  if (msg.action === "auth_ok") {
    authenticated = true;
    console.log(`Connected — login ${msg.login} (tier: ${msg.tier})`);

    // Subscribe to quotes
    ws.send(JSON.stringify({ action: "subscribe", channel: "quotes", symbols: SYMBOLS }));
    console.log(`Subscribed to: ${SYMBOLS.join(", ")}`);
    console.log("-".repeat(60));

    // Keepalive every 25s
    keepaliveTimer = setInterval(() => {
      ws.send(JSON.stringify({ action: "ping" }));
    }, 25000);
    return;
  }

  if (msg.action === "auth_error") {
    console.error(`Auth failed: ${JSON.stringify(msg)}`);
    ws.close();
    return;
  }

  if (msg.action === "pong") return;

  if (msg.channel === "quote") {
    const spread = msg.spread ?? (msg.ask - msg.bid);
    console.log(`  ${msg.symbol.padEnd(8)} bid=${String(msg.bid).padEnd(12)} ask=${String(msg.ask).padEnd(12)} spread=${spread}`);
  }
});

ws.on("close", () => {
  clearInterval(keepaliveTimer);
  console.log("\nDisconnected.");
});

ws.on("error", (err) => {
  console.error(`WebSocket error: ${err.message}`);
});

process.on("SIGINT", () => {
  console.log("\nClosing...");
  ws.close();
});
