package ai

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/infrastructure/logger"
	"edubase-ai/internal/usecase"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
)

type BedrockClient struct{}

func NewBedrockClient() *BedrockClient {
	return &BedrockClient{}
}

func (c *BedrockClient) StreamChat(
	ctx context.Context,
	settings usecase.AISettings,
	messages []usecase.AIMessage,
	onEvent func(usecase.AIStreamEvent) error,
) error {
	logger.InfoCtx(ctx, "bedrock: starting stream chat", logger.Fields{
		"model_id":      settings.ModelID,
		"region":        settings.AWSRegion,
		"message_count": len(messages),
	})
	
	cfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(settings.AWSRegion),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			settings.AWSAccessKeyID,
			settings.AWSSecretAccessKey,
			"",
		)),
	)
	if err != nil {
		logger.ErrorCtx(ctx, "bedrock: failed to load config", logger.Fields{"error": err.Error()})
		return err
	}

	payload, err := anthropicPayload(settings, messages)
	if err != nil {
		logger.ErrorCtx(ctx, "bedrock: failed to create payload", logger.Fields{"error": err.Error()})
		return err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		logger.ErrorCtx(ctx, "bedrock: failed to marshal payload", logger.Fields{"error": err.Error()})
		return err
	}

	logger.DebugCtx(ctx, "bedrock: invoking model", logger.Fields{
		"model_id":    settings.ModelID,
		"payload_len": len(body),
	})

	client := bedrockruntime.NewFromConfig(cfg)
	resp, err := client.InvokeModelWithResponseStream(ctx, &bedrockruntime.InvokeModelWithResponseStreamInput{
		ModelId:     aws.String(settings.ModelID),
		ContentType: aws.String("application/json"),
		Accept:      aws.String("application/json"),
		Body:        body,
	})
	if err != nil {
		logger.ErrorCtx(ctx, "bedrock: model invocation failed", logger.Fields{
			"model_id": settings.ModelID,
			"error":    err.Error(),
		})
		return err
	}

	stream := resp.GetStream()
	defer stream.Close()

	chunkCount := 0
	for event := range stream.Events() {
		switch typed := event.(type) {
		case *types.ResponseStreamMemberChunk:
			chunkCount++
			if err := handleAnthropicStreamChunk(typed.Value.Bytes, onEvent); err != nil {
				logger.ErrorCtx(ctx, "bedrock: failed to handle chunk", logger.Fields{
					"chunk_num": chunkCount,
					"error":     err.Error(),
				})
				return err
			}
		default:
			logger.WarningCtx(ctx, "bedrock: unsupported stream event", logger.Fields{
				"event_type": fmt.Sprintf("%T", typed),
			})
			return fmt.Errorf("unsupported bedrock stream event: %T", typed)
		}
	}
	if err := stream.Err(); err != nil {
		logger.ErrorCtx(ctx, "bedrock: stream error", logger.Fields{
			"chunk_count": chunkCount,
			"error":       err.Error(),
		})
		return err
	}
	
	logger.InfoCtx(ctx, "bedrock: stream chat completed", logger.Fields{
		"model_id":    settings.ModelID,
		"chunk_count": chunkCount,
	})
	return nil
}

type anthropicContent struct {
	Type      string `json:"type"`
	Text      string `json:"text,omitempty"`
	Source    *struct {
		Type      string `json:"type"` // "base64"
		MediaType string `json:"media_type"`
		Data      string `json:"data"`
	} `json:"source,omitempty"`
}

type anthropicMessage struct {
	Role    string             `json:"role"`
	Content []anthropicContent `json:"content"`
}

type anthropicRequest struct {
	AnthropicVersion string             `json:"anthropic_version"`
	MaxTokens        int                `json:"max_tokens"`
	Temperature      float64            `json:"temperature"`
	System           string             `json:"system,omitempty"`
	Messages         []anthropicMessage `json:"messages"`
}

func anthropicPayload(settings usecase.AISettings, messages []usecase.AIMessage) (anthropicRequest, error) {
	req := anthropicRequest{
		AnthropicVersion: "bedrock-2023-05-31",
		MaxTokens:        settings.MaxTokens,
		Temperature:      settings.Temperature,
		Messages:         make([]anthropicMessage, 0, len(messages)),
	}

	for _, message := range messages {
		switch message.Role {
		case domain.MessageRoleSystem:
			if req.System == "" {
				req.System = message.Content
			} else {
				req.System += "\n\n" + message.Content
			}
		case domain.MessageRoleUser, domain.MessageRoleAssistant:
			contents := make([]anthropicContent, 0, len(message.Attachments)+1)
			
			// Add attachments (images and files)
			for _, attachment := range message.Attachments {
				if attachment.BytescaleURL == "" {
					continue
				}

				if attachment.Type == domain.AttachmentTypeImage {
					b64, mimeType, err := downloadImageBase64(attachment.BytescaleURL)
					if err != nil {
						return anthropicRequest{}, fmt.Errorf("failed to download image %s: %w", attachment.FileName, err)
					}
					contents = append(contents, anthropicContent{
						Type: "image",
						Source: &struct {
							Type      string `json:"type"`
							MediaType string `json:"media_type"`
							Data      string `json:"data"`
						}{
							Type:      "base64",
							MediaType: mimeType,
							Data:      b64,
						},
					})
				} else if attachment.Type == domain.AttachmentTypeFile {
					fileData, err := downloadFileBytes(attachment.BytescaleURL)
					if err != nil {
						return anthropicRequest{}, fmt.Errorf("failed to download file %s: %w", attachment.FileName, err)
					}

					// PDF Documents
					if strings.Contains(attachment.MimeType, "pdf") || strings.HasSuffix(strings.ToLower(attachment.FileName), ".pdf") {
						contents = append(contents, anthropicContent{
							Type: "document",
							Source: &struct {
								Type      string `json:"type"`
								MediaType string `json:"media_type"`
								Data      string `json:"data"`
							}{
								Type:      "base64",
								MediaType: "application/pdf",
								Data:      base64.StdEncoding.EncodeToString(fileData),
							},
						})
					} else if strings.Contains(attachment.MimeType, "officedocument.wordprocessingml.document") || strings.HasSuffix(strings.ToLower(attachment.FileName), ".docx") {
						// DOCX Documents
						text, err := extractTextFromDocx(fileData)
						if err != nil {
							return anthropicRequest{}, fmt.Errorf("failed to extract DOCX %s: %w", attachment.FileName, err)
						}
						contents = append(contents, anthropicContent{
							Type: "text",
							Text: fmt.Sprintf("<document fileName=\"%s\">\n%s\n</document>", attachment.FileName, text),
						})
					} else {
						// Other text files (CSV, TXT, JSON, etc.)
						contents = append(contents, anthropicContent{
							Type: "text",
							Text: fmt.Sprintf("<document fileName=\"%s\">\n%s\n</document>", attachment.FileName, string(fileData)),
						})
					}
				}
			}
			
			// Add text content
			if message.Content != "" {
				contents = append(contents, anthropicContent{
					Type: "text",
					Text: message.Content,
				})
			}
			
			// Ensure at least one content block
			if len(contents) == 0 {
				contents = append(contents, anthropicContent{
					Type: "text",
					Text: " ",
				})
			}

			req.Messages = append(req.Messages, anthropicMessage{
				Role:    string(message.Role),
				Content: contents,
			})
		default:
			return anthropicRequest{}, fmt.Errorf("%w: unsupported message role", domain.ErrInvalidInput)
		}
	}
	if len(req.Messages) == 0 {
		return anthropicRequest{}, domain.ErrInvalidInput
	}
	return req, nil
}

func downloadImageBase64(urlStr string) (string, string, error) {
	// Add parameters to resize image to prevent exceeding Bedrock's 5MB limit
	// Bytescale requires /image/ path instead of /raw/ for transformations to apply
	urlStr = strings.Replace(urlStr, "/raw/", "/image/", 1)
	
	u, err := url.Parse(urlStr)
	if err == nil {
		q := u.Query()
		q.Set("w", "1600")
		q.Set("h", "1600")
		q.Set("fit", "max")
		q.Set("q", "80")
		u.RawQuery = q.Encode()
		urlStr = u.String()
	}

	resp, err := http.Get(urlStr)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("status code %d", resp.StatusCode)
	}
	
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}
	
	mimeType := http.DetectContentType(data)
	return base64.StdEncoding.EncodeToString(data), mimeType, nil
}

func downloadFileBytes(urlStr string) ([]byte, error) {
	resp, err := http.Get(urlStr)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func extractTextFromDocx(data []byte) (string, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}

	var docXML []byte
	for _, f := range reader.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			docXML, err = io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return "", err
			}
			break
		}
	}

	if len(docXML) == 0 {
		return "", fmt.Errorf("word/document.xml not found")
	}

	var result strings.Builder
	decoder := xml.NewDecoder(bytes.NewReader(docXML))
	for {
		t, err := decoder.Token()
		if t == nil || err != nil {
			break
		}
		switch se := t.(type) {
		case xml.StartElement:
			if se.Name.Local == "p" {
				result.WriteString("\n")
			}
		case xml.CharData:
			result.Write(se)
		}
	}
	return strings.TrimSpace(result.String()), nil
}

func handleAnthropicStreamChunk(raw []byte, onEvent func(usecase.AIStreamEvent) error) error {
	var envelope struct {
		Type  string `json:"type"`
		Delta struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
		Message struct {
			Usage struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
			} `json:"usage"`
		} `json:"message"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		logger.Error("bedrock: failed to unmarshal chunk", logger.Fields{
			"error": err.Error(),
		})
		return err
	}

	switch envelope.Type {
	case "message_start":
		logger.Debug("bedrock: message started", logger.Fields{
			"input_tokens":  envelope.Message.Usage.InputTokens,
			"output_tokens": envelope.Message.Usage.OutputTokens,
		})
		return onEvent(usecase.AIStreamEvent{Usage: domain.TokenUsage{
			InputTokens:  envelope.Message.Usage.InputTokens,
			OutputTokens: envelope.Message.Usage.OutputTokens,
		}})
	case "content_block_delta":
		if envelope.Delta.Text == "" {
			return nil
		}
		logger.Debug("bedrock: content delta", logger.Fields{
			"text_len": len(envelope.Delta.Text),
		})
		return onEvent(usecase.AIStreamEvent{Delta: envelope.Delta.Text})
	case "message_delta":
		logger.Debug("bedrock: message delta", logger.Fields{
			"input_tokens":  envelope.Usage.InputTokens,
			"output_tokens": envelope.Usage.OutputTokens,
		})
		return onEvent(usecase.AIStreamEvent{Usage: domain.TokenUsage{
			InputTokens:  envelope.Usage.InputTokens,
			OutputTokens: envelope.Usage.OutputTokens,
		}})
	case "content_block_start", "content_block_stop", "message_stop", "ping":
		return nil
	default:
		if envelope.Type == "" {
			logger.Error("bedrock: missing event type", nil)
			return errors.New("bedrock stream chunk is missing type")
		}
		logger.Warning("bedrock: unknown event type", logger.Fields{
			"type": envelope.Type,
		})
		return nil
	}
}

// AnalyzeFile analyzes image or file content using Claude Opus
func (c *BedrockClient) AnalyzeFile(ctx context.Context, settings usecase.AISettings, fileData []byte, fileName string, mimeType string) (string, error) {
	logger.InfoCtx(ctx, "bedrock: analyzing file", logger.Fields{
		"file_name": fileName,
		"mime_type": mimeType,
		"file_size": len(fileData),
	})

	cfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(settings.AWSRegion),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			settings.AWSAccessKeyID,
			settings.AWSSecretAccessKey,
			"",
		)),
	)
	if err != nil {
		logger.ErrorCtx(ctx, "bedrock: failed to load config", logger.Fields{"error": err.Error()})
		return "", err
	}

	// Prepare message content
	content := []anthropicContent{}

	// Add text request
	content = append(content, anthropicContent{
		Type: "text",
		Text: fmt.Sprintf("Please analyze this file and provide a detailed description. File name: %s", fileName),
	})

	// Add file data
	if isImageFile(mimeType) {
		// For images, encode as base64
		encodedData := base64.StdEncoding.EncodeToString(fileData)
		content = append(content, anthropicContent{
			Type: "image",
			Source: &struct {
				Type      string `json:"type"`
				MediaType string `json:"media_type"`
				Data      string `json:"data"`
			}{
				Type:      "base64",
				MediaType: mimeType,
				Data:      encodedData,
			},
		})
	} else {
		// For non-image files, convert to text (limit to 10KB)
		fileText := string(fileData)
		if len(fileText) > 10000 {
			fileText = fileText[:10000] + "\n... [truncated]"
		}
		content = append(content, anthropicContent{
			Type: "text",
			Text: fmt.Sprintf("File content (as text):\n%s", fileText),
		})
	}

	// Build the message
	message := anthropicMessage{
		Role:    string(domain.MessageRoleUser),
		Content: content,
	}

	payload := anthropicRequest{
		AnthropicVersion: "bedrock-2023-05-31",
		MaxTokens:        2000,
		Temperature:      0.7,
		Messages:         []anthropicMessage{message},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		logger.ErrorCtx(ctx, "bedrock: failed to marshal payload", logger.Fields{"error": err.Error()})
		return "", err
	}

	client := bedrockruntime.NewFromConfig(cfg)
	resp, err := client.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     aws.String(settings.ModelID),
		ContentType: aws.String("application/json"),
		Accept:      aws.String("application/json"),
		Body:        body,
	})
	if err != nil {
		logger.ErrorCtx(ctx, "bedrock: model invocation failed", logger.Fields{
			"error": err.Error(),
		})
		return "", err
	}

	// Parse response
	var respBody struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.Unmarshal(resp.Body, &respBody); err != nil {
		logger.ErrorCtx(ctx, "bedrock: failed to parse response", logger.Fields{"error": err.Error()})
		return "", err
	}

	if len(respBody.Content) == 0 {
		return "", errors.New("empty response from bedrock")
	}

	analysis := respBody.Content[0].Text
	logger.InfoCtx(ctx, "bedrock: file analysis completed", logger.Fields{
		"analysis_len": len(analysis),
	})

	return analysis, nil
}

func isImageFile(mimeType string) bool {
	return len(mimeType) > 6 && mimeType[:6] == "image/"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
