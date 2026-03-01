package handlers

import (
	"encoding/json"
	"net/http"
)

// HandleBots responde a GET /bots?token=value
// El parámetro token se obtiene de la query string.
func HandleBots(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"route":  "bots",
		"token":  token,
		"message": "Bots endpoint",
	})
}
