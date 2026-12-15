package handler

import (
	"encoding/json"
	"net/http"
)

// writeJSON : Serialize payload into JSON & write HTTP response with status code
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// writeError : Return a standardized JSON error message with the given HTTP status code
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
