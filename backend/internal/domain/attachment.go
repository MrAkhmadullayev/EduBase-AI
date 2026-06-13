package domain

import "time"

type AttachmentType string

const (
	AttachmentTypeImage AttachmentType = "image"
	AttachmentTypeFile  AttachmentType = "file"
)

type Attachment struct {
	ID           string         `json:"id"`
	MessageID    string         `json:"messageId"`
	Type         AttachmentType `json:"type"`
	FileName     string         `json:"fileName"`
	FileSize     int64          `json:"fileSize"`
	MimeType     string         `json:"mimeType"`
	BytescaleURL string         `json:"bytescaleUrl"`
	ThumbnailURL string         `json:"thumbnailUrl,omitempty"`
	Analysis     string         `json:"analysis,omitempty"`
	CreatedAt    time.Time      `json:"createdAt"`
}
