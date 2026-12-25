package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"nexus-feed/backend/pkg/alerts"
	"nexus-feed/backend/pkg/auth"
	"nexus-feed/backend/pkg/candles"
	"nexus-feed/backend/pkg/conflation"
	"nexus-feed/backend/pkg/database"
	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/ingestion"
	"nexus-feed/backend/pkg/preferences"
	"nexus-feed/backend/pkg/stream"
	"nexus-feed/backend/pkg/types"
	"nexus-feed/backend/pkg/web"
)

// takerFee reads a fee in basis points from the environment and returns it as a fraction.
func takerFee(envName string, defaultBps float64) float64 {
	bps := defaultBps
	if raw := os.Getenv(envName); raw != "" {
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil || !(parsed >= 0 && parsed < 10000) {
			log.Fatalf("[Config] %s must be a number of basis points from 0 to 9999, got %q", envName, raw)
		}
		bps = parsed
	}
	return bps / 10000
}

func main() {
	log.Println("==========================================================")
	log.Println("  ⚡ NEXUS-FEED: High-Frequency Cross-Exchange Market Engine")
	log.Println("==========================================================")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Initialize WebSocket Hub
	wsHub := stream.NewHub()
	go wsHub.Run(ctx)
	log.Println("[Stream] WebSocket Hub initialized and running.")

	// 2. Initialize Conflation Engine (50ms / 20 FPS flush interval)
	conflator := conflation.NewConflator(50*time.Millisecond, wsHub.HandleConflatedBatch)
	go conflator.Start(ctx)
	log.Println("[Conflation] Conflation Engine active (50ms / 20 FPS flush interval).")

	// 3. Choose the markets and the fees used for visitors
	symbols := []string{"BTC-USDT", "ETH-USDT", "SOL-USDT"}
	fees := engine.TakerFees{
		"binance":  takerFee("BINANCE_TAKER_FEE_BPS", 10),
		"coinbase": takerFee("COINBASE_TAKER_FEE_BPS", 60),
	}

	// 4. Prepare accounts. They connect later, so market data never waits for the database
	db, err := database.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("[Database] %v", err)
	}
	accounts, err := auth.New(db)
	if err != nil {
		log.Fatalf("[Auth] %v", err)
	}
	userPreferences := preferences.New(db, symbols, fees)
	userAlerts := alerts.New(db, symbols, userPreferences)

	// 5. Initialize Engine Dispatcher with 64K queue
	dispatcher := engine.NewDispatcher(65536, fees, func(book types.ConsolidatedBook, arb *types.ArbitrageOpportunity) {
		conflator.Push(book, arb)
		userAlerts.Check(book)
	})
	go dispatcher.Start(ctx)
	log.Println("[Engine] Dispatcher and Consolidated SkipList Books active.")

	// 6. Start live exchange feeds
	binanceAdapter := ingestion.NewBinanceAdapter(symbols, dispatcher, conflator.PushTrade)
	coinbaseAdapter := ingestion.NewCoinbaseAdapter(symbols, dispatcher, conflator.PushTrade)

	go binanceAdapter.Start(ctx)
	go coinbaseAdapter.Start(ctx)
	log.Printf("[Ingestion] Live feeds active for Binance & Coinbase. Symbols: %v\n", symbols)

	// 7. Connect to the database in the background
	databaseDone := make(chan struct{})
	go func() {
		defer close(databaseDone)
		db.Run(ctx, func(ctx context.Context) {
			go accounts.Run(ctx)
			userAlerts.Run(ctx)
		})
	}()

	// 8. Configure HTTP & WebSocket routes
	mux := http.NewServeMux()
	mux.Handle("/api/auth/", accounts)
	mux.Handle("GET /api/me/preferences", accounts.RequireUser(userPreferences.Get))
	mux.Handle("PUT /api/me/preferences", accounts.RequireUser(userPreferences.Put))
	mux.Handle("GET /api/me/alerts", accounts.RequireUser(userAlerts.List))
	mux.Handle("POST /api/me/alerts", accounts.RequireUser(userAlerts.Create))
	mux.Handle("DELETE /api/me/alerts/{id}", accounts.RequireUser(userAlerts.Delete))
	mux.Handle("GET /api/candles", candles.New(symbols))
	mux.HandleFunc("GET /api/trades", func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, http.StatusOK, wsHub.RecentTrades(r.URL.Query().Get("symbol")))
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		wsHub.ServeWS(w, r)
	})

	// Loader.io domain verification
	loaderVerification := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("loaderio-07d7114154811d522ccb87b78f736542"))
	}
	mux.HandleFunc("/loaderio-07d7114154811d522ccb87b78f736542.txt", loaderVerification)
	mux.HandleFunc("/loaderio-07d7114154811d522ccb87b78f736542/", loaderVerification)
	mux.HandleFunc("/loaderio-07d7114154811d522ccb87b78f736542", loaderVerification)

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"system": "nexus-feed",
		})
	})

	mux.HandleFunc("/api/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		engineMetrics := dispatcher.GetMetrics()
		inputs, outputs, arbs, ratio := conflator.GetMetrics()

		feeds := []types.FeedHealth{binanceAdapter.Health(), coinbaseAdapter.Health()}
		for i := range feeds {
			feeds[i].LatencyStats = dispatcher.ExchangeLatency(feeds[i].Exchange)
		}

		metricsPayload := map[string]interface{}{
			"feeds":  feeds,
			"engine": engineMetrics,
			"conflation": map[string]interface{}{
				"raw_inputs_received": inputs,
				"conflated_outputs":   outputs,
				"arbitrage_events":    arbs,
				"compression_ratio":   ratio,
			},
			"stream": map[string]interface{}{
				"active_ws_clients": wsHub.GetActiveClients(),
			},
			"active_symbols": dispatcher.GetActiveSymbols(),
			"timestamp":      time.Now().UnixNano() / 1000,
		}

		json.NewEncoder(w).Encode(metricsPayload)
	})

	mux.HandleFunc("/api/book", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		symbol := r.URL.Query().Get("symbol")
		if symbol == "" {
			symbol = "BTC-USDT"
		}

		book, exists := dispatcher.GetBook(symbol)
		if !exists {
			http.Error(w, fmt.Sprintf("Symbol %s not found", symbol), http.StatusNotFound)
			return
		}

		snapshot := book.GetSnapshot(50)
		json.NewEncoder(w).Encode(snapshot)
	})

	// Global CORS handler
	corsHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Market data is public to every site, but accounts are not.
		if strings.HasPrefix(r.URL.Path, "/api/auth/") || strings.HasPrefix(r.URL.Path, "/api/me/") {
			mux.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "*")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		mux.ServeHTTP(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	server := &http.Server{
		Addr:    port,
		Handler: corsHandler,
	}

	go func() {
		log.Printf("[Server] HTTP & WebSocket Server listening on http://localhost%s\n", port)
		log.Printf("         - WebSocket Endpoint: ws://localhost%s/ws\n", port)
		log.Printf("         - Telemetry Metrics:  http://localhost%s/api/metrics\n", port)
		log.Printf("         - Health Check:       http://localhost%s/api/health\n", port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[Server] HTTP server listen error: %v\n", err)
		}
	}()

	// Graceful shutdown handling
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	log.Println("\n[Server] Shutdown signal received. Gracefully terminating all components...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	// Finish open requests before stopping the parts they use.
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("[Server] Server forced to shutdown: %v\n", err)
	}
	cancel()
	<-databaseDone

	log.Println("[Server] Nexus-Feed shutdown complete. Bye!")
}
