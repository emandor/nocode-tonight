package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/sinergiairmandiri/water-treatment/backend/internal/model"
	"github.com/sinergiairmandiri/water-treatment/backend/internal/store"
)

type adminListResponse struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type adminServicesResponse struct {
	adminListResponse
	Services any    `json:"services,omitempty"`
	Service  any    `json:"service,omitempty"`
	Message  string `json:"message,omitempty"`
}

type adminProjectsResponse struct {
	adminListResponse
	Projects any    `json:"projects,omitempty"`
	Project  any    `json:"project,omitempty"`
	Message  string `json:"message,omitempty"`
}

type adminBlogResponse struct {
	adminListResponse
	Posts   any    `json:"posts,omitempty"`
	Post    any    `json:"post,omitempty"`
	Message string `json:"message,omitempty"`
}

type adminSettingsResponse struct {
	Status   string            `json:"status"`
	Settings map[string]string `json:"settings,omitempty"`
	Message  string            `json:"message,omitempty"`
}

type adminDeleteRequest struct {
	ID int64 `json:"id"`
}

type adminSettingsUpdateRequest struct {
	Settings map[string]string `json:"settings"`
}

func AdminManageServices(contentStore store.AdminContentStore, authConfig AdminAuthConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if !authorizeAdminRequest(r, authConfig) {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "unauthorized"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			records, err := contentStore.ListServices(r.Context())
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: "failed to fetch services", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminServicesResponse{adminListResponse: adminListResponse{Status: "ok", Count: len(records)}, Services: records})
		case http.MethodPost:
			var payload model.ServiceRecord
			if err := decodeJSONBody(r, &payload); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: "invalid request body", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if validationMessage := validateServicePayload(payload, false); validationMessage != "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: validationMessage, adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			record, err := contentStore.CreateService(r.Context(), payload)
			if err != nil {
				writeCRUDStoreError(w, "failed to create service", err)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(adminServicesResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}, Service: record})
		case http.MethodPut:
			var payload model.ServiceRecord
			if err := decodeJSONBody(r, &payload); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: "invalid request body", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if validationMessage := validateServicePayload(payload, true); validationMessage != "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: validationMessage, adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			updated, err := contentStore.UpdateService(r.Context(), payload)
			if err != nil {
				writeCRUDStoreError(w, "failed to update service", err)
				return
			}
			if !updated {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: "service not found", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminServicesResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}, Service: payload})
		case http.MethodDelete:
			id, ok := parseDeleteID(r)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: "id is required", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			deleted, err := contentStore.DeleteService(r.Context(), id)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: "failed to delete service", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if !deleted {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(adminServicesResponse{Message: "service not found", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminServicesResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
		}
	})
}

func AdminManageProjects(contentStore store.AdminContentStore, authConfig AdminAuthConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if !authorizeAdminRequest(r, authConfig) {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "unauthorized"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			records, err := contentStore.ListProjects(r.Context())
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: "failed to fetch projects", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminProjectsResponse{adminListResponse: adminListResponse{Status: "ok", Count: len(records)}, Projects: records})
		case http.MethodPost:
			var payload model.ProjectRecord
			if err := decodeJSONBody(r, &payload); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: "invalid request body", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if validationMessage := validateProjectPayload(payload, false); validationMessage != "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: validationMessage, adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			record, err := contentStore.CreateProject(r.Context(), payload)
			if err != nil {
				writeCRUDStoreError(w, "failed to create project", err)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(adminProjectsResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}, Project: record})
		case http.MethodPut:
			var payload model.ProjectRecord
			if err := decodeJSONBody(r, &payload); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: "invalid request body", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if validationMessage := validateProjectPayload(payload, true); validationMessage != "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: validationMessage, adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			updated, err := contentStore.UpdateProject(r.Context(), payload)
			if err != nil {
				writeCRUDStoreError(w, "failed to update project", err)
				return
			}
			if !updated {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: "project not found", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminProjectsResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}, Project: payload})
		case http.MethodDelete:
			id, ok := parseDeleteID(r)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: "id is required", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			deleted, err := contentStore.DeleteProject(r.Context(), id)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: "failed to delete project", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if !deleted {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(adminProjectsResponse{Message: "project not found", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminProjectsResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
		}
	})
}

func AdminManageBlog(contentStore store.AdminContentStore, authConfig AdminAuthConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if !authorizeAdminRequest(r, authConfig) {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "unauthorized"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			records, err := contentStore.ListBlogPosts(r.Context(), 100)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: "failed to fetch blog posts", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminBlogResponse{adminListResponse: adminListResponse{Status: "ok", Count: len(records)}, Posts: records})
		case http.MethodPost:
			var payload model.BlogPostRecord
			if err := decodeJSONBody(r, &payload); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: "invalid request body", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if validationMessage := validateBlogPayload(payload, false); validationMessage != "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: validationMessage, adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			record, err := contentStore.CreateBlogPost(r.Context(), payload)
			if err != nil {
				writeCRUDStoreError(w, "failed to create blog post", err)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(adminBlogResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}, Post: record})
		case http.MethodPut:
			var payload model.BlogPostRecord
			if err := decodeJSONBody(r, &payload); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: "invalid request body", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if validationMessage := validateBlogPayload(payload, true); validationMessage != "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: validationMessage, adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			updated, err := contentStore.UpdateBlogPost(r.Context(), payload)
			if err != nil {
				writeCRUDStoreError(w, "failed to update blog post", err)
				return
			}
			if !updated {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: "blog post not found", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminBlogResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}, Post: payload})
		case http.MethodDelete:
			id, ok := parseDeleteID(r)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: "id is required", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			deleted, err := contentStore.DeleteBlogPost(r.Context(), id)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: "failed to delete blog post", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			if !deleted {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(adminBlogResponse{Message: "blog post not found", adminListResponse: adminListResponse{Status: "error"}})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminBlogResponse{adminListResponse: adminListResponse{Status: "ok", Count: 1}})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
		}
	})
}

func AdminSettings(contentStore store.AdminContentStore, authConfig AdminAuthConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if !authorizeAdminRequest(r, authConfig) {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "unauthorized"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			records, err := contentStore.ListSettings(r.Context())
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminSettingsResponse{Status: "error", Message: "failed to fetch settings"})
				return
			}

			settings := make(map[string]string, len(records))
			for _, record := range records {
				settings[record.Key] = record.Value
			}

			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminSettingsResponse{Status: "ok", Settings: settings})
		case http.MethodPut:
			var payload adminSettingsUpdateRequest
			if err := decodeJSONBody(r, &payload); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminSettingsResponse{Status: "error", Message: "invalid request body"})
				return
			}
			if len(payload.Settings) == 0 {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(adminSettingsResponse{Status: "error", Message: "settings are required"})
				return
			}

			if err := contentStore.UpsertSettings(r.Context(), payload.Settings); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminSettingsResponse{Status: "error", Message: "failed to update settings"})
				return
			}

			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(adminSettingsResponse{Status: "ok", Settings: payload.Settings})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: "method not allowed"})
		}
	})
}

func decodeJSONBody(r *http.Request, target any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}

	return nil
}

func validateServicePayload(payload model.ServiceRecord, requireID bool) string {
	if requireID && payload.ID <= 0 {
		return "id is required"
	}
	if strings.TrimSpace(payload.Slug) == "" {
		return "slug is required"
	}
	if strings.TrimSpace(payload.Name) == "" {
		return "name is required"
	}
	if strings.TrimSpace(payload.Summary) == "" {
		return "summary is required"
	}
	if strings.TrimSpace(payload.Details) == "" {
		return "details are required"
	}
	return ""
}

func validateProjectPayload(payload model.ProjectRecord, requireID bool) string {
	if requireID && payload.ID <= 0 {
		return "id is required"
	}
	if strings.TrimSpace(payload.Slug) == "" {
		return "slug is required"
	}
	if strings.TrimSpace(payload.Name) == "" {
		return "name is required"
	}
	if strings.TrimSpace(payload.Location) == "" {
		return "location is required"
	}
	if strings.TrimSpace(payload.Capacity) == "" {
		return "capacity is required"
	}
	if payload.Year <= 0 {
		return "year must be greater than 0"
	}
	if strings.TrimSpace(payload.Category) == "" {
		return "category is required"
	}
	if strings.TrimSpace(payload.Summary) == "" {
		return "summary is required"
	}
	return ""
}

func validateBlogPayload(payload model.BlogPostRecord, requireID bool) string {
	if requireID && payload.ID <= 0 {
		return "id is required"
	}
	if strings.TrimSpace(payload.Slug) == "" {
		return "slug is required"
	}
	if strings.TrimSpace(payload.Title) == "" {
		return "title is required"
	}
	if strings.TrimSpace(payload.Excerpt) == "" {
		return "excerpt is required"
	}
	if strings.TrimSpace(payload.Content) == "" {
		return "content is required"
	}
	if strings.TrimSpace(payload.PublishedAt) == "" {
		return "published_at is required"
	}
	return ""
}

func parseDeleteID(r *http.Request) (int64, bool) {
	if queryID := strings.TrimSpace(r.URL.Query().Get("id")); queryID != "" {
		id, err := strconv.ParseInt(queryID, 10, 64)
		if err == nil && id > 0 {
			return id, true
		}
	}

	var payload adminDeleteRequest
	if err := decodeJSONBody(r, &payload); err != nil {
		return 0, false
	}
	if payload.ID <= 0 {
		return 0, false
	}

	return payload.ID, true
}

func writeCRUDStoreError(w http.ResponseWriter, message string, err error) {
	status := http.StatusInternalServerError
	if strings.Contains(err.Error(), "UNIQUE constraint failed") {
		status = http.StatusConflict
	}

	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(contactResponse{Status: "error", Message: message})
}
