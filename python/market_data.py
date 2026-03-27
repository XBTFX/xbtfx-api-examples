"""
XBTFX API — Symbol specs and market data.
Tested against live API on 2026-03-27.

Usage:
    export XBTFX_API_KEY="xbtfx_live_your_key_here"
    python market_data.py
"""

import os
import requests

API_URL = "https://interface.xbtfx.com"
API_KEY = os.environ["XBTFX_API_KEY"]
HEADERS = {"Authorization": f"Bearer {API_KEY}"}


def get(path):
    resp = requests.get(f"{API_URL}{path}", headers=HEADERS)
    resp.raise_for_status()
    return resp.json()


def validate_volume(volume, spec):
    """Round volume to the nearest valid step and clamp to min/max."""
    step = spec["volume_step"]
    vmin = spec["volume_min"]
    vmax = spec["volume_max"]
    rounded = round(round(volume / step) * step, 8)
    clamped = max(vmin, min(vmax, rounded))
    return clamped


def main():
    # List all symbols (summary)
    symbols = get("/v1/symbols")
    print(f"Available symbols: {symbols['count']}")

    # Group by path/category
    forex = []
    indices = []
    metals = []
    other = []

    for s in symbols["symbols"]:
        name = s["name"]
        if s["bid"] is None:
            continue  # Market closed, no quotes
        # Simple classification by common naming
        if name.endswith("USD") and len(name) == 6:
            forex.append(s)
        elif name.startswith("XAU") or name.startswith("XAG"):
            metals.append(s)
        elif name.endswith("USD") and len(name) > 6:
            indices.append(s)
        else:
            other.append(s)

    print(f"\nForex pairs: {len(forex)}")
    for s in sorted(forex, key=lambda x: x["name"])[:10]:
        spread_pips = s["spread"] * s["point"] * (10 ** (s["digits"] - 1))
        print(f"  {s['name']:8} bid={s['bid']:<10} ask={s['ask']:<10} spread={s['spread']}")

    # Detailed spec for one symbol
    print("\n--- Detailed: EURUSD ---")
    spec = get("/v1/symbols/EURUSD")
    for key in ["symbol", "description", "digits", "contract_size",
                 "volume_min", "volume_max", "volume_step",
                 "bid", "ask", "spread", "tradeable"]:
        print(f"  {key}: {spec[key]}")

    # Volume validation example
    print("\n--- Volume validation ---")
    for test_vol in [0.001, 0.01, 0.015, 0.1, 0.33, 1.0, 150.0]:
        valid = validate_volume(test_vol, spec)
        ok = "ok" if valid == test_vol else f"-> {valid}"
        print(f"  {test_vol} lots: {ok}")


if __name__ == "__main__":
    main()
