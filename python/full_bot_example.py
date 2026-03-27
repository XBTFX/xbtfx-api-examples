"""
XBTFX API — Simple trading bot example.
Demonstrates a complete flow: connect, check account, validate symbol,
open a position with SL/TP, monitor via WebSocket, and close.

Tested against live API on 2026-03-27.

Usage:
    export XBTFX_API_KEY="xbtfx_live_your_key_here"
    python full_bot_example.py
"""

import asyncio
import json
import os
import time

import requests
import websockets

API_URL = "https://interface.xbtfx.com"
WS_URL = "wss://interface.xbtfx.com/v1/ws"
API_KEY = os.environ["XBTFX_API_KEY"]
HEADERS = {
    "Authorization": f"Bearer {API_KEY}",
    "Content-Type": "application/json",
}

SYMBOL = "EURUSD"
VOLUME = 0.01
SIDE = "buy"
SL_DISTANCE = 0.005   # 50 pips
TP_DISTANCE = 0.010   # 100 pips


def api_get(path, params=None):
    resp = requests.get(f"{API_URL}{path}", headers=HEADERS, params=params)
    resp.raise_for_status()
    return resp.json()


def api_post(path, data, idempotency_key=None):
    h = dict(HEADERS)
    if idempotency_key:
        h["Idempotency-Key"] = idempotency_key
    resp = requests.post(f"{API_URL}{path}", headers=h, json=data)
    resp.raise_for_status()
    return resp.json()


def preflight():
    """Run all checks before trading."""
    print("--- Preflight checks ---")

    # 1. Verify key
    status = api_get("/v1/auth/status")
    print(f"  Login: {status['login']}")
    print(f"  Mode: {status['margin_mode']}")
    if "trade" not in status["permissions"]:
        raise RuntimeError("API key does not have trade permission")

    # 2. Check account
    account = api_get("/v1/account")
    print(f"  Balance: ${account['balance']:.2f}")
    print(f"  Free margin: ${account['margin_free']:.2f}")
    if account["margin_free"] < 10:
        raise RuntimeError("Insufficient free margin")

    # 3. Check symbol
    spec = api_get(f"/v1/symbols/{SYMBOL}")
    if not spec["tradeable"]:
        raise RuntimeError(f"{SYMBOL} is not tradeable right now")
    print(f"  {SYMBOL}: bid={spec['bid']} ask={spec['ask']}")
    print(f"  Volume range: {spec['volume_min']}-{spec['volume_max']} step={spec['volume_step']}")

    # Validate volume
    step = spec["volume_step"]
    rounded = round(round(VOLUME / step) * step, 8)
    if rounded < spec["volume_min"] or rounded > spec["volume_max"]:
        raise RuntimeError(f"Volume {VOLUME} out of range for {SYMBOL}")

    return spec


def open_position(spec):
    """Open a position with SL/TP."""
    print(f"\n--- Opening {SIDE} {VOLUME} {SYMBOL} ---")

    digits = spec["digits"]
    if SIDE == "buy":
        sl = round(spec["bid"] - SL_DISTANCE, digits)
        tp = round(spec["ask"] + TP_DISTANCE, digits)
    else:
        sl = round(spec["ask"] + SL_DISTANCE, digits)
        tp = round(spec["bid"] - TP_DISTANCE, digits)

    result = api_post("/v1/trade", {
        "symbol": SYMBOL,
        "side": SIDE,
        "volume": VOLUME,
        "sl": sl,
        "tp": tp,
    }, idempotency_key=f"bot-{SYMBOL}-{int(time.time())}")

    print(f"  Status: {result['status']} (retcode {result.get('retcode')})")
    if 'price' in result:
        print(f"  Filled @ {result['price']}")
    if 'deal' in result:
        print(f"  Deal: {result['deal']}")
    print(f"  SL: {sl}  TP: {tp}")
    ticket = result.get("order")
    if not ticket:
        raise RuntimeError("Could not determine position ticket from trade response")
    return ticket


async def monitor_position(ticket, duration_sec=15):
    """Monitor position via WebSocket for a fixed duration, then close."""
    print(f"\n--- Monitoring ticket {ticket} for {duration_sec}s ---")

    async with websockets.connect(WS_URL) as ws:
        await ws.send(json.dumps({"action": "auth", "token": API_KEY}))
        auth = json.loads(await ws.recv())
        if auth.get("action") != "auth_ok":
            print(f"  WS auth failed: {auth}")
            return

        # Subscribe to account events + quotes
        await ws.send(json.dumps({"action": "subscribe", "channel": "account"}))
        await ws.send(json.dumps({
            "action": "subscribe",
            "channel": "quotes",
            "symbols": [SYMBOL],
        }))

        start = time.time()
        last_quote = None

        while time.time() - start < duration_sec:
            try:
                raw = await asyncio.wait_for(ws.recv(), timeout=5)
                msg = json.loads(raw)

                if msg.get("channel") == "quote":
                    last_quote = msg
                    elapsed = int(time.time() - start)
                    print(f"  [{elapsed}s] {msg['symbol']} bid={msg['bid']} ask={msg['ask']}")

                elif msg.get("channel") == "position":
                    event = msg.get("event", "?")
                    if event == "close":
                        print(f"  Position closed externally (SL/TP hit?). Profit: {msg.get('profit')}")
                        return

                elif msg.get("channel") == "deal":
                    print(f"  Deal: {msg}")

            except asyncio.TimeoutError:
                # Send keepalive
                await ws.send(json.dumps({"action": "ping"}))

    # Close after monitoring period
    print(f"\n--- Closing ticket {ticket} ---")
    close = api_post("/v1/close", {"ticket": ticket})
    print(f"  Status: {close['status']} (retcode {close.get('retcode')})")
    if 'price' in close:
        print(f"  Closed @ {close['price']}")
    if 'deal' in close:
        print(f"  Deal: {close['deal']}")

    account = api_get("/v1/account")
    print(f"  Balance: ${account['balance']:.2f}")


def main():
    spec = preflight()
    ticket = open_position(spec)
    asyncio.run(monitor_position(ticket, duration_sec=15))
    print("\nDone.")


if __name__ == "__main__":
    main()
