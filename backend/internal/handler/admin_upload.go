package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const defaultUploadMaxBytes int64 = 5 * 1024 * 1024

var allowedUploadContentTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

type adminUploadResponse struct {
	Status      string `json:"status"`
	Message     string `json:"message,omitempty"`
	URL         string `json:"url,omitempty"`
	FileName    string `json:"file_name,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	SizeBytes   int64  `json:"size_bytes,omitempty"`
}

func AdminUpload(authConfig AdminAuthConfig, uploadDir string, maxBytes int64) http.Handler {
	if maxBytes <= 0 {
		maxBytes = defaultUploadMaxBytes
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "method not allowed"})
			return
		}

		if !authorizeAdminRequest(r, authConfig) {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "unauthorized"})
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		if err := r.ParseMultipartForm(maxBytes); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "invalid multipart form or file too large"})
			return
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "file is required"})
			return
		}
		defer file.Close()

		data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "failed to read uploaded file"})
			return
		}
		if len(data) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "uploaded file is empty"})
			return
		}
		if int64(len(data)) > maxBytes {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "uploaded file exceeds size limit"})
			return
		}

		contentType := http.DetectContentType(data)
		ext, ok := allowedUploadContentTypes[contentType]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "unsupported file type"})
			return
		}

		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "failed to prepare upload directory"})
			return
		}

		hash := sha256.Sum256(data)
		fileName := fmt.Sprintf("%s%s", hex.EncodeToString(hash[:]), ext)
		targetPath := filepath.Join(uploadDir, fileName)

		if _, err := os.Stat(targetPath); err != nil {
			if !os.IsNotExist(err) {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "failed to inspect upload target"})
				return
			}

			tempPath := targetPath + ".tmp"
			if writeErr := os.WriteFile(tempPath, data, 0o644); writeErr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "failed to store uploaded file"})
				return
			}
			if renameErr := os.Rename(tempPath, targetPath); renameErr != nil {
				_ = os.Remove(tempPath)
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(adminUploadResponse{Status: "error", Message: "failed to finalize uploaded file"})
				return
			}
		}

		publicURL := "/uploads/" + strings.TrimSpace(fileName)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(adminUploadResponse{
			Status:      "ok",
			URL:         publicURL,
			FileName:    fileName,
			ContentType: contentType,
			SizeBytes:   int64(len(data)),
		})
	})
}
