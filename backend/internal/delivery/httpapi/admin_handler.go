package httpapi

import (
	"net/http"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/usecase"
)

type ConfigHandler struct {
	configs *usecase.ConfigUsecase
}

type configUpdateRequest struct {
	Configs []usecase.ConfigUpdateInput `json:"configs"`
}

func NewConfigHandler(configs *usecase.ConfigUsecase) *ConfigHandler {
	return &ConfigHandler{configs: configs}
}

func (h *ConfigHandler) List(w http.ResponseWriter, r *http.Request) {
	configs, err := h.configs.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"configs": configs})
}

func (h *ConfigHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	auth, ok := currentAuth(r.Context())
	if !ok {
		writeError(w, domain.ErrUnauthorized)
		return
	}
	var req configUpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	configs, err := h.configs.Upsert(r.Context(), auth.UserID, req.Configs)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"configs": configs})
}

type MetricsHandler struct {
	metrics *usecase.MetricsUsecase
}

func NewMetricsHandler(metrics *usecase.MetricsUsecase) *MetricsHandler {
	return &MetricsHandler{metrics: metrics}
}

func (h *MetricsHandler) Get(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.metrics.GetAdminMetrics(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, metrics)
}
