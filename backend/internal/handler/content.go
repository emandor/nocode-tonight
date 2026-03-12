package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/sinergiairmandiri/water-treatment/backend/internal/store"
)

type listResponse struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type servicesResponse struct {
	listResponse
	Services any `json:"services"`
}

type projectsResponse struct {
	listResponse
	Projects any `json:"projects"`
}

type blogPostsResponse struct {
	listResponse
	Posts any `json:"posts"`
}

type blogPostResponse struct {
	Status string `json:"status"`
	Post   any    `json:"post"`
}

func ListServices(contentStore store.ContentStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
			return
		}

		records, err := contentStore.ListServices(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "failed to fetch services"})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(servicesResponse{
			listResponse: listResponse{Status: "ok", Count: len(records)},
			Services:     records,
		})
	})
}

func ListProjects(contentStore store.ContentStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
			return
		}

		records, err := contentStore.ListProjects(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "failed to fetch projects"})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(projectsResponse{
			listResponse: listResponse{Status: "ok", Count: len(records)},
			Projects:     records,
		})
	})
}

func ListBlogPosts(contentStore store.ContentStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
			return
		}

		records, err := contentStore.ListBlogPosts(r.Context(), 20)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "failed to fetch blog posts"})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(blogPostsResponse{
			listResponse: listResponse{Status: "ok", Count: len(records)},
			Posts:        records,
		})
	})
}

func GetBlogPost(contentStore store.ContentStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
			return
		}

		slug := strings.TrimSpace(r.PathValue("slug"))
		if slug == "" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "invalid slug"})
			return
		}

		record, found, err := contentStore.GetBlogPostBySlug(r.Context(), slug)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "failed to fetch blog post"})
			return
		}
		if !found {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "blog post not found"})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(blogPostResponse{Status: "ok", Post: record})
	})
}
