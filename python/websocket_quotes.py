"""
XBTFX API — WebSocket live quote streaming.
Tested against live API on 2026-03-27.

Usage:
    export XBTFX_API_KEY="xbtfx_live_your_key_here"
    python websocket_quotes.py

Press Ctrl+C to stop.
"""

import asyncio
import json
import os
import signal

import websockets

WS_URL = "wss://interface.xbtfx.com/v1/ws"
API_KEY = os.environ["XBTFX_API_KEY"]
SYMBOLS = ["EURUSD", "GBPUSD", "XAUUSD"]


async def main():
    async with websockets.connect(WS_URL) as ws:
        # Authenticate
        await ws.send(json.dumps({"action": "auth", "token": API_KEY}))
        auth = json.loads(await ws.recv())

        if auth.get("action") != "auth_ok":
            print(f"Auth failed: {auth}")
            return

        print(f"Connected — login {auth['login']} (tier: {auth['tier']})")

        # Subscribe to quotes
        await ws.send(json.dumps({
            "action": "subscribe",
            "channel": "quotes",
            "symbols": SYMBOLS,
        }))
        print(f"Subscribed to: {', '.join(SYMBOLS)}")
        print("-" * 60)

        # Keepalive task
        async def keepalive():
            while True:
                await asyncio.sleep(25)
                await ws.send(json.dumps({"action": "ping"}))

        asyncio.create_task(keepalive())

        # Stream quotes
        async for raw in ws:
            msg = json.loads(raw)

            if msg.get("action") == "pong":
                continue

            if msg.get("channel") == "quote":
                symbol = msg["symbol"]
                bid = msg["bid"]
                ask = msg["ask"]
                spread = msg.get("spread", ask - bid)
                print(f"  {symbol:8} bid={bid:<12} ask={ask:<12} spread={spread}")


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        print("\nDisconnected.")
