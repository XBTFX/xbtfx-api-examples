/**
 * XBTFX API — Open, modify, and close positions.
 * Tested against live API on 2026-03-27.
 *
 * Usage:
 *   export XBTFX_API_KEY="xbtfx_live_your_key_here"
 *   node trade.mjs
 */

const API_URL = "https://interface.xbtfx.com";
const API_KEY = process.env.XBTFX_API_KEY;
if (!API_KEY) throw new Error("Set XBTFX_API_KEY environment variable");

async function get(path) {
  const res = await fetch(`${API_URL}${path}`, {
    headers: { Authorization: `Bearer ${API_KEY}` },
  });
  if (!res.ok) throw new Error(`${res.status}: ${await res.text()}`);
  return res.json();
}

async function post(path, data, idempotencyKey) {
  const headers = {
    Authorization: `Bearer ${API_KEY}`,
    "Content-Type": "application/json",
  };
  if (idempotencyKey) headers["Idempotency-Key"] = idempotencyKey;
  const res = await fetch(`${API_URL}${path}`, {
    method: "POST",
    headers,
    body: JSON.stringify(data),
  });
  if (!res.ok) {
    console.error(`  Error ${res.status}: ${await res.text()}`);
    throw new Error(`POST ${path} failed`);
  }
  return res.json();
}

const symbol = "EURUSD";

// 1. Check symbol specs
const spec = await get(`/v1/symbols/${symbol}`);
console.log(`Symbol: ${spec.symbol} (${spec.description})`);
console.log(`  Volume: min=${spec.volume_min} max=${spec.volume_max} step=${spec.volume_step}`);
console.log(`  Bid: ${spec.bid}  Ask: ${spec.ask}`);
console.log(`  Tradeable: ${spec.tradeable}\n`);

if (!spec.tradeable) {
  console.log("Market is closed. Try again during trading hours.");
  process.exit(0);
}

// 2. Open a position
console.log("Opening 0.01 lots BUY EURUSD...");
const result = await post(
  "/v1/trade",
  { symbol, side: "buy", volume: 0.01 },
  `example-open-${Date.now()}`
);
console.log(`  Status: ${result.status}`);
console.log(`  Retcode: ${result.retcode}`);
if (result.deal) console.log(`  Deal: ${result.deal}`);
if (result.price) console.log(`  Price: ${result.price}`);
const ticket = result.order;
if (!ticket) {
  console.error("  Could not determine position ticket from response. Exiting.");
  process.exit(1);
}
console.log(`  Ticket: ${ticket}\n`);

// 3. Modify SL/TP
console.log(`Setting SL and TP on ticket ${ticket}...`);
const sl = +(spec.bid - 0.01).toFixed(spec.digits);
const tp = +(spec.ask + 0.01).toFixed(spec.digits);
const modify = await post("/v1/modify", { ticket, sl, tp });
console.log(`  Status: ${modify.status} (SL=${sl}, TP=${tp})\n`);

// 4. Check position
const positions = await get("/v1/positions");
const pos = positions.positions.find((p) => p.ticket === ticket);
if (pos) {
  console.log(`Position #${ticket}: ${pos.side} ${pos.volume} ${pos.symbol}`);
  console.log(`  Open: ${pos.price_open}  Current: ${pos.price_current}`);
  console.log(`  SL: ${pos.sl}  TP: ${pos.tp}`);
  console.log(`  P&L: $${pos.profit.toFixed(2)}\n`);
}

// 5. Close position
console.log(`Closing ticket ${ticket}...`);
const close = await post("/v1/close", { ticket });
console.log(`  Status: ${close.status}`);
console.log(`  Retcode: ${close.retcode}`);
if (close.deal) console.log(`  Deal: ${close.deal}`);
if (close.price) console.log(`  Price: ${close.price}`);
console.log();

// 6. Final account state
const account = await get("/v1/account");
console.log(`Balance: $${account.balance.toFixed(2)}  Equity: $${account.equity.toFixed(2)}`);
