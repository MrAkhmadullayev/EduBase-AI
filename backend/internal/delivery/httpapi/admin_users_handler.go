package httpapi

import (
	"net/http"

	"edubase-ai/internal/usecase"
)

type AdminUsersHandler struct {
	users *usecase.AdminUsersUsecase
}

func NewAdminUsersHandler(users *usecase.AdminUsersUsecase) *AdminUsersHandler {
	return &AdminUsersHandler{users: users}
}

func (h *AdminUsersHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (h *AdminUsersHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input usecase.CreateUserInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	user, err := h.users.Create(r.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}
