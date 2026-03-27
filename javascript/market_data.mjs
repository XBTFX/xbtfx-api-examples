/**
 * XBTFX API — Symbol specs and market data.
 * Tested against live API on 2026-03-27.
 *
 * Usage:
 *   export XBTFX_API_KEY="xbtfx_live_your_key_here"
 *   node market_data.mjs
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

function validateVolume(volume, spec) {
  const step = spec.volume_step;
  const rounded = +(Math.round(volume / step) * step).toFixed(8);
  return Math.max(spec.volume_min, Math.min(spec.volume_max, rounded));
}

// List all symbols
const symbols = await get("/v1/symbols");
console.log(`Available symbols: ${symbols.count}`);

const forex = symbols.symbols
  .filter((s) => s.bid !== null && s.name.endsWith("USD") && s.name.length === 6)
  .sort((a, b) => a.name.localeCompare(b.name));

console.log(`\nForex pairs: ${forex.length}`);
for (const s of forex.slice(0, 10)) {
  console.log(`  ${s.name.padEnd(8)} bid=${String(s.bid).padEnd(10)} ask=${String(s.ask).padEnd(10)} spread=${s.spread}`);
}

// Detailed spec for one symbol
console.log("\n--- Detailed: EURUSD ---");
const spec = await get("/v1/symbols/EURUSD");
for (const key of ["symbol", "description", "digits", "contract_size", "volume_min", "volume_max", "volume_step", "bid", "ask", "spread", "tradeable"]) {
  console.log(`  ${key}: ${spec[key]}`);
}

// Volume validation
console.log("\n--- Volume validation ---");
for (const vol of [0.001, 0.01, 0.015, 0.1, 0.33, 1.0, 150.0]) {
  const valid = validateVolume(vol, spec);
  const ok = valid === vol ? "ok" : `-> ${valid}`;
  console.log(`  ${vol} lots: ${ok}`);
}
