package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sinergiairmandiri/water-treatment/backend/internal/handler"
	"github.com/sinergiairmandiri/water-treatment/backend/internal/middleware"
	"github.com/sinergiairmandiri/water-treatment/backend/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	dbPath := envOrDefault("BACKEND_DB_PATH", filepath.Join("data", "sam.db"))
	contactStore, err := store.NewSQLiteStore(dbPath)
	if err != nil {
		logger.Error("failed to initialize sqlite store", "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := contactStore.Close(); closeErr != nil {
			logger.Error("failed to close sqlite store", "error", closeErr)
		}
	}()

	mux := http.NewServeMux()
	allowedOrigins := splitCSV(envOrDefault("BACKEND_ALLOWED_ORIGINS", "http://127.0.0.1:4321,http://localhost:4321"))
	tokenTTLMinutes := envOrDefaultInt("BACKEND_JWT_TTL_MINUTES", 120)
	uploadDir := envOrDefault("BACKEND_UPLOAD_DIR", filepath.Join("data", "uploads"))
	uploadMaxBytes := int64(envOrDefaultInt("BACKEND_UPLOAD_MAX_BYTES", 5*1024*1024))
	authConfig := handler.AdminAuthConfig{
		JWTSecret: envOrDefault("BACKEND_JWT_SECRET", "dev-jwt-secret-change-me"),
		Issuer:    envOrDefault("BACKEND_JWT_ISSUER", "sinergi-air-backend"),
		TokenTTL:  time.Duration(tokenTTLMinutes) * time.Minute,
	}
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadDir))))
	mux.Handle("POST /api/admin/login", handler.AdminLogin(contactStore, authConfig))
	mux.Handle("POST /api/admin/upload", handler.AdminUpload(authConfig, uploadDir, uploadMaxBytes))
	mux.Handle("/api/admin/services", handler.AdminManageServices(contactStore, authConfig))
	mux.Handle("/api/admin/projects", handler.AdminManageProjects(contactStore, authConfig))
	mux.Handle("/api/admin/blog", handler.AdminManageBlog(contactStore, authConfig))
	mux.Handle("/api/admin/settings", handler.AdminSettings(contactStore, authConfig))
	mux.Handle("GET /api/health", handler.Health())
	mux.Handle("POST /api/contact", handler.ContactSubmit(contactStore))
	mux.Handle("GET /api/admin/contacts", handler.AdminListContacts(contactStore, authConfig))
	mux.Handle("GET /api/services", handler.ListServices(contactStore))
	mux.Handle("GET /api/projects", handler.ListProjects(contactStore))
	mux.Handle("GET /api/blog", handler.ListBlogPosts(contactStore))
	mux.Handle("GET /api/blog/{slug}", handler.GetBlogPost(contactStore))

	addr := envOrDefault("BACKEND_ADDR", ":8080")

	server := &http.Server{
		Addr: addr,
		Handler: middleware.RequestLogging(logger)(
			middleware.SecurityHeaders(
				middleware.AdminCrossOriginGuard(allowedOrigins,
					middleware.CORS(allowedOrigins, mux),
				),
			),
		),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server starting", "addr", addr)
		errCh <- server.ListenAndServe()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
		logger.Info("server exited", "error", fmt.Sprint(err))
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		if closeErr := server.Close(); closeErr != nil {
			logger.Error("forced close failed", "error", closeErr)
		}
	}

	logger.Info("server stopped")
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envOrDefaultInt(key string, fallback int) int {
	value := envOrDefault(key, "")
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}
