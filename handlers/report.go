package handlers

import (
	"encoding/json"
	"net/http"
)

// HandleReport responde a GET /report
func HandleReport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"route":   "report",
		"message": "Report endpoint",
	})
}
