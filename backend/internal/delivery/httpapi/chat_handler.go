package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/infrastructure/logger"
	"edubase-ai/internal/usecase"

	"github.com/go-chi/chi/v5"
)

type ChatHandler struct {
	chats *usecase.ChatUsecase
}

type createChatRequest struct {
	Title string `json:"title"`
}

type streamRequest struct {
	Content     string              `json:"content"`
	Attachments []domain.Attachment `json:"attachments,omitempty"`
}

type updateTitleRequest struct {
	Title string `json:"title"`
}

func NewChatHandler(chats *usecase.ChatUsecase) *ChatHandler {
	return &ChatHandler{chats: chats}
}

func (h *ChatHandler) List(w http.ResponseWriter, r *http.Request) {
	auth, ok := currentAuth(r.Context())
	if !ok {
		logger.Error("list chats: unauthorized access", nil)
		writeError(w, domain.ErrUnauthorized)
		return
	}
	logger.InfoCtx(r.Context(), "listing chats", logger.Fields{"user_id": auth.UserID})
	
	sessions, err := h.chats.ListSessions(r.Context(), auth.UserID)
	if err != nil {
		logger.ErrorCtx(r.Context(), "list chats: failed to fetch sessions", logger.Fields{
			"user_id": auth.UserID,
			"error":   err.Error(),
		})
		writeError(w, err)
		return
	}
	
	logger.InfoCtx(r.Context(), "chats listed successfully", logger.Fields{
		"user_id":   auth.UserID,
		"count":     len(sessions),
	})
	writeJSON(w, http.StatusOK, map[string]any{"chats": sessions})
}

func (h *ChatHandler) Create(w http.ResponseWriter, r *http.Request) {
	auth, ok := currentAuth(r.Context())
	if !ok {
		logger.Error("create chat: unauthorized access", nil)
		writeError(w, domain.ErrUnauthorized)
		return
	}
	
	var req createChatRequest
	if err := decodeJSON(r, &req); err != nil {
		logger.ErrorCtx(r.Context(), "create chat: invalid request body", logger.Fields{
			"user_id": auth.UserID,
			"error":   err.Error(),
		})
		writeError(w, err)
		return
	}
	
	logger.InfoCtx(r.Context(), "creating new chat", logger.Fields{
		"user_id": auth.UserID,
		"title":   req.Title,
	})
	
	session, err := h.chats.CreateSession(r.Context(), auth.UserID, req.Title)
	if err != nil {
		logger.ErrorCtx(r.Context(), "create chat: failed to create session", logger.Fields{
			"user_id": auth.UserID,
			"title":   req.Title,
			"error":   err.Error(),
		})
		writeError(w, err)
		return
	}
	
	logger.InfoCtx(r.Context(), "chat created successfully", logger.Fields{
		"user_id":    auth.UserID,
		"session_id": session.ID,
		"title":      session.Title,
	})
	writeJSON(w, http.StatusCreated, session)
}

func (h *ChatHandler) Messages(w http.ResponseWriter, r *http.Request) {
	auth, ok := currentAuth(r.Context())
	if !ok {
		logger.Error("get messages: unauthorized access", nil)
		writeError(w, domain.ErrUnauthorized)
		return
	}
	
	sessionID := chi.URLParam(r, "id")
	logger.InfoCtx(r.Context(), "fetching chat messages", logger.Fields{
		"user_id":    auth.UserID,
		"session_id": sessionID,
	})
	
	messages, err := h.chats.GetMessages(r.Context(), auth.UserID, sessionID)
	if err != nil {
		logger.ErrorCtx(r.Context(), "get messages: failed to fetch", logger.Fields{
			"user_id":    auth.UserID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		writeError(w, err)
		return
	}
	
	logger.InfoCtx(r.Context(), "messages fetched successfully", logger.Fields{
		"user_id":    auth.UserID,
		"session_id": sessionID,
		"count":      len(messages),
	})
	writeJSON(w, http.StatusOK, map[string]any{"messages": messages})
}

func (h *ChatHandler) Delete(w http.ResponseWriter, r *http.Request) {
	auth, ok := currentAuth(r.Context())
	if !ok {
		logger.Error("delete chat: unauthorized access", nil)
		writeError(w, domain.ErrUnauthorized)
		return
	}
	
	sessionID := chi.URLParam(r, "id")
	logger.InfoCtx(r.Context(), "deleting chat session", logger.Fields{
		"user_id":    auth.UserID,
		"session_id": sessionID,
	})
	
	if err := h.chats.DeleteSession(r.Context(), auth.UserID, sessionID); err != nil {
		logger.ErrorCtx(r.Context(), "delete chat: failed to delete", logger.Fields{
			"user_id":    auth.UserID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		writeError(w, err)
		return
	}
	
	logger.InfoCtx(r.Context(), "chat session deleted successfully", logger.Fields{
		"user_id":    auth.UserID,
		"session_id": sessionID,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *ChatHandler) UpdateTitle(w http.ResponseWriter, r *http.Request) {
	auth, ok := currentAuth(r.Context())
	if !ok {
		logger.Error("update title: unauthorized access", nil)
		writeError(w, domain.ErrUnauthorized)
		return
	}

	var req updateTitleRequest
	if err := decodeJSON(r, &req); err != nil {
		logger.ErrorCtx(r.Context(), "update title: invalid request body", logger.Fields{
			"user_id": auth.UserID,
			"error":   err.Error(),
		})
		writeError(w, err)
		return
	}

	sessionID := chi.URLParam(r, "id")
	logger.InfoCtx(r.Context(), "updating chat title", logger.Fields{
		"user_id":    auth.UserID,
		"session_id": sessionID,
		"new_title":  req.Title,
	})

	if err := h.chats.UpdateTitle(r.Context(), auth.UserID, sessionID, req.Title); err != nil {
		logger.ErrorCtx(r.Context(), "update title: failed", logger.Fields{
			"user_id":    auth.UserID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		writeError(w, err)
		return
	}

	logger.InfoCtx(r.Context(), "chat title updated successfully", logger.Fields{
		"user_id":    auth.UserID,
		"session_id": sessionID,
		"new_title":  req.Title,
	})
	writeJSON(w, http.StatusOK, map[string]string{"title": req.Title})
}

func (h *ChatHandler) Stream(w http.ResponseWriter, r *http.Request) {
	auth, ok := currentAuth(r.Context())
	if !ok {
		logger.Error("stream message: unauthorized access", nil)
		writeError(w, domain.ErrUnauthorized)
		return
	}
	
	var req streamRequest
	if err := decodeJSON(r, &req); err != nil {
		logger.ErrorCtx(r.Context(), "stream message: invalid request body", logger.Fields{
			"user_id": auth.UserID,
			"error":   err.Error(),
		})
		writeError(w, err)
		return
	}
	
	sessionID := chi.URLParam(r, "id")
	logger.InfoCtx(r.Context(), "starting message stream", logger.Fields{
		"user_id":    auth.UserID,
		"session_id": sessionID,
		"content":    req.Content,
	})
	
	events, err := h.chats.StreamMessage(r.Context(), auth.UserID, sessionID, req.Content, req.Attachments)
	if err != nil {
		logger.ErrorCtx(r.Context(), "stream message: failed to start stream", logger.Fields{
			"user_id":    auth.UserID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		writeError(w, err)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		logger.Error("stream message: streaming not supported by response writer", logger.Fields{
			"user_id": auth.UserID,
		})
		writeError(w, fmt.Errorf("%w: streaming is not supported", domain.ErrInvalidInput))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)

	eventCount := 0
	for event := range events {
		eventCount++
		switch event.Type {
		case usecase.StreamEventDelta:
			logger.DebugCtx(r.Context(), "stream delta received", logger.Fields{
				"user_id":    auth.UserID,
				"session_id": sessionID,
				"delta":      event.Delta,
			})
			writeSSE(w, flusher, string(event.Type), map[string]string{"delta": event.Delta})
		case usecase.StreamEventDone:
			logger.InfoCtx(r.Context(), "stream completed", logger.Fields{
				"user_id":     auth.UserID,
				"session_id":  sessionID,
				"message_id":  event.MessageID,
				"input_tokens":   event.Usage.InputTokens,
				"output_tokens":  event.Usage.OutputTokens,
				"total_tokens":   event.Usage.TotalTokens,
			})
			writeSSE(w, flusher, string(event.Type), map[string]any{
				"messageId": event.MessageID,
				"usage":     event.Usage,
			})
		case usecase.StreamEventError:
			message := "streaming failed"
			if event.Err != nil {
				message = event.Err.Error()
			}
			logger.ErrorCtx(r.Context(), "stream error", logger.Fields{
				"user_id":    auth.UserID,
				"session_id": sessionID,
				"error":      message,
				"total_events": eventCount,
			})
			writeSSE(w, flusher, string(event.Type), map[string]string{"error": message})
		case usecase.StreamEventTitleUpdated:
			logger.InfoCtx(r.Context(), "title auto-generated", logger.Fields{
				"user_id":    auth.UserID,
				"session_id": sessionID,
				"title":      event.Title,
			})
			writeSSE(w, flusher, string(event.Type), map[string]string{"title": event.Title})
		}
	}
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, event string, payload any) {
	body, _ := json.Marshal(payload)
	_, _ = fmt.Fprintf(w, "event: %s\n", event)
	_, _ = fmt.Fprintf(w, "data: %s\n\n", body)
	flusher.Flush()
}
