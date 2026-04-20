package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// --- CONFIGURATION ---
var (
	AdminToken = os.Getenv("ADMIN_TOKEN")
	Port       = os.Getenv("PORT")
)

// Supported coins (whitelist for security)
var supportedCoins = map[string]bool{
	"USDT": true, "BTC": true, "ETH": true, "BNB": true,
	"SOL": true, "XRP": true, "ADA": true, "DOGE": true,
}

// In-memory store for custom rates (replaces DB for this standalone microservice)
var (
	customRates = make(map[string]decimal.Decimal)
	ratesMu     sync.RWMutex
)

// --- STRUCTURES ---
type TickerResponse struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

type RateResponse struct {
	Pair        string          `json:"pair"`
	ClientPrice decimal.Decimal `json:"client_price"`
	MarginType  string          `json:"margin_type"`
}

type CustomRateRequest struct {
	Pair string `json:"pair"`
	Rate string `json:"rate"`
}

// --- UTILS ---

// getUSDPrice fetches the current price from Binance API
func getUSDPrice(currency string) (decimal.Decimal, error) {
	if currency == "USDT" {
		return decimal.NewFromInt(1), nil
	}

	url := fmt.Sprintf("https://api.binance.com/api/v3/ticker/price?symbol=%sUSDT", currency)
	client := http.Client{Timeout: 5 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return decimal.Zero, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return decimal.Zero, fmt.Errorf("binance API returned status: %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var ticker TickerResponse
	if err := json.Unmarshal(body, &ticker); err != nil {
		return decimal.Zero, err
	}

	return decimal.NewFromString(ticker.Price)
}

// --- MIDDLEWARES ---
func adminAuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if AdminToken != "" && r.Header.Get("X-Admin-Token") != AdminToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	}
}

// --- HANDLERS ---

// calculateRateHandler dynamically calculates exchange rate with a 1% platform fee
func calculateRateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	from := strings.ToUpper(r.URL.Query().Get("from"))
	to := strings.ToUpper(r.URL.Query().Get("to"))
	pair := from + "-" + to

	if !supportedCoins[from] || !supportedCoins[to] {
		http.Error(w, `{"error": "unsupported currency"}`, http.StatusBadRequest)
		return
	}

	// 1. Check if an admin set a custom fixed rate
	ratesMu.RLock()
	if customRate, exists := customRates[pair]; exists {
		ratesMu.RUnlock()
		json.NewEncoder(w).Encode(RateResponse{
			Pair:        pair,
			ClientPrice: customRate,
			MarginType:  "CUSTOM_FIXED",
		})
		return
	}
	ratesMu.RUnlock()

	// 2. Fetch live rates from Binance
	priceFrom, err1 := getUSDPrice(from)
	priceTo, err2 := getUSDPrice(to)

	if err1 != nil || err2 != nil || priceTo.IsZero() {
		http.Error(w, `{"error": "failed to fetch live prices"}`, http.StatusBadGateway)
		return
	}

	// 3. Calculate cross-rate and apply 1% platform fee (margin: 0.99)
	margin := decimal.NewFromFloat(0.99)
	clientPrice := priceFrom.Div(priceTo).Mul(margin).Round(8)

	json.NewEncoder(w).Encode(RateResponse{
		Pair:        pair,
		ClientPrice: clientPrice,
		MarginType:  "LIVE_WITH_FEE_1_PERCENT",
	})
}

// setCustomRateHandler allows admins to override live market prices
func setCustomRateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req CustomRateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid payload"}`, http.StatusBadRequest)
		return
	}

	rate, err := decimal.NewFromString(req.Rate)
	if err != nil || rate.IsNegative() {
		http.Error(w, `{"error": "invalid rate value"}`, http.StatusBadRequest)
		return
	}

	ratesMu.Lock()
	customRates[req.Pair] = rate
	ratesMu.Unlock()

	json.NewEncoder(w).Encode(map[string]string{"status": "custom rate applied"})
}

func main() {
	if Port == "" {
		Port = "8081"
	}
	if AdminToken == "" {
		log.Println("⚠️ WARNING: ADMIN_TOKEN is not set. Admin routes are unprotected!")
	}

	mux := http.NewServeMux()

	// Public route
	mux.HandleFunc("/api/v1/rate", calculateRateHandler)

	// Protected admin route
	mux.HandleFunc("/api/v1/admin/rates", adminAuthMiddleware(setCustomRateHandler))

	server := &http.Server{Addr: ":" + Port, Handler: mux}
	log.Printf("🚀 Crypto Rate Aggregator running on port %s", Port)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
