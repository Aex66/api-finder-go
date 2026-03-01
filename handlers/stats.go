package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"api-finder-go/internal/serverpool"
)

// statsResponse es la respuesta JSON del endpoint /stats.
type statsResponse struct {
	Pool struct {
		Size        int   `json:"size"`
		StaleAfterS int64 `json:"stale_after_seconds"`
	} `json:"pool"`
	Refresher struct {
		Workers            int    `json:"workers"`
		IntervalS          int64  `json:"interval_seconds"`
		PruneEveryS        int64  `json:"prune_every_seconds"`
		LastRefreshAt      string `json:"last_refresh_at"`       // ISO8601 o vacío si nunca
		NextRefreshInS     int64  `json:"next_refresh_in_seconds"`
		NextRefreshInHuman string `json:"next_refresh_in_human"`
	} `json:"refresher"`
}

// NewStatsHandler crea el handler para GET /stats.
func NewStatsHandler(pool *serverpool.Pool, refresher *serverpool.Refresher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		st := refresher.Stats()
		resp := statsResponse{}
		resp.Pool.Size = pool.Len()
		resp.Pool.StaleAfterS = int64(pool.StaleAfter().Seconds())
		resp.Refresher.Workers = st.Workers
		resp.Refresher.IntervalS = int64(st.Interval.Seconds())
		resp.Refresher.PruneEveryS = int64(st.PruneEvery.Seconds())
		if st.LastRefresh.IsZero() {
			resp.Refresher.LastRefreshAt = ""
		} else {
			resp.Refresher.LastRefreshAt = st.LastRefresh.UTC().Format(time.RFC3339)
		}
		resp.Refresher.NextRefreshInS = int64(st.NextRefreshIn.Seconds())
		resp.Refresher.NextRefreshInHuman = st.NextRefreshIn.Round(time.Second).String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}
}
