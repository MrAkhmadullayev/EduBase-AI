package fileprovider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"edubase-ai/internal/domain"
)

const BytescaleBaseURL = "https://api.bytescale.com"

type BytescaleClient struct {
	apiKey    string
	secretKey string
	accountID string
	httpCli   *http.Client
}

type UploadResponse struct {
	FileURL      string `json:"fileUrl"`
	FileSizeKB   float64 `json:"fileSizeKB"`
	FileName     string `json:"fileName"`
	MIME         string `json:"mime"`
	ThumbnailURL string `json:"thumbnailUrl,omitempty"`
	Width        int    `json:"width,omitempty"`
	Height       int    `json:"height,omitempty"`
}

func NewBytescaleClient() *BytescaleClient {
	return &BytescaleClient{
		apiKey:    os.Getenv("BYTESCALE_API_KEY"),
		secretKey: os.Getenv("BYTESCALE_SECRET_KEY"),
		accountID: os.Getenv("BYTESCALE_ACCOUNT_ID"),
		httpCli: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// UploadFile uploads file to Bytescale and returns file info
func (b *BytescaleClient) UploadFile(ctx context.Context, fileData []byte, fileName string, mimeType string) (*UploadResponse, error) {
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	if _, err := io.Copy(part, bytes.NewReader(fileData)); err != nil {
		return nil, fmt.Errorf("failed to copy file data: %w", err)
	}

	// Add metadata
	if err := writer.WriteField("folderPath", "/chat-attachments"); err != nil {
		return nil, fmt.Errorf("failed to write folder path: %w", err)
	}

	if err := writer.WriteField("saveAsFileName", fileName); err != nil {
		return nil, fmt.Errorf("failed to write save as file name: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close writer: %w", err)
	}

	url := fmt.Sprintf("%s/v2/accounts/%s/uploads/form_data", BytescaleBaseURL, b.accountID)

	req, err := http.NewRequestWithContext(ctx, "POST", url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", b.apiKey))
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := b.httpCli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyData, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("bytescale upload failed (status %d): %s", resp.StatusCode, string(bodyData))
	}

	// Parse response
	respData := struct {
		Files []struct {
			FileURL          string `json:"fileUrl"`
			Size             int64  `json:"size"`
			OriginalFileName string `json:"originalFileName"`
			MIME             string `json:"mime"`
			Width            int    `json:"width"`
			Height           int    `json:"height"`
		} `json:"files"`
	}{}

	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&respData); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(respData.Files) == 0 {
		return nil, fmt.Errorf("no files returned from bytescale")
	}

	fileInfo := respData.Files[0]

	thumbnailURL := ""
	if isImage(mimeType) {
		imgUrl := strings.Replace(fileInfo.FileURL, "/raw/", "/image/", 1)
		thumbnailURL = fmt.Sprintf("%s?h=200&w=200&fit=max", imgUrl)
	}

	return &UploadResponse{
		FileURL:      fileInfo.FileURL,
		FileSizeKB:   float64(fileInfo.Size) / 1024.0,
		FileName:     fileInfo.OriginalFileName,
		MIME:         fileInfo.MIME,
		ThumbnailURL: thumbnailURL,
		Width:        fileInfo.Width,
		Height:       fileInfo.Height,
	}, nil
}

// DeleteFile deletes file from Bytescale
func (b *BytescaleClient) DeleteFile(ctx context.Context, fileURL string) error {
	req, err := http.NewRequestWithContext(ctx, "DELETE", fileURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create delete request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", b.apiKey))

	resp, err := b.httpCli.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("delete failed with status %d", resp.StatusCode)
	}

	return nil
}

func isImage(mimeType string) bool {
	return len(mimeType) > 6 && mimeType[:6] == "image/"
}

func getAttachmentType(mimeType string) domain.AttachmentType {
	if isImage(mimeType) {
		return domain.AttachmentTypeImage
	}
	return domain.AttachmentTypeFile
}
