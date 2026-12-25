// Package web holds the JSON helpers shared by the HTTP services.
package web

import (
	"encoding/json"
	"log"
	"net/http"
)

const maxBodyBytes = 4 << 10

// ReadJSON parses the request body. On failure it writes the response and returns false.
func ReadJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(into); err != nil {
		Error(w, http.StatusBadRequest, "The request could not be read.")
		return false
	}
	return true
}

func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// Error answers with a message meant for the user.
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

// Fail logs an unexpected error and hides its details from the user.
func Fail(w http.ResponseWriter, action string, err error) {
	log.Printf("[API] Could not %s: %v", action, err)
	Error(w, http.StatusInternalServerError, "Something went wrong. Try again.")
}
