"""
XBTFX API — Account info, positions, orders, and history.
Tested against live API on 2026-03-27.

Usage:
    export XBTFX_API_KEY="xbtfx_live_your_key_here"
    python account.py
"""

import os
import requests

API_URL = "https://interface.xbtfx.com"
API_KEY = os.environ["XBTFX_API_KEY"]
HEADERS = {"Authorization": f"Bearer {API_KEY}"}


def get(path, params=None):
    resp = requests.get(f"{API_URL}{path}", headers=HEADERS, params=params)
    resp.raise_for_status()
    return resp.json()


def main():
    # Auth status — verify key and learn margin mode
    status = get("/v1/auth/status")
    print(f"Login: {status['login']}")
    print(f"Margin mode: {status['margin_mode']}")
    print(f"Permissions: {status['permissions']}")
    print(f"Tier: {status['tier']}")
    print()

    # Account balance
    account = get("/v1/account")
    print(f"Balance:     ${account['balance']:.2f}")
    print(f"Equity:      ${account['equity']:.2f}")
    print(f"Margin used: ${account['margin']:.2f}")
    print(f"Free margin: ${account['margin_free']:.2f}")
    print(f"Open P&L:    ${account['profit']:.2f}")
    print(f"Leverage:    1:{account['leverage']}")
    print()

    # Open positions
    positions = get("/v1/positions")
    print(f"Open positions: {positions['count']}")
    for p in positions["positions"]:
        print(f"  #{p['ticket']} {p['symbol']} {p['side']} {p['volume']} lots"
              f" @ {p['price_open']} → {p['price_current']}"
              f" P&L: ${p['profit']:.2f}")
    print()

    # Pending orders
    orders = get("/v1/orders")
    print(f"Pending orders: {orders['count']}")
    for o in orders["orders"]:
        print(f"  #{o['ticket']} {o['symbol']} {o['type']} {o['volume']} lots @ {o['price']}")
    print()

    # Recent history
    history = get("/v1/history", params={"period": "last_week"})
    print(f"Deals (last week): {history['count']}")
    for d in history["deals"][:10]:
        print(f"  #{d['ticket']} {d['symbol']} {d['side']} {d['entry']}"
              f" {d['volume']} lots @ {d['price']} P&L: ${d['profit']:.2f}"
              f" [{d['time']}]")
    if history["count"] > 10:
        print(f"  ... and {history['count'] - 10} more")


if __name__ == "__main__":
    main()
