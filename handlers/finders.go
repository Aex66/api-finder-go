package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// HandleFinders responde a GET /finders (listado)
func HandleFinders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"route":   "finders",
		"message": "Listado de finders",
		"items":   []interface{}{},
	})
}

// HandleFinderByID responde a GET /finders/:id
// El parámetro id se obtiene de la URL.
func HandleFinderByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"route":   "finders/:id",
		"id":      id,
		"message": "Finder por ID",
	})
}
