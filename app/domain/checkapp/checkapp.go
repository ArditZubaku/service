// Package checkapp maintains the app layer api for the check domain.
package checkapp

import (
	"encoding/json"
	"net/http"
)

func liveness(w http.ResponseWriter, r *http.Request) {
	status := struct {
		Status string `json:"status"`
	}{
		Status: "OK",
	}

	//nolint
	json.NewEncoder(w).Encode(status)
}

func readiness(w http.ResponseWriter, r *http.Request) {
	status := struct {
		Status string `json:"status"`
	}{
		Status: "OK",
	}

	//nolint
	json.NewEncoder(w).Encode(status)
}
