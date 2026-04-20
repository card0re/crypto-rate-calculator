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

## ⚙️ Setup & Installation

1. Clone the repository and navigate to the directory.
2. Install dependencies:
   ```bash
   go mod init [github.com/card0re/crypto-rate-calculator](https://github.com/card0re/crypto-rate-calculator)
   go get [github.com/shopspring/decimal](https://github.com/shopspring/decimal)
   go mod tidy