package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/sinergiairmandiri/water-treatment/backend/internal/model"
	"github.com/sinergiairmandiri/water-treatment/backend/internal/store"
)

type contactResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type requestLimiter struct {
	mu      sync.Mutex
	history map[string][]time.Time
	window  time.Duration
	limit   int
}

func newRequestLimiter(limit int, window time.Duration) *requestLimiter {
	return &requestLimiter{
		history: make(map[string][]time.Time),
		window:  window,
		limit:   limit,
	}
}

func (r *requestLimiter) Allow(ip string) bool {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()

	entries := r.history[ip]
	valid := entries[:0]
	for _, t := range entries {
		if now.Sub(t) <= r.window {
			valid = append(valid, t)
		}
	}

	if len(valid) >= r.limit {
		r.history[ip] = valid
		return false
	}

	r.history[ip] = append(valid, now)
	return true
}

func ContactSubmit(contactStore store.ContactStore) http.Handler {
	limiter := newRequestLimiter(5, time.Minute)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
			return
		}

		ip := clientIP(r)
		if !limiter.Allow(ip) {
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "too many requests"})
			return
		}

		defer r.Body.Close()

		var payload model.ContactSubmission
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "invalid request body"})
			return
		}

		payload.Normalize()
		if err := payload.Validate(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: err.Error()})
			return
		}

		if err := contactStore.SaveContact(r.Context(), payload); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			message := "failed to save contact"
			if errors.Is(err, net.ErrClosed) {
				message = "service unavailable"
			}
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: message})
			return
		}

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(contactResponse{Status: "ok", Message: "contact submitted"})
	})
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		for _, part := range splitAndTrim(forwarded, ',') {
			if part != "" {
				return part
			}
		}
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return ip
	}

	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}

	return fmt.Sprintf("unknown-%d", time.Now().UnixNano())
}

func splitAndTrim(input string, sep rune) []string {
	out := make([]string, 0, 4)
	current := make([]rune, 0, len(input))
	flush := func() {
		if len(current) == 0 {
			out = append(out, "")
			return
		}
		start := 0
		end := len(current)
		for start < end && (current[start] == ' ' || current[start] == '\t') {
			start++
		}
		for end > start && (current[end-1] == ' ' || current[end-1] == '\t') {
			end--
		}
		out = append(out, string(current[start:end]))
		current = current[:0]
	}

	for _, r := range input {
		if r == sep {
			flush()
			continue
		}
		current = append(current, r)
	}
	flush()

	return out
}
