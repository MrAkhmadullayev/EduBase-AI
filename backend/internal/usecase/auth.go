package usecase

import (
	"context"
	"strings"
	"time"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/repository"
)

type AuthUsecase struct {
	users  repository.UserRepository
	hasher PasswordHasher
	tokens TokenService
}

type LoginInput struct {
	Email    string
	Password string
}

type AuthUserDTO struct {
	ID         string      `json:"id"`
	Email      string      `json:"email"`
	FullName   string      `json:"fullName"`
	Role       domain.Role `json:"role"`
	LastSeenAt time.Time   `json:"lastSeenAt"`
}

type LoginResult struct {
	AccessToken string      `json:"accessToken"`
	ExpiresAt   time.Time   `json:"expiresAt"`
	User        AuthUserDTO `json:"user"`
}

func NewAuthUsecase(users repository.UserRepository, hasher PasswordHasher, tokens TokenService) *AuthUsecase {
	return &AuthUsecase{users: users, hasher: hasher, tokens: tokens}
}

func (uc *AuthUsecase) Login(ctx context.Context, input LoginInput) (*LoginResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" {
		return nil, domain.ErrInvalidInput
	}

	user, err := uc.users.FindByEmail(ctx, email)
	if err != nil {
		if err == domain.ErrNotFound {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}
	if user.Status != domain.UserStatusActive {
		return nil, domain.ErrForbidden
	}
	if err := uc.hasher.Compare(input.Password, user.PasswordHash); err != nil {
		return nil, domain.ErrUnauthorized
	}

	now := time.Now().UTC()
	if err := uc.users.UpdateLastSeen(ctx, user.ID, now); err != nil {
		return nil, err
	}
	user.LastSeenAt = now

	token, expiresAt, err := uc.tokens.IssueAccessToken(user)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		AccessToken: token,
		ExpiresAt:   expiresAt,
		User:        authUserDTO(user),
	}, nil
}

func (uc *AuthUsecase) Me(ctx context.Context, userID string) (*AuthUserDTO, error) {
	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	dto := authUserDTO(user)
	return &dto, nil
}

func authUserDTO(user *domain.User) AuthUserDTO {
	return AuthUserDTO{
		ID:         user.ID,
		Email:      user.Email,
		FullName:   user.FullName,
		Role:       user.Role,
		LastSeenAt: user.LastSeenAt,
	}
}
