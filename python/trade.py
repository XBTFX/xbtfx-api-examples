"""
XBTFX API — Open, modify, and close positions.
Tested against live API on 2026-03-27.

Usage:
    export XBTFX_API_KEY="xbtfx_live_your_key_here"
    python trade.py
"""

import os
import time
import requests

API_URL = "https://interface.xbtfx.com"
API_KEY = os.environ["XBTFX_API_KEY"]
HEADERS = {
    "Authorization": f"Bearer {API_KEY}",
    "Content-Type": "application/json",
}


def get(path):
    resp = requests.get(f"{API_URL}{path}", headers=HEADERS)
    resp.raise_for_status()
    return resp.json()


def post(path, data, idempotency_key=None):
    headers = dict(HEADERS)
    if idempotency_key:
        headers["Idempotency-Key"] = idempotency_key
    resp = requests.post(f"{API_URL}{path}", headers=headers, json=data)
    if not resp.ok:
        print(f"  Error {resp.status_code}: {resp.json()}")
    resp.raise_for_status()
    return resp.json()


def main():
    # 1. Check symbol specs before trading
    symbol = "EURUSD"
    spec = get(f"/v1/symbols/{symbol}")
    print(f"Symbol: {spec['symbol']} ({spec['description']})")
    print(f"  Volume: min={spec['volume_min']} max={spec['volume_max']} step={spec['volume_step']}")
    print(f"  Bid: {spec['bid']}  Ask: {spec['ask']}")
    print(f"  Tradeable: {spec['tradeable']}")
    print()

    if not spec["tradeable"]:
        print("Market is closed. Try again during trading hours.")
        return

    # 2. Open a position
    print("Opening 0.01 lots BUY EURUSD...")
    result = post("/v1/trade", {
        "symbol": symbol,
        "side": "buy",
        "volume": 0.01,
    }, idempotency_key=f"example-open-{int(time.time())}")

    print(f"  Status: {result['status']}")
    print(f"  Retcode: {result.get('retcode')}")
    if 'deal' in result:
        print(f"  Deal: {result['deal']}")
    if 'price' in result:
        print(f"  Price: {result['price']}")
    ticket = result.get("order")
    if not ticket:
        print("  Could not determine position ticket from response. Exiting.")
        return
    print(f"  Ticket: {ticket}")
    print()

    # 3. Modify SL/TP
    print(f"Setting SL and TP on ticket {ticket}...")
    sl = round(spec["bid"] - 0.01, spec["digits"])
    tp = round(spec["ask"] + 0.01, spec["digits"])
    modify = post("/v1/modify", {
        "ticket": ticket,
        "sl": sl,
        "tp": tp,
    })
    print(f"  Status: {modify['status']} (SL={sl}, TP={tp})")
    print()

    # 4. Check position
    positions = get("/v1/positions")
    for p in positions["positions"]:
        if p["ticket"] == ticket:
            print(f"Position #{ticket}: {p['side']} {p['volume']} {p['symbol']}")
            print(f"  Open: {p['price_open']}  Current: {p['price_current']}")
            print(f"  SL: {p['sl']}  TP: {p['tp']}")
            print(f"  P&L: ${p['profit']:.2f}")
    print()

    # 5. Close position
    print(f"Closing ticket {ticket}...")
    close = post("/v1/close", {"ticket": ticket})
    print(f"  Status: {close['status']}")
    print(f"  Retcode: {close.get('retcode')}")
    if 'deal' in close:
        print(f"  Deal: {close['deal']}")
    if 'price' in close:
        print(f"  Price: {close['price']}")
    print()

    # 6. Final account state
    account = get("/v1/account")
    print(f"Balance: ${account['balance']:.2f}  Equity: ${account['equity']:.2f}")


if __name__ == "__main__":
    main()
