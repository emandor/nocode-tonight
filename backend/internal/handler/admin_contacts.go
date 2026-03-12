package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/sinergiairmandiri/water-treatment/backend/internal/store"
)

type adminContactsResponse struct {
	Status   string `json:"status"`
	Count    int    `json:"count"`
	Contacts any    `json:"contacts"`
}

func AdminListContacts(contactStore store.ContactStore, authConfig AdminAuthConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
			return
		}

		if !authorizeAdminRequest(r, authConfig) {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "unauthorized"})
			return
		}

		limit := 50
		if limitText := strings.TrimSpace(r.URL.Query().Get("limit")); limitText != "" {
			parsed, err := strconv.Atoi(limitText)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "invalid limit"})
				return
			}
			limit = parsed
		}

		records, err := contactStore.ListContacts(r.Context(), limit)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "failed to fetch contacts"})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(adminContactsResponse{
			Status:   "ok",
			Count:    len(records),
			Contacts: records,
		})
	})
}
