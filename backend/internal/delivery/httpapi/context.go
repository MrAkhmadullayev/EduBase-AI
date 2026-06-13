package httpapi

import (
	"context"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/usecase"
)

type contextKey string

const authContextKey contextKey = "auth"

type AuthContext struct {
	UserID string
	Email  string
	Role   domain.Role
}

func contextWithAuth(ctx context.Context, claims *usecase.TokenClaims) context.Context {
	return context.WithValue(ctx, authContextKey, AuthContext{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	})
}

func currentAuth(ctx context.Context) (AuthContext, bool) {
	auth, ok := ctx.Value(authContextKey).(AuthContext)
	return auth, ok
}
