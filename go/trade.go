// XBTFX API — Open, modify, and close positions.
// Tested against live API on 2026-03-27.
//
// Usage:
//
//	export XBTFX_API_KEY="xbtfx_live_your_key_here"
//	go run trade.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"time"
)

const apiURL = "https://interface.xbtfx.com"

var apiKey = os.Getenv("XBTFX_API_KEY")

func get(path string) (map[string]any, error) {
	req, _ := http.NewRequest("GET", apiURL+path, nil)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%d: %s", resp.StatusCode, body)
	}
	var result map[string]any
	json.Unmarshal(body, &result)
	return result, nil
}

func post(path string, data map[string]any, idempotencyKey string) (map[string]any, error) {
	payload, _ := json.Marshal(data)
	req, _ := http.NewRequest("POST", apiURL+path, bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%d: %s", resp.StatusCode, body)
	}
	var result map[string]any
	json.Unmarshal(body, &result)
	return result, nil
}

func roundTo(val float64, digits int) float64 {
	pow := math.Pow10(digits)
	return math.Round(val*pow) / pow
}

func main() {
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Set XBTFX_API_KEY environment variable")
		os.Exit(1)
	}

	symbol := "EURUSD"

	// 1. Check symbol specs
	spec, err := get("/v1/symbols/" + symbol)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Symbol: %s (%s)\n", spec["symbol"], spec["description"])
	fmt.Printf("  Volume: min=%v max=%v step=%v\n", spec["volume_min"], spec["volume_max"], spec["volume_step"])
	fmt.Printf("  Bid: %v  Ask: %v\n", spec["bid"], spec["ask"])
	fmt.Printf("  Tradeable: %v\n\n", spec["tradeable"])

	if spec["tradeable"] != true {
		fmt.Println("Market is closed. Try again during trading hours.")
		return
	}

	// 2. Open a position
	fmt.Println("Opening 0.01 lots BUY EURUSD...")
	idemKey := fmt.Sprintf("example-open-%d", time.Now().Unix())
	result, err := post("/v1/trade", map[string]any{
		"symbol": symbol,
		"side":   "buy",
		"volume": 0.01,
	}, idemKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Trade error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Status: %s\n", result["status"])
	fmt.Printf("  Retcode: %v\n", result["retcode"])
	if deal, ok := result["deal"]; ok {
		fmt.Printf("  Deal: %.0f\n", deal)
	}
	if price, ok := result["price"]; ok {
		fmt.Printf("  Price: %v\n", price)
	}
	orderVal, ok := result["order"]
	if !ok || orderVal == nil {
		fmt.Fprintln(os.Stderr, "  Could not determine position ticket from response. Exiting.")
		os.Exit(1)
	}
	ticket := orderVal.(float64)
	fmt.Printf("  Ticket: %.0f\n\n", ticket)

	// 3. Modify SL/TP
	digits := int(spec["digits"].(float64))
	bid := spec["bid"].(float64)
	ask := spec["ask"].(float64)
	sl := roundTo(bid-0.01, digits)
	tp := roundTo(ask+0.01, digits)

	fmt.Printf("Setting SL and TP on ticket %.0f...\n", ticket)
	modify, err := post("/v1/modify", map[string]any{
		"ticket": ticket,
		"sl":     sl,
		"tp":     tp,
	}, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Modify error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Status: %s (SL=%v, TP=%v)\n\n", modify["status"], sl, tp)

	// 4. Check position
	positions, _ := get("/v1/positions")
	if posArr, ok := positions["positions"].([]any); ok {
		for _, raw := range posArr {
			p := raw.(map[string]any)
			if p["ticket"].(float64) == ticket {
				fmt.Printf("Position #%.0f: %s %.2f %s\n", ticket, p["side"], p["volume"], p["symbol"])
				fmt.Printf("  Open: %v  Current: %v\n", p["price_open"], p["price_current"])
				fmt.Printf("  SL: %v  TP: %v\n", p["sl"], p["tp"])
				fmt.Printf("  P&L: $%.2f\n\n", p["profit"])
			}
		}
	}

	// 5. Close position
	fmt.Printf("Closing ticket %.0f...\n", ticket)
	close, err := post("/v1/close", map[string]any{"ticket": ticket}, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Close error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Status: %s\n", close["status"])
	fmt.Printf("  Retcode: %v\n", close["retcode"])
	if deal, ok := close["deal"]; ok {
		fmt.Printf("  Deal: %.0f\n", deal)
	}
	if price, ok := close["price"]; ok {
		fmt.Printf("  Price: %v\n", price)
	}
	fmt.Println()

	// 6. Final account state
	account, _ := get("/v1/account")
	fmt.Printf("Balance: $%.2f  Equity: $%.2f\n", account["balance"], account["equity"])
}
