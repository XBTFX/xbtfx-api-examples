/**
 * XBTFX API — Account info, positions, orders, and history.
 * Tested against live API on 2026-03-27.
 *
 * Usage:
 *   export XBTFX_API_KEY="xbtfx_live_your_key_here"
 *   node account.mjs
 */

const API_URL = "https://interface.xbtfx.com";
const API_KEY = process.env.XBTFX_API_KEY;
if (!API_KEY) throw new Error("Set XBTFX_API_KEY environment variable");

async function get(path, params) {
  const url = new URL(`${API_URL}${path}`);
  if (params) Object.entries(params).forEach(([k, v]) => url.searchParams.set(k, v));
  const res = await fetch(url, { headers: { Authorization: `Bearer ${API_KEY}` } });
  if (!res.ok) throw new Error(`${res.status}: ${await res.text()}`);
  return res.json();
}

const status = await get("/v1/auth/status");
console.log(`Login: ${status.login}`);
console.log(`Margin mode: ${status.margin_mode}`);
console.log(`Permissions: ${status.permissions.join(", ")}`);
console.log(`Tier: ${status.tier}\n`);

const account = await get("/v1/account");
console.log(`Balance:     $${account.balance.toFixed(2)}`);
console.log(`Equity:      $${account.equity.toFixed(2)}`);
console.log(`Margin used: $${account.margin.toFixed(2)}`);
console.log(`Free margin: $${account.margin_free.toFixed(2)}`);
console.log(`Open P&L:    $${account.profit.toFixed(2)}`);
console.log(`Leverage:    1:${account.leverage}\n`);

const positions = await get("/v1/positions");
console.log(`Open positions: ${positions.count}`);
for (const p of positions.positions) {
  console.log(`  #${p.ticket} ${p.symbol} ${p.side} ${p.volume} lots @ ${p.price_open} → ${p.price_current} P&L: $${p.profit.toFixed(2)}`);
}
console.log();

const orders = await get("/v1/orders");
console.log(`Pending orders: ${orders.count}`);
for (const o of orders.orders) {
  console.log(`  #${o.ticket} ${o.symbol} ${o.type} ${o.volume} lots @ ${o.price}`);
}
console.log();

const history = await get("/v1/history", { period: "last_week" });
console.log(`Deals (last week): ${history.count}`);
for (const d of history.deals.slice(0, 10)) {
  console.log(`  #${d.ticket} ${d.symbol} ${d.side} ${d.entry} ${d.volume} lots @ ${d.price} P&L: $${d.profit.toFixed(2)} [${d.time}]`);
}
if (history.count > 10) console.log(`  ... and ${history.count - 10} more`);
