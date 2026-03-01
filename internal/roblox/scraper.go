package roblox

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const scraperTimeout = 15 * time.Second

// scraperServer es el formato que devuelve cada scrapper (id, playing, maxPlayers, ping).
type scraperServer struct {
	ID         string `json:"id"`
	Playing    int    `json:"playing"`
	MaxPlayers int    `json:"maxPlayers"`
	Ping       int    `json:"ping"`
}

// scraperResponse es la respuesta del endpoint /servers de cada scrapper.
type scraperResponse struct {
	OK      bool           `json:"ok"`
	Servers []scraperServer `json:"servers"`
}

// FetchScrapers llama a todas las URLs en paralelo y combina los servidores en []ServerEntry.
// Ignora errores por URL (si uno falla, se usan el resto). Devuelve la unión de todos los que respondieron ok.
func FetchScrapers(urls []string) []ServerEntry {
	if len(urls) == 0 {
		return nil
	}
	client := &http.Client{Timeout: scraperTimeout}
	var mu sync.Mutex
	var all []ServerEntry
	var wg sync.WaitGroup
	for _, u := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			entries := fetchOneScraper(client, url)
			if len(entries) > 0 {
				mu.Lock()
				all = append(all, entries...)
				mu.Unlock()
			}
		}(u)
	}
	wg.Wait()
	return all
}

func fetchOneScraper(client *http.Client, url string) []ServerEntry {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusOK {
		return nil
	}
	var sr scraperResponse
	if err := json.Unmarshal(body, &sr); err != nil || !sr.OK {
		return nil
	}
	out := make([]ServerEntry, 0, len(sr.Servers))
	for _, s := range sr.Servers {
		if s.ID == "" {
			continue
		}
		out = append(out, ServerEntry{
			ID:         s.ID,
			Playing:    s.Playing,
			MaxPlayers: s.MaxPlayers,
		})
	}
	return out
}

// ScraperURLsDefault devuelve las URLs por defecto de los 4 scrapers.
func ScraperURLsDefault() []string {
	return []string{
		"https://rblx-scrapper-1-production.up.railway.app/servers",
		"https://rblx-scrapper-2-production.up.railway.app/servers",
		"https://rblx-scrapper-3-production.up.railway.app/servers",
		"https://rblx-scrapper-4-production.up.railway.app/servers",
	}
}

// FetchScrapersWithLog es como FetchScrapers pero usa fn para loguear errores (opcional).
func FetchScrapersWithLog(urls []string, logErr func(url string, err error)) []ServerEntry {
	if len(urls) == 0 {
		return nil
	}
	client := &http.Client{Timeout: scraperTimeout}
	var mu sync.Mutex
	var all []ServerEntry
	var wg sync.WaitGroup
	for _, u := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			entries, err := fetchOneScraperWithError(client, url)
			if err != nil && logErr != nil {
				logErr(url, err)
			}
			if len(entries) > 0 {
				mu.Lock()
				all = append(all, entries...)
				mu.Unlock()
			}
		}(u)
	}
	wg.Wait()
	return all
}

func fetchOneScraperWithError(client *http.Client, url string) ([]ServerEntry, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	var sr scraperResponse
	if err := json.Unmarshal(body, &sr); err != nil {
		return nil, err
	}
	if !sr.OK {
		return nil, fmt.Errorf("scraper returned ok=false")
	}
	out := make([]ServerEntry, 0, len(sr.Servers))
	for _, s := range sr.Servers {
		if s.ID == "" {
			continue
		}
		out = append(out, ServerEntry{
			ID:         s.ID,
			Playing:    s.Playing,
			MaxPlayers: s.MaxPlayers,
		})
	}
	return out, nil
}
