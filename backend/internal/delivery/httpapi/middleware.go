package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/repository"
	"edubase-ai/internal/usecase"
)

func AuthMiddleware(tokens usecase.TokenService, users repository.UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := strings.TrimSpace(r.Header.Get("Authorization"))
			if !strings.HasPrefix(strings.ToLower(raw), "bearer ") {
				writeError(w, domain.ErrUnauthorized)
				return
			}
			token := strings.TrimSpace(raw[len("Bearer "):])
			claims, err := tokens.ValidateAccessToken(token)
			if err != nil {
				writeError(w, err)
				return
			}

			user, err := users.FindByID(r.Context(), claims.UserID)
			if err != nil {
				writeError(w, err)
				return
			}
			if user.Status != domain.UserStatusActive {
				writeError(w, domain.ErrForbidden)
				return
			}

			seenAt := time.Now().UTC()
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_ = users.UpdateLastSeen(ctx, claims.UserID, seenAt)
			}()

			next.ServeHTTP(w, r.WithContext(contextWithAuth(r.Context(), claims)))
		})
	}
}

func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, ok := currentAuth(r.Context())
		if !ok {
			writeError(w, domain.ErrUnauthorized)
			return
		}
		if auth.Role != domain.RoleAdmin {
			writeError(w, domain.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
