# Crypto Rate Aggregator 💱

A robust, high-precision microservice written in **Go** that calculates cross-exchange rates for cryptocurrencies using the Binance API. Built with strict financial precision in mind.

## 🚀 Key Features
- **High Precision Math:** Utilizes `shopspring/decimal` to prevent floating-point calculation errors, ensuring exact financial rounding.
- **Dynamic Cross-Rates:** Calculates accurate rates between any two supported coins (e.g., BTC to ETH) via a base USD pair.
- **Platform Fee Injection:** Automatically applies a configurable platform margin (e.g., 1% fee) to live prices.
- **Admin Overrides:** In-memory, concurrent-safe (`sync.RWMutex`) storage allowing administrators to set fixed custom rates for specific trading pairs, overriding live market data.

## 🛠 Tech Stack
- **Go 1.20+**
- **Financial Math:** `github.com/shopspring/decimal`
- **External Data:** Binance API (`api.binance.com/api/v3/ticker/price`)

## ⚙️ Run

```bash
git clone https://github.com/card0re/crypto-rate-calculator.git
cd crypto-rate-calculator
export ADMIN_TOKEN=change-me   # protects admin routes
go run .                       # listens on :8081 (override with PORT)
```

## 📡 API

```bash
# live cross-rate with 1% platform fee
curl "http://localhost:8081/api/v1/rate?from=BTC&to=ETH"

# admin: pin a fixed rate for a pair
curl -X POST http://localhost:8081/api/v1/admin/rates \
  -H "X-Admin-Token: change-me" -H "Content-Type: application/json" \
  -d '{"pair":"BTC-ETH","rate":"25.5"}'
```
