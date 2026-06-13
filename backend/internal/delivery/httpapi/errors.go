package httpapi

import "edubase-ai/internal/domain"

func usecaseErrUnauthorized() error {
	return domain.ErrUnauthorized
}
