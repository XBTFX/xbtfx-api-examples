// XBTFX API — Symbol specs and market data.
// Tested against live API on 2026-03-27.
//
// Usage:
//
//	export XBTFX_API_KEY="xbtfx_live_your_key_here"
//	go run market_data.go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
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

func validateVolume(volume float64, spec map[string]any) float64 {
	step := spec["volume_step"].(float64)
	vmin := spec["volume_min"].(float64)
	vmax := spec["volume_max"].(float64)
	rounded := math.Round(volume/step) * step
	rounded = math.Round(rounded*1e8) / 1e8
	return math.Max(vmin, math.Min(vmax, rounded))
}

func main() {
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Set XBTFX_API_KEY environment variable")
		os.Exit(1)
	}

	// List all symbols
	symbols, err := get("/v1/symbols")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Available symbols: %.0f\n", symbols["count"])

	// Filter forex pairs
	var forex []map[string]any
	if symArr, ok := symbols["symbols"].([]any); ok {
		for _, raw := range symArr {
			s := raw.(map[string]any)
			name := s["name"].(string)
			if s["bid"] == nil {
				continue
			}
			if len(name) == 6 && name[3:] == "USD" {
				forex = append(forex, s)
			}
		}
	}

	sort.Slice(forex, func(i, j int) bool {
		return forex[i]["name"].(string) < forex[j]["name"].(string)
	})

	fmt.Printf("\nForex pairs: %d\n", len(forex))
	limit := 10
	if len(forex) < limit {
		limit = len(forex)
	}
	for _, s := range forex[:limit] {
		fmt.Printf("  %-8s bid=%-10v ask=%-10v spread=%v\n",
			s["name"], s["bid"], s["ask"], s["spread"])
	}

	// Detailed spec
	fmt.Println("\n--- Detailed: EURUSD ---")
	spec, _ := get("/v1/symbols/EURUSD")
	for _, key := range []string{"symbol", "description", "digits", "contract_size",
		"volume_min", "volume_max", "volume_step", "bid", "ask", "spread", "tradeable"} {
		fmt.Printf("  %s: %v\n", key, spec[key])
	}

	// Volume validation
	fmt.Println("\n--- Volume validation ---")
	for _, vol := range []float64{0.001, 0.01, 0.015, 0.1, 0.33, 1.0, 150.0} {
		valid := validateVolume(vol, spec)
		if valid == vol {
			fmt.Printf("  %v lots: ok\n", vol)
		} else {
			fmt.Printf("  %v lots: -> %v\n", vol, valid)
		}
	}
}
