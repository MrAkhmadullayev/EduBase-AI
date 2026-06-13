package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"edubase-ai/internal/infrastructure/fileprovider"
	"edubase-ai/internal/infrastructure/logger"
)

type FileUploadHandler struct {
	bytescale *fileprovider.BytescaleClient
}

func NewFileUploadHandler() *FileUploadHandler {
	return &FileUploadHandler{
		bytescale: fileprovider.NewBytescaleClient(),
	}
}

type UploadFileRequest struct {
	File     []byte `json:"file"`
	FileName string `json:"fileName"`
	MimeType string `json:"mimeType"`
}

type UploadFileResponse struct {
	FileURL      string    `json:"fileUrl"`
	ThumbnailURL string    `json:"thumbnailUrl,omitempty"`
	FileName     string    `json:"fileName"`
	FileSize     int64     `json:"fileSize"`
	MimeType     string    `json:"mimeType"`
	Analysis     string    `json:"analysis,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
}

// UploadFile handles file uploads
func (h *FileUploadHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger.InfoCtx(ctx, "file upload: received request", nil)

	// Parse multipart form
	if err := r.ParseMultipartForm(50 * 1024 * 1024); err != nil { // 50MB limit
		logger.ErrorCtx(ctx, "file upload: failed to parse form", logger.Fields{"error": err.Error()})
		respondError(w, http.StatusBadRequest, "Failed to parse form")
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		logger.ErrorCtx(ctx, "file upload: no file provided", logger.Fields{"error": err.Error()})
		respondError(w, http.StatusBadRequest, "No file provided")
		return
	}
	defer file.Close()

	// Read file content
	fileData, err := io.ReadAll(file)
	if err != nil {
		logger.ErrorCtx(ctx, "file upload: failed to read file", logger.Fields{"error": err.Error()})
		respondError(w, http.StatusBadRequest, "Failed to read file")
		return
	}

	mimeType := handler.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	logger.InfoCtx(ctx, "file upload: uploading to bytescale", logger.Fields{
		"file_name": handler.Filename,
		"file_size": len(fileData),
		"mime_type": mimeType,
	})

	// Upload to Bytescale
	uploadResp, err := h.bytescale.UploadFile(ctx, fileData, handler.Filename, mimeType)
	if err != nil {
		logger.ErrorCtx(ctx, "file upload: bytescale upload failed", logger.Fields{"error": err.Error()})
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Upload failed: %v", err))
		return
	}

	response := UploadFileResponse{
		FileURL:      uploadResp.FileURL,
		ThumbnailURL: uploadResp.ThumbnailURL,
		FileName:     uploadResp.FileName,
		FileSize:     int64(uploadResp.FileSizeKB * 1024),
		MimeType:     uploadResp.MIME,
		CreatedAt:    time.Now(),
	}

	logger.InfoCtx(ctx, "file upload: successfully uploaded", logger.Fields{
		"file_url": uploadResp.FileURL,
	})

	respondJSON(w, http.StatusOK, response)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
