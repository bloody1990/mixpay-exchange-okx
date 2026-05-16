package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

func main() {
	key := env("MIXPAY_SERVICE_KEY", "dev-exchange-okx-key")
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "mixpay-exchange-okx"})
	})
	mux.HandleFunc("/v1/transfers", xfer("okx", "OKX"))
	mux.HandleFunc("/v1/convert", func(w http.ResponseWriter, r *http.Request) { ok(w, map[string]string{"provider": "okx"}) })
	mux.HandleFunc("/v1/balances/", func(w http.ResponseWriter, r *http.Request) { ok(w, []map[string]string{{"asset": "USDC", "free": "15000"}}) })
	log.Fatal((&http.Server{Addr: ":8080", Handler: wrap(key, mux), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}

func xfer(p, pre string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"status": "submitted", "externalRef": pre + "-" + strings.ToUpper(uuid.New().String()[:8]), "provider": p})
	}
}
func wrap(key string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || r.Header.Get("X-MixPay-Service-Key") == key {
			h.ServeHTTP(w, r)
			return
		}
		http.Error(w, "unauthorized", 401)
	})
}
func ok(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(v)
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
