package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"api-finder-go/handlers"
	"api-finder-go/internal/roblox"
	"api-finder-go/internal/serverpool"

	"github.com/go-chi/chi/v5"
)

func main() {
	placeID := os.Getenv("PLACE_ID")
	if placeID == "" {
		log.Fatal("PLACE_ID is required")
	}
	placeID = roblox.MustPlaceID(placeID)
	proxies := roblox.ParseProxies(os.Getenv("PROXIES"))
	if len(proxies) > 0 {
		log.Printf("Using %d proxy/proxies for Roblox API", len(proxies))
	}

	pool := serverpool.New(0.99, 3*time.Minute)
	client := roblox.NewClient(placeID, proxies)
	workers := 1
	if n, _ := strconv.Atoi(os.Getenv("GETSERVER_WORKERS")); n > 0 {
		workers = n
	}
	if workers > len(proxies) && len(proxies) > 0 {
		workers = len(proxies)
	}
	if workers < 1 {
		workers = 1
	}
	interval := 45 * time.Second
	if s, _ := strconv.Atoi(os.Getenv("GETSERVER_INTERVAL_SEC")); s > 0 {
		interval = time.Duration(s) * time.Second
	}
	scraperURLs := roblox.ScraperURLsDefault()
	refresher := serverpool.NewRefresher(pool, client, scraperURLs, workers, interval, 90*time.Second)
	refresher.Start()

	// Bootstrap: API de Roblox + los 4 scrapers para llenar el pool antes de aceptar clientes
	go func() {
		_ = client.FetchAll(func(entries []roblox.ServerEntry) bool {
			pool.Merge(entries)
			return true
		})
		scratch := roblox.FetchScrapers(scraperURLs)
		if len(scratch) > 0 {
			pool.Merge(scratch)
		}
		log.Printf("[getserver] bootstrap: pool size %d", pool.Len())
	}()

	r := chi.NewRouter()
	r.Get("/", handleRoot)
	r.Get("/health", handleHealth)
	r.Get("/report", handlers.HandleReport)
	r.Get("/getserver", handlers.NewGetServerHandler(pool))
	r.Get("/stats", handlers.NewStatsHandler(pool, refresher))
	r.Get("/bots", handlers.HandleBots)
	r.Get("/finders", handlers.HandleFinders)
	r.Get("/finders/{id}", handlers.HandleFinderByID)

	addr := ":8080"
	if a := os.Getenv("PORT"); a != "" {
		addr = ":" + a
	}
	log.Printf("Servidor escuchando en http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "API Finder - Backend en Go",
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
