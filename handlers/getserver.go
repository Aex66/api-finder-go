package handlers

import (
	"net/http"
	"strconv"
	"time"

	"api-finder-go/internal/serverpool"
)

const (
	getServerRetries   = 5
	getServerRetryWait = 400 * time.Millisecond
)

// NewGetServerHandler crea el handler para GET /getserver.
// Devuelve en plain text un job id de Roblox. Si el pool está vacío, reintenta hasta getServerRetries y luego 503.
func NewGetServerHandler(pool *serverpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var jobID string
		var lastSeen time.Time
		var ok bool
		for i := 0; i < getServerRetries; i++ {
			jobID, lastSeen, ok = pool.Get()
			if ok {
				break
			}
			time.Sleep(getServerRetryWait)
		}
		if !ok {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("no servers available"))
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		// TEMPORAL: con ?debug=1 añade "hace X segundos". Para quitar: borra el if y deja solo w.Write([]byte(jobID)).
		if r.URL.Query().Get("debug") == "1" {
			sec := int(time.Since(lastSeen).Seconds())
			w.Write([]byte(jobID + "\nFetched " + strconv.Itoa(sec) + " seconds ago"))
		} else {
			w.Write([]byte(jobID))
		}
	}
}
