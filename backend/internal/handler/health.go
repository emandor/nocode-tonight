package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

type healthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Timestamp string `json:"timestamp"`
}

func Health() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		payload := healthResponse{
			Status:    "ok",
			Service:   "sinergi-air-backend",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		}

		if err := json.NewEncoder(w).Encode(payload); err != nil {
			http.Error(w, "failed to encode health response", http.StatusInternalServerError)
		}
	})
}
