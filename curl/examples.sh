#!/usr/bin/env bash
# XBTFX API — curl examples for every endpoint
# Tested against the live API on 2026-03-27
#
# Usage:
#   export XBTFX_API_KEY="xbtfx_live_your_key_here"
#   bash examples.sh
#
# Or run individual commands by copying them.

set -euo pipefail

API="https://interface.xbtfx.com"
AUTH="Authorization: Bearer $XBTFX_API_KEY"

echo "=== Auth Status ==="
curl -s "$API/v1/auth/status" -H "$AUTH" | python3 -m json.tool

echo ""
echo "=== Account Balance ==="
curl -s "$API/v1/account" -H "$AUTH" | python3 -m json.tool

echo ""
echo "=== Positions ==="
curl -s "$API/v1/positions" -H "$AUTH" | python3 -m json.tool

echo ""
echo "=== Orders ==="
curl -s "$API/v1/orders" -H "$AUTH" | python3 -m json.tool

echo ""
echo "=== Symbol Detail (EURUSD) ==="
curl -s "$API/v1/symbols/EURUSD" -H "$AUTH" | python3 -m json.tool

echo ""
echo "=== History (last week) ==="
curl -s "$API/v1/history?period=last_week" -H "$AUTH" | python3 -m json.tool

echo ""
echo "=== Open Buy 0.01 EURUSD ==="
TRADE=$(curl -s -X POST "$API/v1/trade" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: curl-example-$(date +%s)" \
  -d '{"symbol":"EURUSD","side":"buy","volume":0.01}')
echo "$TRADE" | python3 -m json.tool
TICKET=$(echo "$TRADE" | python3 -c "import sys,json; r=json.load(sys.stdin); print(r.get('order',''))")
if [ -z "$TICKET" ]; then
  echo "  'order' not in trade response, fetching from positions..."
  TICKET=$(curl -s "$API/v1/positions" -H "$AUTH" | \
    python3 -c "import sys,json; ps=json.load(sys.stdin)['positions']; print(ps[-1]['ticket'] if ps else '')")
fi
if [ -z "$TICKET" ]; then
  echo "  ERROR: Could not determine ticket. Stopping."
  exit 1
fi
echo "  Using ticket: $TICKET"

echo ""
echo "=== Modify SL/TP ==="
curl -s -X POST "$API/v1/modify" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d "{\"ticket\":$TICKET,\"sl\":1.00000,\"tp\":1.30000}" | python3 -m json.tool

echo ""
echo "=== Close Position ==="
curl -s -X POST "$API/v1/close" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d "{\"ticket\":$TICKET}" | python3 -m json.tool

echo ""
echo "=== All done. Account state: ==="
curl -s "$API/v1/account" -H "$AUTH" | python3 -m json.tool
