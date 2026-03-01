package roblox

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	baseURL             = "https://games.roblox.com/v1/games/%s/servers/0"
	reqLimit            = 100 // máximo típico por request; 300 en algunos casos
	sortOrder           = "Desc"
	httpClientTimeout   = 15 * time.Second
)

// ServerEntry representa un servidor devuelto por la API de Roblox (camelCase).
type ServerEntry struct {
	ID         string `json:"id"`
	MaxPlayers int    `json:"maxPlayers"`
	Playing    int    `json:"playing"`
}

// ServersResponse es la respuesta de GET .../servers/0
type ServersResponse struct {
	Data           []ServerEntry `json:"data"`
	NextPageCursor string        `json:"nextPageCursor"`
}

// Client obtiene servidores de la API de Roblox con soporte para proxies.
type Client struct {
	placeID   string
	client    *http.Client
	proxies   []*url.URL
	nextProxy uint32
}

// NewClient crea un cliente. proxies puede ser nil o vacío para usar sin proxy.
func NewClient(placeID string, proxies []*url.URL) *Client {
	return &Client{
		placeID:   placeID,
		client:    &http.Client{Timeout: httpClientTimeout},
		proxies:   proxies,
		nextProxy: 0,
	}
}

// FetchAll obtiene todas las páginas de servidores (respetando cursor) y envía cada lote a fn.
// Si fn devuelve false, se detiene. Usa el proxy actual (round-robin por llamada).
func (c *Client) FetchAll(fn func([]ServerEntry) bool) error {
	u := fmt.Sprintf(baseURL+"?sortOrder=%s&limit=%d", c.placeID, sortOrder, reqLimit)
	cursor := ""
	for {
		reqURL := u
		if cursor != "" {
			reqURL = u + "&cursor=" + url.QueryEscape(cursor)
		}
		req, err := http.NewRequest(http.MethodGet, reqURL, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "Roblox/WinInet")

		client := c.client
		if len(c.proxies) > 0 {
			i := atomic.AddUint32(&c.nextProxy, 1) - 1
			proxyURL := c.proxies[i%uint32(len(c.proxies))]
			client = &http.Client{
				Timeout: httpClientTimeout,
				Transport: &http.Transport{
					Proxy: func(*http.Request) (*url.URL, error) { return proxyURL, nil },
				},
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return err
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			// Rate limit: esperar un poco y reintentar con otro proxy en la siguiente iteración
			time.Sleep(2 * time.Second)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("roblox api status %d: %s", resp.StatusCode, string(body))
		}

		var sr ServersResponse
		if err := json.Unmarshal(body, &sr); err != nil {
			return err
		}
		if len(sr.Data) == 0 {
			break
		}
		if !fn(sr.Data) {
			break
		}
		if sr.NextPageCursor == "" {
			break
		}
		cursor = sr.NextPageCursor
	}
	return nil
}

// ParseProxies convierte una lista de strings (URLs de proxy) en []*url.URL.
// Acepta comma-separated o newline-separated.
func ParseProxies(s string) []*url.URL {
	var out []*url.URL
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' }) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.HasPrefix(part, "http") {
			part = "http://" + part
		}
		u, err := url.Parse(part)
		if err != nil {
			continue
		}
		out = append(out, u)
	}
	return out
}

// MustPlaceID devuelve placeID desde env o default para pruebas.
func MustPlaceID(placeID string) string {
	if placeID == "" {
		panic("PLACE_ID is required")
	}
	if _, err := strconv.ParseUint(placeID, 10, 64); err != nil {
		panic("PLACE_ID must be a numeric Roblox place id")
	}
	return placeID
}
