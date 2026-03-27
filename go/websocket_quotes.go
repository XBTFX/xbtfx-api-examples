// XBTFX API — WebSocket live quote streaming.
// Tested against live API on 2026-03-27.
//
// Usage:
//
//	export XBTFX_API_KEY="xbtfx_live_your_key_here"
//	go run websocket_quotes.go
//
// Press Ctrl+C to stop.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const wsURL = "wss://interface.xbtfx.com/v1/ws"

var apiKey = os.Getenv("XBTFX_API_KEY")

func main() {
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Set XBTFX_API_KEY environment variable")
		os.Exit(1)
	}

	symbols := []string{"EURUSD", "GBPUSD", "XAUUSD"}

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Connect error: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	// Authenticate
	conn.WriteJSON(map[string]any{"action": "auth", "token": apiKey})

	var auth map[string]any
	conn.ReadJSON(&auth)
	if auth["action"] != "auth_ok" {
		fmt.Fprintf(os.Stderr, "Auth failed: %v\n", auth)
		os.Exit(1)
	}
	fmt.Printf("Connected — login %.0f (tier: %s)\n", auth["login"], auth["tier"])

	// Subscribe to quotes
	conn.WriteJSON(map[string]any{
		"action":  "subscribe",
		"channel": "quotes",
		"symbols": symbols,
	})
	fmt.Printf("Subscribed to: %s\n", strings.Join(symbols, ", "))
	fmt.Println(strings.Repeat("-", 60))

	// Keepalive goroutine
	go func() {
		for {
			time.Sleep(25 * time.Second)
			conn.WriteJSON(map[string]any{"action": "ping"})
		}
	}()

	// Handle Ctrl+C
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	go func() {
		<-interrupt
		fmt.Println("\nDisconnected.")
		conn.Close()
		os.Exit(0)
	}()

	// Stream quotes
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
			return
		}

		var msg map[string]any
		json.Unmarshal(raw, &msg)

		if msg["action"] == "pong" {
			continue
		}

		if msg["channel"] == "quote" {
			bid := msg["bid"]
			ask := msg["ask"]
			spread := msg["spread"]
			if spread == nil {
				spread = msg["ask"].(float64) - msg["bid"].(float64)
			}
			fmt.Printf("  %-8s bid=%-12v ask=%-12v spread=%v\n",
				msg["symbol"], bid, ask, spread)
		}
	}
}
