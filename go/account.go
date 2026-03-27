// XBTFX API — Account info, positions, orders, and history.
// Tested against live API on 2026-03-27.
//
// Usage:
//
//	export XBTFX_API_KEY="xbtfx_live_your_key_here"
//	go run account.go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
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

func main() {
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Set XBTFX_API_KEY environment variable")
		os.Exit(1)
	}

	// Auth status
	status, err := get("/v1/auth/status")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Auth error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Login: %.0f\n", status["login"])
	fmt.Printf("Margin mode: %s\n", status["margin_mode"])
	fmt.Printf("Permissions: %v\n", status["permissions"])
	fmt.Printf("Tier: %s\n\n", status["tier"])

	// Account balance
	account, _ := get("/v1/account")
	fmt.Printf("Balance:     $%.2f\n", account["balance"])
	fmt.Printf("Equity:      $%.2f\n", account["equity"])
	fmt.Printf("Margin used: $%.2f\n", account["margin"])
	fmt.Printf("Free margin: $%.2f\n", account["margin_free"])
	fmt.Printf("Open P&L:    $%.2f\n", account["profit"])
	fmt.Printf("Leverage:    1:%.0f\n\n", account["leverage"])

	// Open positions
	positions, _ := get("/v1/positions")
	fmt.Printf("Open positions: %.0f\n", positions["count"])
	if posArr, ok := positions["positions"].([]any); ok {
		for _, raw := range posArr {
			p := raw.(map[string]any)
			fmt.Printf("  #%.0f %s %s %.2f lots @ %v → %v P&L: $%.2f\n",
				p["ticket"], p["symbol"], p["side"], p["volume"],
				p["price_open"], p["price_current"], p["profit"])
		}
	}
	fmt.Println()

	// Pending orders
	orders, _ := get("/v1/orders")
	fmt.Printf("Pending orders: %.0f\n", orders["count"])
	if ordArr, ok := orders["orders"].([]any); ok {
		for _, raw := range ordArr {
			o := raw.(map[string]any)
			fmt.Printf("  #%.0f %s %s %.2f lots @ %v\n",
				o["ticket"], o["symbol"], o["type"], o["volume"], o["price"])
		}
	}
	fmt.Println()

	// Recent history
	req, _ := http.NewRequest("GET", apiURL+"/v1/history?period=last_week", nil)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, _ := http.DefaultClient.Do(req)
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var history map[string]any
	json.Unmarshal(body, &history)

	count := history["count"].(float64)
	fmt.Printf("Deals (last week): %.0f\n", count)
	if deals, ok := history["deals"].([]any); ok {
		limit := 10
		if len(deals) < limit {
			limit = len(deals)
		}
		for _, raw := range deals[:limit] {
			d := raw.(map[string]any)
			fmt.Printf("  #%.0f %s %s %s %.2f lots @ %v P&L: $%.2f [%s]\n",
				d["ticket"], d["symbol"], d["side"], d["entry"],
				d["volume"], d["price"], d["profit"], d["time"])
		}
		if int(count) > 10 {
			fmt.Printf("  ... and %.0f more\n", count-10)
		}
	}
}
